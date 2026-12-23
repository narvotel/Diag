"""SDK 静态发现与受授权的 Python 签名探测。"""

from __future__ import annotations

import json
import logging
import os
import shutil
import sys
import tempfile
from pathlib import Path
from typing import Any

from app.db import BACKEND_DIR
from .engineering import invoke, SDKError
from . import shared_nodes

logger = logging.getLogger(__name__)



def probe_script() -> Path:
    return BACKEND_DIR / "app" / "worker" / "probe.py"


def _field(project: Any, name: str) -> Any:
    if isinstance(project, dict):
        return project.get(name)
    return getattr(project, name, None)


def resolve_python(project: Any) -> str:
    raw = _field(project, "python")
    if isinstance(raw, str) and raw.strip():
        found = shutil.which(raw.strip())
        if not found:
            raise ValueError(f"找不到解释器：{raw}")
        return os.path.abspath(found)
    # 未登记解释器时用当前进程的解释器，即 backend/.venv 里的那个
    return sys.executable


def _normalize(payload: Any) -> dict[str, Any]:
    if not isinstance(payload, dict):
        return {"functions": [], "error": "probe 输出不是 JSON 对象"}
    raw = payload.get("functions")
    functions: list[dict[str, Any]] = []
    if isinstance(raw, list):
        for item in raw:
            if not isinstance(item, dict) or not item.get("name"):
                continue
            params = []
            for param in item.get("params") or []:
                if isinstance(param, dict):
                    params.append(
                        {
                            "name": param.get("name", ""),
                            "type": param.get("type"),
                            "default": param.get("default"),
                            "required": bool(param.get("required", False)),
                            # 发布侧要区分「真默认值」和 repr 兜底值
                            "defaultTrusted": bool(param.get("defaultTrusted", True)),
                        }
                    )
                elif isinstance(param, str):
                    params.append({"name": param, "type": None, "default": None, "required": True})
            functions.append(
                {
                    "name": item["name"],
                    "params": params,
                    "returns": item.get("returns"),
                }
            )
            for key in ('module', 'doc', 'kind', 'fingerprint', 'interfaceError', 'variadicKeywords', "protocol", "version", "configParams", "manualFields",
                        "automaticAcquisition", "automaticJudgment", "methods", "resources"):
                if key in item:
                    functions[-1][key] = item[key]
    error = payload.get("error")
    return {"functions": functions, "error": str(error) if error else None}


def _extract_json(stdout: str) -> Any:
    text = stdout.strip()
    if not text:
        raise ValueError("probe 无输出")
    try:
        return json.loads(text)
    except ValueError:
        pass
    # 工程里可能有 print 噪声，从后往前找第一行可解析的 JSON
    for line in reversed(text.splitlines()):
        line = line.strip()
        if not line.startswith(("{", "[")):
            continue
        try:
            return json.loads(line)
        except ValueError:
            continue
    raise ValueError("probe 输出无法解析为 JSON")


def discover(project):
    path = _field(project, "path")
    if not path or not Path(path).is_dir():
        raise ValueError(f"工程目录不存在：{path}")
    module = (_field(project, "module") or "").strip()
    if module:
        return [module]
    discovery = invoke("discover", root=str(Path(path).resolve()))
    modules = [m for m in discovery["modules"] if all(
        part.isidentifier() and part != "__main__" for part in m.split(".")
    )]
    if not modules and discovery.get("diagnostics"):
        raise ValueError(discovery["diagnostics"][0])
    return modules


def probe(project: Any) -> dict[str, Any]:
    try:
        modules = discover(project)
        if not modules:
            return {"functions": [], "error": "SDK 未发现公开接口，请指定模块或检查工程路径"}
        nodes = shared_nodes.entries(_field(project, "path"))
        permitted, denied = set(), []
        if nodes is not None:
            for module, name in nodes:
                if module in modules:
                    try:
                        shared_nodes.resolve(nodes, module, name)
                        permitted.add((module, name))
                    except SDKError as exc:
                        denied.append(str(exc))
            modules = sorted({m for m, _ in permitted})
            if not modules:
                raise SDKError("；".join(denied) or "该模块未配置 SDK 共享节点")
        config = {"path": str(Path(_field(project, "path")).resolve()), "modules": modules}
        with tempfile.TemporaryDirectory(prefix="engineering-") as folder:
            request = Path(folder) / "request.json"
            request.write_text(json.dumps(config), encoding="utf-8")
            output = invoke("probe", python=resolve_python(project), script=str(probe_script()),
                            config=str(request))
        result = _normalize(_extract_json(output))
        if nodes is not None:
            result["functions"] = [dict(f, shared=True) for f in result["functions"]
                                   if (f["module"], f["name"]) in permitted]
            result["error"] = "；".join(filter(None, [result["error"], *denied])) or None
        return result
    except (ValueError, OSError) as exc:
        logger.warning("接口探测 %s: %s", _field(project, "name"), exc)
        return {"functions": [], "error": str(exc)}
