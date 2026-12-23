"""把已绑定参数的业务流程生成可阅读的 Python 节点和分支。"""

from __future__ import annotations

import hashlib
import json
import os
import shutil
import subprocess
import time
from pathlib import Path

from sqlalchemy import select

from app import models
from app.db import data_dir
from app.services.flow_format import expand
from app.services.signatures import projects_in
from .engineering import invoke
from .shared_nodes import references
from .sdk_flow import compile_python, digest, write_program


def penetrate(plan):
    """自动模式下分类节点等于不存在：把它的后继并回前驱的出线。

    保留前驱原有的分支键与顺序位置；分类节点本身不进 steps，因此也不进 NODES，
    运行期不会为它建 token 或 run。手动模式不调用这里，直接使用带分类的 plan。
    """
    steps = plan.get("steps") or {}
    categories = {
        node_id: list((step.get("next") or {}).get("default") or [])
        for node_id, step in steps.items()
        if step.get("kind") == "category"
    }
    if not categories:
        return plan

    def expand(target):
        # 分类节点只能连排查，不会嵌套；seen 只为防御性去重
        seen, queue, found = set(), [target], []
        while queue:
            node_id = queue.pop(0)
            if node_id in seen:
                continue
            seen.add(node_id)
            if node_id in categories:
                queue.extend(categories[node_id])
            else:
                found.append(node_id)
        return found

    penetrated = {}
    for node_id, step in steps.items():
        if step.get("kind") == "category":
            continue
        next_map = {}
        for branch, targets in (step.get("next") or {}).items():
            flattened = []
            for target in targets:
                for item in expand(target):
                    if item not in flattened:
                        flattened.append(item)
            next_map[branch] = flattened
        penetrated[node_id] = {**step, "next": next_map}
    return {**plan, "steps": penetrated}


def _source_inputs(root):
    """Use identical exclusions for the source pin and execution snapshot."""
    files = {}
    ignore = _ignore(root, data_dir().resolve())
    for parent, dirs, names in os.walk(root, onerror=_raise_walk_error):
        excluded = ignore(parent, dirs + names)
        dirs[:] = [name for name in dirs if name not in excluded]
        for name in sorted(set(names) - excluded):
            path = Path(parent, name)
            if (path.suffix in {".py", ".pyi", ".pyd", ".so", ".lock"} or
                    name in {"pyproject.toml", "requirements.txt", "Pipfile", ".oliveignore"}):
                with path.open("rb") as file:
                    files[path.relative_to(root).as_posix()] = hashlib.file_digest(file, "sha256").hexdigest()
    if not files:
        raise ValueError(f"工程目录没有可锁定的源码：{root}")
    return files


def _raise_walk_error(error):
    raise error


def _ignore(source, storage):
    extra = shutil.ignore_patterns(*_extra_ignores(source))

    def ignore(parent, names):
        skipped = set(_IGNORED(parent, names)) | set(extra(parent, names))
        for name in set(names) - skipped:
            path = Path(parent, name)
            if path.is_symlink() or getattr(path, "is_junction", lambda: False)():
                raise ValueError(f"工程包含链接，请先在 .oliveignore 中排除：{path}")
            if path.resolve() == storage:
                skipped.add(name)
        return skipped

    return ignore


def seal_projects(db, doc, expected=None):
    from .projects import resolve_python

    locks = {}
    if expected is not None and set(expected) != projects_in(doc):
        raise ValueError("发布版本的工程清单不匹配")
    for name in sorted(projects_in(doc)):
        project = db.scalar(select(models.Project).where(models.Project.name == name))
        if project is None:
            raise ValueError(f"工程未登记：{name}")
        source = Path(project.path).resolve()
        if source.is_relative_to(data_dir().resolve()):
            raise ValueError("接入工程不能位于平台运行数据目录中")
        previous = expected[name] if expected is not None else {}
        try:
            refs = references(project, doc)
            files = _source_inputs(source)
            lock = invoke("pin", project="p" + digest(project.id)[:32],
                          revision=digest([project.module, project.python, files, refs]),
                          root=str(source), python=resolve_python(project), inputs=sorted(files),
                          lock=previous.get("lock"))
        except (ValueError, OSError) as exc:
            raise ValueError(f"工程 {name}：{exc}") from exc
        locks[name] = {"lock": lock, "content": digest(files), "module": project.module, "refs": refs}
    if expected is not None and expected != locks:
        raise ValueError("工程签名不符，请核对后重新发布")
    return locks


def seal_plan(db, doc, plan, locks):
    files, _ = compile_python(penetrate(plan))
    seal_projects(db, doc, locks)
    plan["sdk"] = {"projects": locks, "artifact": digest(files), "document": digest(doc)}


def checked_release(db, release):
    if release is None:
        raise ValueError("发布版本不存在")
    plan = json.loads(release.plan_json)
    if not plan.get("sdk"):
        raise ValueError("历史发布版本没有 SDK 版本锁，请转换为可编辑副本并重新发布")
    invoke("use")
    revision = db.get(models.Revision, release.revision_id)
    if revision is None:
        raise ValueError("发布流程定义不存在")
    doc = expand(json.loads(revision.json))
    if digest(doc) != plan["sdk"]["document"]:
        raise ValueError("发布流程定义与 SDK 版本锁不符")
    seal_projects(db, doc, plan["sdk"]["projects"])
    return plan, doc


def write_release(directory, plan, resume=None):
    if resume:
        plan["steps"][plan["entry"]]["next"] = {"default": list(dict.fromkeys(resume))}
    plan = penetrate(plan)
    package = Path(__file__).resolve().parents[1] / "worker"
    shutil.copytree(package, directory / "runtime", ignore=shutil.ignore_patterns("__pycache__"))
    write_program(directory, plan, None if resume else plan["sdk"]["artifact"])
    return plan


def _check_snapshot_imports(doc, projects):
    """Load only bound modules in the execution interpreter, before scheduling."""
    from .slots import calls_in

    modules = {name: set() for name in projects}
    for _, call in calls_in(doc):
        name = call.get("project")
        if name in projects:
            modules[name].add(call.get("module") or projects[name]["module"])

    session = Path(__file__).resolve().parents[1] / "worker" / "session.py"
    for name, spec in projects.items():
        try:
            result = subprocess.run(
                [spec["python"], "-B", str(session), "--check-imports"],
                input=json.dumps({**spec, "modules": sorted(modules[name])}).encode(),
                cwd=spec["path"], capture_output=True, timeout=60,
                env={**os.environ, "PYTHONIOENCODING": "utf-8"},
                creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0),
            )
        except (OSError, subprocess.TimeoutExpired) as exc:
            raise ValueError(f"工程 {name} 执行副本加载失败：{exc}") from exc
        if result.returncode:
            message = (result.stdout or result.stderr).decode("utf-8", "replace").strip()
            raise ValueError(f"工程 {name} 执行副本加载失败：{message[-1200:]}")


def prepare(db, instance, release, runtime, resume=None):
    """Only execution creates a shared, content-checked source snapshot."""
    from .projects import resolve_python
    plan, doc = checked_release(db, release)
    directory = data_dir() / "executions" / instance.id
    directory.mkdir(parents=True, exist_ok=True)
    projects = {}
    snapshot = _release_modules(db, release, doc, data_dir().resolve())
    for name, sealed in plan["sdk"]["projects"].items():
        project = db.scalar(select(models.Project).where(models.Project.name == name))
        target = snapshot / hashlib.sha256(name.encode()).hexdigest()[:16]
        if digest(_source_inputs(target)) != sealed["content"]:
            raise ValueError(f"工程 {name} 的执行副本与发布版本不符")
        projects[name] = {"name": name, "path": str(target), "module": project.module,
                          "python": resolve_python(project)}
    _check_snapshot_imports(doc, projects)
    plan = write_release(directory, plan, resume)
    snapshot = db.get(models.Snapshot, instance.snapshot_id) if instance.snapshot_id else None
    configuration = {
        "projects": projects, "runtime": runtime,
        "input": json.loads(snapshot.payload_json) if snapshot else {},
        "artifactRoot": str(data_dir() / "artifacts" / hashlib.sha256(instance.id.encode()).hexdigest()),
        "fileRoot": str(data_dir() / "files"),
        "meta": {node["id"]: node for node in doc["nodes"]},
    }
    (directory / "configuration.json").write_text(json.dumps(configuration, ensure_ascii=False), encoding="utf-8")
    return plan, directory


_IGNORED = shutil.ignore_patterns(
    ".git", ".venv", "venv", "node_modules", "__pycache__", ".codex", ".pytest_cache",
    ".mypy_cache", ".ruff_cache", ".idea", ".vscode",
)


def _extra_ignores(source: Path) -> list[str]:
    """项目根放 .oliveignore 可以排除大目录（数据集、缓存），每行一个通配符。"""
    spec = source / ".oliveignore"
    if not spec.is_file():
        return []
    try:
        lines = spec.read_text(encoding="utf-8").splitlines()
    except OSError:
        return []
    return [line.strip() for line in lines if line.strip() and not line.strip().startswith("#")]


def _release_modules(db, release, doc, storage: Path) -> Path:
    """一个发布版本只留一份工程快照，所有实例共用，避免每次执行都整目录复制。"""
    root = data_dir() / "modules" / release.id
    root.mkdir(parents=True, exist_ok=True)
    for name in sorted(projects_in(doc)):
        project = db.scalar(select(models.Project).where(models.Project.name == name))
        if project is None:
            raise ValueError(f"工程未登记：{name}")
        key = hashlib.sha256(name.encode()).hexdigest()[:16]
        target = root / key
        if target.is_dir():
            continue
        source = Path(project.path).resolve()
        if source == storage or source.is_relative_to(storage):
            raise ValueError("接入工程不能位于平台运行数据目录中")

        ignore = _ignore(source, storage)

        # 两个实例同时启动时只让一个复制，另一个等它复制完再复用
        lock = root / f".{key}.lock"
        deadline = time.monotonic() + 120
        while True:
            try:
                os.close(os.open(lock, os.O_CREAT | os.O_EXCL | os.O_WRONLY))
                break
            except FileExistsError:
                if target.is_dir():
                    break
                if time.monotonic() > deadline:
                    raise RuntimeError(f"等待工程快照超时：{name}")
                time.sleep(0.1)
        try:
            if not target.is_dir():
                import tempfile
                with tempfile.TemporaryDirectory(dir=root) as folder:
                    staged = Path(folder) / key
                    shutil.copytree(source, staged, ignore=ignore)
                    staged.rename(target)
        finally:
            lock.unlink(missing_ok=True)
    return root
