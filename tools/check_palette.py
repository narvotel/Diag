"""Compare a downloaded D5 release against the corresponding live run, without the server."""
from pathlib import Path
import hashlib
import json
import os
import subprocess
import sys
import tempfile
import zipfile


def compare():
    dest = Path(__file__).resolve().parents[1]/'.local'/'d5'
    archive = dest/'palette.zip'
    online = json.loads((dest/'online.json').read_bytes())
    with tempfile.TemporaryDirectory() as tmp, zipfile.ZipFile(archive) as z:
        names = z.namelist()
        assert len(set(names)) == len(names)
        assert {'flow.py','runtime/bridge.py','runtime/session.py','configuration.json','manifest.json'} <= set(names)
        for name in names:
            f = Path(name)
            assert not f.is_absolute() and '..' not in f.parts and not f.drive
            assert f.suffix in ('.py','.json','.txt','.sig')
            assert not z.read(name).startswith((b'MZ',b'PK',b'\x7fELF'))
        for entry in json.loads(z.read('manifest.json'))['Files']:
            assert hashlib.sha256(z.read(entry['Path'])).hexdigest() == entry['SHA256']
        z.extractall(tmp)
        env = {k:v for k,v in os.environ.items() if k.upper() in ('SYSTEMROOT','TMP','TEMP','WINDIR')}
        env.update(PATH=str(Path(sys.executable).parent),PYTHONUTF8='1')
        p = subprocess.run([sys.executable,'flow.py','--mode','serial'],input=b'\n',cwd=tmp,
                           capture_output=True,env=env,timeout=35)
        if p.returncode:
            raise RuntimeError(p.stderr.decode()+p.stdout.decode())
        offline = json.loads(Path(tmp,'result.json').read_bytes())
        def projection(tr):
            return [(v['Node'],v['Kind'],v['Route'],v['Status'],v['Result']) for v in tr['Visits']]
        assert online['Status'] == offline['Status'] == 'success'
        assert online['Digest'] == offline['Digest']
        assert projection(online) == projection(offline)
        (dest/'offline.json').write_text(json.dumps(offline,ensure_ascii=False,indent=2),encoding='utf-8')
        print('PASS D5 standalone',hashlib.sha256(archive.read_bytes()).hexdigest(),
              'revision',offline['Digest'],len(names),'files',len(offline['Visits']),'visits')
        print('PASS same status, routes and results',[(v['Kind'],v['Route']) for v in offline['Visits']])


if __name__=='__main__':
    compare()
