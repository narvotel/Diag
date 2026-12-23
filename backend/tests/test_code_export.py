"""实例固定生成物和外部依赖分离，运行输入和业务源码不得进入流程包。"""

import json
import sys
import zipfile
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from app.services import code_export


@pytest.fixture
def locked_release(tmp_path, monkeypatch):
    plan = {'sdk': {'projects': {'工程': {
        'module': 'business', 'lock': {'Digest': 'version-pin'}, 'content': 'content-pin', 'refs': [],
    }}}}
    monkeypatch.setattr(code_export, 'data_dir', lambda: tmp_path)
    monkeypatch.setattr(code_export, 'checked_release', lambda db, release: (plan, {'nodes': []}))


def write_artifacts(directory):
    directory.mkdir(parents=True, exist_ok=True)
    (directory / 'flow.py').write_text('from runtime.generated_runtime import main\n')
    for name in code_export.SDK_FILES:
        (directory / name).write_text('# frozen' if name.endswith('.py') else '{}')


def test_code_export_uses_snapshot_and_omits_runtime_data(tmp_path, locked_release):
    directory = tmp_path / 'executions' / 'instance'
    # 即使实例目录里有源码，也只导出获授权的流程生成物与依赖清单。
    module = directory / 'modules' / 'snapshot-code'
    runtime = directory / 'runtime'
    module.mkdir(parents=True)
    runtime.mkdir()
    write_artifacts(directory)
    (runtime / 'generated_runtime.py').write_text('def main(): pass\n')
    (module / 'business.py').write_text('VERSION = "snapshot"\n')
    (module / 'types.pyi').write_text('class Result: ...\n')
    (module / 'data.json').write_text('PRIVATE_DATA')
    (module / 'snapshot.pkl').write_bytes(b'PRIVATE_STATE')
    cache = module / '__pycache__'
    cache.mkdir()
    (cache / 'hidden.py').write_text('PRIVATE_CACHE')
    (directory / 'branch.json').write_text('PRIVATE_BRANCH')
    configuration = {'projects': {'工程': {'path': str(module),
        'python': 'C:/original/python.exe', 'module': 'business'}},
        'input': {'global': {'device': 'PRIVATE_INPUT'}}, 'states': 'PRIVATE_STATE', 'meta': {}}
    (directory / 'configuration.json').write_text(json.dumps(configuration), encoding='utf-8')
    fields = [{'name': 'device', 'scope': 'global', 'type': 'text', 'default': 'PRIVATE_DEFAULT'},
              {'name': 'limit', 'scope': 'function', 'function': 'check', 'type': 'number'}]

    with code_export.build_code_export(None, None, fields, 'instance') as stream, zipfile.ZipFile(stream) as archive:
        names = set(archive.namelist())
        assert names == code_export.SDK_FILES | {'flow.py', 'runtime/generated_runtime.py',
            'configuration.json', 'inputs.json', 'external-projects.json', 'README.md'}
        assert archive.read('studio_program.py') == b'# frozen'
        assert archive.read('flow.py').startswith(b'from runtime.generated_runtime')
        template = json.loads(archive.read('configuration.json'))
        dependency = json.loads(archive.read('external-projects.json'))['工程']
        assert dependency['version'] == 'version-pin'
        assert dependency['content'] == 'content-pin'
        assert dependency['module'] == 'business'
        assert dependency['path'] == template['projects']['工程']['path']
        assert dependency['path'].startswith('modules/')
        assert template['projects']['工程']['python'] is None
        assert template['input'] == {'global': {'device': None}, 'scope': {'check': {'limit': None}}}
        for name in names:
            assert b'PRIVATE_' not in archive.read(name)
    assert json.loads((directory / 'configuration.json').read_text()) == configuration


def test_code_export_reports_missing_or_incomplete_code(tmp_path, locked_release):
    def export():
        return code_export.build_code_export(None, None, [], 'partial')

    with pytest.raises(ValueError, match='尚未生成'):
        export()
    directory = tmp_path / 'executions' / 'partial'
    write_artifacts(directory)
    with pytest.raises(ValueError, match='代码目录缺失'):
        export()
    (directory / 'runtime').mkdir()
    with pytest.raises(ValueError, match='没有 Python 源码'):
        export()
    (directory / 'studio_program.py').unlink()
    with pytest.raises(ValueError, match='尚未生成'):
        export()


@pytest.mark.parametrize('external', [True, False], ids=['outside-instance', 'relative'])
def test_export_never_follows_project_paths(tmp_path, locked_release, external):
    directory = tmp_path / 'executions' / 'instance'
    write_artifacts(directory)
    (directory / 'runtime').mkdir()
    (directory / 'runtime' / 'generated_runtime.py').write_text('pass\n')
    module = tmp_path / 'outside' if external else directory / 'modules' / 'copy'
    module.mkdir(parents=True)
    (module / 'business.py').write_text('PRIVATE_SOURCE')
    path = str(module) if external else 'modules/copy'
    configuration = {'projects': {'工程': {'path': path, 'module': 'business'}}}
    (directory / 'configuration.json').write_text(json.dumps(configuration), encoding='utf-8')
    with code_export.build_code_export(None, None, [], 'instance') as stream, zipfile.ZipFile(stream) as archive:
        assert not any(name.startswith('modules/') for name in archive.namelist())
        assert all(b'PRIVATE_SOURCE' not in archive.read(name) for name in archive.namelist())
        spec = json.loads(archive.read('configuration.json'))['projects']['工程']
        assert spec['path'] != path
        assert not Path(spec['path']).is_absolute()
