"""Export SDK Python artifacts and the host runtime, never customer sources or state."""

from __future__ import annotations

import hashlib
import json
import tempfile
import zipfile
from pathlib import Path

from app.db import data_dir
from .codegen import checked_release, write_release
from .sdk_flow import SDK_FILES

MAX_CODE_BYTES = 200 * 1024 * 1024
SOURCE_SUFFIXES = {'.py', '.pyi'}

README = """# 生成的诊断代码

包含流程入口 flow.py、SDK 编译产物和依赖清单、诊断运行库、配置模板和参数说明。
不含外部工程源码、解释器、第三方库、数据文件和运行现场。

1. 按 external-projects.json 将相应版本的获授权工程放到各自的 modules 子目录。
   版本摘要用于标识依赖，不能恢复源码。请准备相应依赖并按需在 configuration.json
   的 projects.<工程名>.python 中配置本机解释器。
2. 按 inputs.json 填写 configuration.json 的 input。null 是待填占位，不是原实例输入。
   全局输入在 input.global，函数级输入在 input.scope.<函数名>。
3. 如果需要文件，请另行准备。使用上传引用的接口需要在 files/<摘要前两位>/<摘要>
   放入文件，并填写对应 {"hash":"sha256:<SHA256摘要>"} 引用。
4. 在解压目录运行：python flow.py --mode serial
   并行运行：python flow.py --mode parallel --max-parallel 2

这是一次重新执行，人工输入由终端接收。它不接管平台活动实例，也不恢复原实例现场。
输出写入 local-artifacts；不要使用内部 --worker 参数。输入及源码中的业务常量仍由使用者维护。
"""


def build_code_export(db, release, inputs, instance_id=None):
    plan, doc = checked_release(db, release)
    if instance_id:
        directory = data_dir() / 'executions' / instance_id
        return _archive(directory, plan, doc, inputs)
    with tempfile.TemporaryDirectory(prefix="release-") as tmp:
        directory = Path(tmp)
        write_release(directory, plan)
        return _archive(directory, plan, doc, inputs)


def _archive(directory, plan, doc, inputs):
    sources = [(directory / name, name) for name in sorted(SDK_FILES | {"flow.py"})]
    if any(not path.is_file() for path, _ in sources):
        raise ValueError('该实例尚未生成 SDK 执行代码，或生成目录已不存在')
    roots = [(directory / 'runtime', 'runtime')]
    normalized, dependencies = {}, {}
    for name, spec in plan["sdk"]["projects"].items():
        relative = "modules/" + hashlib.sha256(name.encode()).hexdigest()[:16]
        normalized[name] = {"name": name, "module": spec["module"], "path": relative, "python": None}
        dependencies[name] = {"path": relative, "module": spec["module"],
                              "references": spec["refs"], "version": spec["lock"]["Digest"], "content": spec["content"]}
    for root, prefix in roots:
        if not root.is_dir() or root.is_symlink():
            raise ValueError(f'代码目录缺失：{prefix}')
        count = 0
        for path in sorted(root.rglob('*')):
            if path.suffix not in SOURCE_SUFFIXES or not path.is_file():
                continue
            relative = path.relative_to(root)
            if (path.is_symlink() or not path.resolve().is_relative_to(root.resolve())
                    or any(part in {'.git', '.venv', 'venv', '__pycache__', 'node_modules'}
                           for part in relative.parts)):
                continue
            sources.append((path, f'{prefix}/{relative.as_posix()}'))
            count += 1
        if count == 0:
            raise ValueError(f'代码目录没有 Python 源码：{prefix}')

    # 重新构造配置，防止把 snapshot 输入或未来新增的现场字段带入代码包。
    context = {'global': {}, 'scope': {}}
    fields = []
    for field in inputs:
        fields.append({key: field[key] for key in ('name', 'scope', 'function', 'type', 'required')
                       if key in field})
        bucket = context['scope'].setdefault(field['function'], {}) if field.get('scope') == 'function' else context['global']
        bucket[field['name']] = None
    template = {"meta": {node["id"]: node for node in doc["nodes"]}}
    template.update(projects=normalized, input=context, runtime={'mode': 'serial', 'maxParallel': 4},
                    artifactRoot='local-artifacts', fileRoot='files')
    archive = tempfile.SpooledTemporaryFile(max_size=8 * 1024 * 1024, mode='w+b')
    try:
        total = 0
        with zipfile.ZipFile(archive, 'w', compression=zipfile.ZIP_DEFLATED) as package:
            for path, name in sources:
                if path.is_symlink() or not path.resolve().is_relative_to(directory.resolve()):
                    raise ValueError('代码文件指向生成目录之外，无法导出')
                total += path.stat().st_size
                if total > MAX_CODE_BYTES:
                    raise ValueError('代码总量超过 200MB，无法导出')
                package.write(path, name)
            package.writestr('configuration.json', json.dumps(template, ensure_ascii=False, indent=2))
            package.writestr('inputs.json', json.dumps(fields, ensure_ascii=False, indent=2))
            package.writestr('external-projects.json', json.dumps(dependencies, ensure_ascii=False, indent=2))
            package.writestr('README.md', README)
        archive.seek(0)
        return archive
    except Exception:
        archive.close()
        raise
