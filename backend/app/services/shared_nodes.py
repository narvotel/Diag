"""Map trusted deployment metadata to SDK references. Only the SDK grants capabilities."""
import hashlib
import json
import os
from pathlib import Path

from .engineering import SDKError, invoke


def entries(root):
    """None means a local Python project. Shared roots expose only their mapped interfaces."""
    config = os.environ.get("OLIVE_SDK_SHARES")
    if config is None:
        return None
    try:
        file = Path(config).resolve(strict=True)
        data = json.loads(file.read_bytes())
        result = {}
        path = Path(root).resolve()
        matched = False
        for project in data["projects"]:
            base = (file.parent / project["root"]).resolve()
            if base != path:
                if base.is_relative_to(path) or path.is_relative_to(base):
                    raise ValueError("登记目录与共享工程范围重叠")
                continue
            matched = True
            for node in project["nodes"]:
                key = (node["module"], node["interface"])
                if key in result:
                    raise ValueError("共享接口重复")
                result[key] = {
                    "share": {"registry": str((file.parent / data["registry"]).resolve()),
                              "product": data["product"], "consumer": data["consumer"], "ref": node["ref"]},
                    "archive": file.parent / node["archive"] if node.get("archive") else None,
                    "sha256": node.get("sha256"),
                }
        return result if matched else None
    except (AttributeError, KeyError, OSError, TypeError, ValueError) as exc:
        raise SDKError(f"共享节点部署配置无效：{exc}") from exc


def resolve(nodes, module, interface, *, export=False):
    item = nodes.get((module, interface)) if nodes else None
    if not item:
        raise SDKError(f"未找到共享节点映射：{module}.{interface}")
    invoke("export" if export else "resolve", share=item["share"])
    return item


def references(project, doc):
    from .slots import calls_in
    nodes = entries(project.path)
    if nodes is None:
        return []
    keys = {(c.get("module") or project.module, c.get("interface") or c.get("function") or "")
            for _, c in calls_in(doc) if c.get("project") == project.name}
    return [resolve(nodes, module, name)["share"]["ref"] for module, name in sorted(keys)]


def source_bytes(project, module, name):
    # The host supplies a dedicated immutable archive, never an arbitrary project directory.
    item = resolve(entries(project.path), module, name, export=True)
    archive = item["archive"]
    if not archive or not item["sha256"]:
        raise ValueError("未配置该共享节点的独立源码包")
    data = archive.read_bytes()
    if hashlib.sha256(data).hexdigest() != item["sha256"]:
        raise ValueError("共享源码包摘要不符")
    return data
