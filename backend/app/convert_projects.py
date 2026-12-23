"""Offline one-time conversion. Run python -m app.convert_projects --help from backend."""
from __future__ import annotations

import argparse
from collections import Counter
from copy import deepcopy
from datetime import datetime
import hashlib
import json
import os
from pathlib import Path
import sqlite3

from sqlalchemy import select


def unpack(raw):
    """All knowledge of discontinued document shapes stays in this command."""
    if raw.get("format") == 1:
        return deepcopy(raw)
    if raw.get("format") != 2:
        raise ValueError("未知流程格式")
    if raw.get("bindings", {}).get("format") == 2:
        from app.services.flow_format import expand
        return expand(raw)
    old = raw.get("bindings", {})
    if old.get("format") != 1:
        raise ValueError("未知绑定格式")
    doc = deepcopy(raw["flow"])
    for key in ("composition", "diagnosis"):
        if key in old:
            doc[key] = old[key]
    positions = raw.get("presentation", {}).get("nodes", {})
    for n in doc["nodes"]:
        n.update(old.get("nodes", {}).get(n["id"], {}))
        if n["id"] in positions:
            n["position"] = positions[n["id"]]["position"]
    return doc


def convert(raw, projects, cache, inspect):
    from app.services.compiler import validate_doc
    from app.services.flow_format import compact, expand
    from app.services.projects import probe
    from app.services.slots import calls_in_node, interface_key

    doc = unpack(raw)
    if doc.get("format") != 1 or not isinstance(doc.get("edges"), list):
        raise ValueError("流程结构无效")
    composition = doc.pop("composition", None)
    diagnosis = doc.pop("diagnosis", None)
    doc.pop("mode", None)
    details, functions = [], {}
    for node in doc["nodes"]:
        reasons = []
        required = set()
        legacy = node.pop("binding", None)
        params = node.pop("params", {})
        outputs = node.pop("outputs", None)
        operation = node.pop("operation", None)
        method = node.pop("method", None)
        arguments = node.pop("operationArguments", {})
        node_id = node["id"]
        if node["kind"] == "start" and (composition or diagnosis):
            reasons.append("核对旧组合资源、构造对象和启动输入")
        if operation or method:
            reasons.append(f"请重建 {operation or method} 的槽位与参数映射（{', '.join(arguments)}）")
            if node["kind"] == "investigation":
                required.add("decide")
        if outputs:
            reasons.append("核对旧输出与展示槽的对应关系")
        if legacy:
            if node["kind"] != "investigation" or legacy.get("protocol") or legacy.get("config"):
                reasons.append("旧业务协议需手动重建槽位")
                if node["kind"] == "investigation":
                    required.add("decide")
            else:
                name = legacy.get("function", "")
                call = {"project": legacy.get("project", ""), "module": legacy.get("module", ""),
                        "function": name.split(".")[-1], "interface": name, "arguments": {}}
                for key, value in params.items():
                    if isinstance(value, dict) and set(value) == {"snapshot"} and isinstance(value["snapshot"], str):
                        call["arguments"][key] = {"source": "input", "name": value["snapshot"]}
                    elif isinstance(value, dict) and set(value) == {"lit"}:
                        call["arguments"][key] = value
                    else:
                        reasons.append(f"请补充参数 {key} 的来源")
                if "decide" in node.setdefault("slots", {}):
                    reasons.append("原判定槽已存在，请核对重复绑定")
                else:
                    node["slots"]["decide"] = call
        elif params:
            reasons.append("旧参数缺少对应接口，请补充")
        for slot, call in calls_in_node(node):
            call.pop("fingerprint", None)
            project = projects.get(call.get("project"))
            name = call.get("interface") or call.get("function") or ""
            label = f"{slot} / {call.get('project', '')} / {name}"
            if not project:
                reasons.append(f"{label} 工程未登记，请重新绑定")
                required.add(slot)
                continue
            module = call.get("module") or project.module
            key = (project.id, module)
            if not inspect:
                reasons.append(f"{label} 尚未核对接口")
                required.add(slot)
                continue
            if key not in cache:
                cache[key] = probe(dict(path=project.path, module=module, python=project.python))
            result = cache[key]
            matches = [f for f in result["functions"] if f["name"] == name]
            if len(matches) != 1 or matches[0].get("interfaceError"):
                reasons.append(f"{label} 请重新绑定：" + (result.get("error") or
                               (matches[0].get("interfaceError") if matches else None) or "接口缺失或重名"))
                required.add(slot)
                continue
            item = matches[0]
            call.update(module=item["module"], interface=name, function=name.split(".")[-1])
            if legacy and slot == "decide" and item.get("returns") != "bool":
                reasons.append(f"{label} 请确认返回值符合判定槽约定")
            if ((item["kind"] == "instance_method" and not call.get("object")) or
                    (slot == "constructs") != (item["kind"] == "constructor")):
                reasons.append(f"{label} 请核对对象构造和绑定")
                required.add(slot)
            functions[interface_key(call)] = [*item["params"], {"name": "$keywords",
                "type": "yes" if item.get("variadicKeywords") else "no", "required": False}]
        if reasons:
            node["pendingBindings"] = {"reasons": reasons, "required": sorted(required)}
            details.append({"node": node_id, "title": node.get("title"), "reasons": reasons})
    converted = compact(doc)
    for issue in validate_doc(expand(converted), functions=functions if inspect else None):
        if issue["level"] == "error" and not issue["message"].startswith("待补充"):
            details.append({"node": issue.get("nodeId"), "reasons": [issue["message"]]})
    return converted, details


def run(session, inspect):
    from app.db import now_iso
    from app.models import Flow, Project, Release, Revision

    projects = {p.name: p for p in session.scalars(select(Project))}
    report, cache = [], {}
    flows = list(session.scalars(select(Flow).where(Flow.deleted_at.is_(None))))
    for flow in flows:
        jobs = [(attr, getattr(flow, attr), None) for attr in ("current_revision_id", "editing_revision_id")]
        jobs.extend(("release", r.revision_id, r) for r in session.scalars(
            select(Release).where(Release.flow_id == flow.id)))
        for attr, revision_id, release in jobs:
            if not revision_id:
                continue
            row = {"flow": flow.name, "flowId": flow.id, "revision": revision_id, "source": attr}
            try:
                with session.begin_nested():
                    original = session.get(Revision, revision_id)
                    if not original or original.flow_id != flow.id:
                        raise ValueError("找不到对应流程版本")
                    raw = json.loads(original.json)
                    if release:
                        row["version"] = release.version_no
                        if json.loads(release.plan_json).get("sdk"):
                            continue
                        copy_id = hashlib.sha256(("converted:" + release.id).encode()).hexdigest()[:24]
                        if session.get(Flow, copy_id):
                            continue
                    elif raw.get("format") == 2 and raw.get("bindings", {}).get("format") == 2:
                        continue
                    converted, details = convert(raw, projects, cache, inspect)
                    target = flow
                    if release:
                        title = f"{flow.name[:170]} · v{release.version_no} 转换副本"
                        converted["flow"]["name"] = title
                        target = Flow(id=copy_id, name=title, folder_id=flow.folder_id,
                                      description=f"来自历史发布 {release.id}")
                        session.add(target)
                        session.flush()
                    working = attr == "editing_revision_id"
                    revision = Revision(flow_id=target.id, status="working" if working else "committed",
                                        json=json.dumps(converted, ensure_ascii=False),
                                        committed_at=None if working else now_iso())
                    session.add(revision)
                    session.flush()
                    setattr(target, "current_revision_id" if release else attr, revision.id)
                    target.updated_at = now_iso()
                    row.update(status="待补充" if details else "成功", target=target.id, details=details)
            except Exception as exc:
                row.update(status="失败", error=str(exc))
            report.append(row)
    return report


def main():
    parser = argparse.ArgumentParser(description="停止服务后转换可信工程库。默认仅在副本预览，探测会加载工程模块。")
    parser.add_argument("database", type=Path)
    parser.add_argument("--apply", action="store_true", help="先备份再转换原库")
    parser.add_argument("--offline", action="store_true", help="仅预览结构，不加载工程")
    args = parser.parse_args()
    if args.offline and args.apply:
        parser.error("离线预览不能直接写入")
    path = args.database.resolve(strict=True)
    output = path.parent / ("conversion-" + datetime.now().strftime("%Y%m%d-%H%M%S-%f"))
    output.mkdir()
    backup = output / "before.db"
    with sqlite3.connect(path.as_uri() + "?mode=ro", uri=True) as src, sqlite3.connect(backup) as dst:
        src.backup(dst)
        if dst.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
            raise RuntimeError("备份完整性检查失败")
    src.close()
    dst.close()
    if not args.apply:
        import shutil
        path = Path(shutil.copyfile(backup, output / "preview.db"))
    os.environ["OLIVE_DB"] = str(path)
    from app import db
    with db.SessionLocal() as session:
        # Keep per-record savepoints inside one real SQLite transaction.
        session.connection().exec_driver_sql("BEGIN IMMEDIATE")
        report = run(session, not args.offline)
        result = output / "result.json"
        result.write_text(json.dumps({"apply": args.apply, "rows": report}, ensure_ascii=False, indent=2),
                          encoding="utf-8")
        session.commit()
    counts = Counter(row["status"] for row in report)
    print("已应用" if args.apply else "仅预览", dict(counts), result)
    return int(bool(counts["失败"]))


if __name__ == "__main__":
    raise SystemExit(main())
