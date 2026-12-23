"""Project diagnostic steps to resumable SDK Python processes."""
import hashlib
import json
from pathlib import Path

from .engineering import invoke
from .rules import needs_branch


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def project_step(node_id, step):
    # Each scheduler token may stop for a human, fork or resume independently.
    # One process per step lets the SDK select exits without advancing other tokens.
    pid = "p" + digest(node_id)[:24]
    task = {"id": "invoke", "title": step["kind"], "kind": "process",
            "meta": {"operation": "published", "interfaceId": "share." + pid,
                     "version": "v" + digest(step)[:24]}}
    nodes, edges, routes, exits = [task], [], {}, {}
    # A valid decision can have no successor. Return an empty target list to
    # the scheduler so it records route/no-successor, not a provider exception.
    routes_by_branch = {"yes": [], "no": []} if needs_branch(step["kind"]) else {"default": []}
    routes_by_branch.update(step.get("next") or {})
    for index, (branch, targets) in enumerate(sorted(routes_by_branch.items())):
        port, end = f"route{index}", f"exit{index}"
        routes[branch] = port
        exits[end] = targets
        nodes.append({"id": end, "kind": "end", "title": str(branch), "meta": {"operation": "end"}})
        edges.append({"id": port, "kind": "control", "source": "invoke",
                      "sourcePort": port, "target": end})
    process = {"graph": {"id": pid, "name": pid, "nodes": nodes, "edges": edges}, "fields": {}}
    return process, {"process": pid, "routes": routes, "exits": exits}


def compile_python(plan):
    processes, bindings = [], {}
    for node_id, step in sorted(plan["steps"].items()):
        process, bindings[node_id] = project_step(node_id, step)
        processes.append(process)
    files = invoke("compile", draft={
        "projectId": "f" + digest(plan["flowId"])[:24],
        "revisionId": "v" + str(plan["release"]), "processes": processes,
    })
    return files, bindings


def write_program(directory: Path, plan, expected=None):
    files, bindings = compile_python(plan)
    if expected and digest(files) != expected:
        raise ValueError("SDK 编译产物与发布版本不一致，请重新发布")
    for name, content in files.items():
        if Path(name).name != name or name not in SDK_FILES:
            raise ValueError(f"未知的 SDK 编译产物：{name}")
        (directory / name).write_bytes(content.encode())
    source = [
        '"""生成的诊断流程。运行 python flow.py --help 查看用法。"""',
        "from runtime.generated_runtime import main",
        "from runtime.sdk_step import bind",
        "from studio_program import PROGRAM, run",
        "",
        "NODES = {",
    ]
    for key, binding in bindings.items():
        source.append(f"    {key!r}: bind(PROGRAM, run, {key!r}, {plan['steps'][key]!r}, {binding!r}),")
    source.extend(["}", f"ENTRY = {plan['entry']!r}", "", 'if __name__ == "__main__":',
                   "    raise SystemExit(main(NODES, ENTRY))", ""])
    (directory / "flow.py").write_bytes("\n".join(source).encode())


SDK_FILES = {"studio_program.py", "abi.json", "capabilities.json", "dependencies.json",
             "manifest.json", "model.json"}
