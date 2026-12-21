"""Export an authorized instance from an isolated workspace and run after the server exits."""
from pathlib import Path
from tempfile import TemporaryDirectory
import io
import hashlib
import os
import shutil
import socket
import json
import subprocess
import sys
import time
import urllib.request
import zipfile


def request(path, body=None):
    payload = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(base + path, payload,
                                 {'Content-Type': 'application/json'})
    with urllib.request.urlopen(req, timeout=25) as stream:
        return stream.read()


def check():
    global base
    root = Path(__file__).resolve().parents[1]
    out = root / '.local' / os.environ.get('DIAG_EVIDENCE', 'd5')
    out.mkdir(exist_ok=True, parents=True)
    with socket.socket() as sock:
        sock.bind(('127.0.0.1', 0))
        port = str(sock.getsockname()[1])
    base = 'http://127.0.0.1:' + port + '/api/'
    with TemporaryDirectory() as temp:
        work = Path(temp)
        shutil.copytree(root/'bench', work/'bench')
        exe = shutil.copyfile(root/'.build/diag-test.exe',work/'host.exe')
        server = subprocess.Popen([exe, '-example', '-port',port,'-python',sys.executable],cwd=work,
                                  stderr=subprocess.PIPE,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0))
        try:
            ready = server.stderr.readline()
            if base[:-5].encode() not in ready:
                raise RuntimeError(ready)
            key = json.loads(request('flows'))[0]['id']
            release = json.loads(request('flows/' + key))['Releases'][0]
            online = {}
            for mode in ('serial','parallel'):
                run = json.loads(request('flows/'+key+'/runs',dict(release=release['ID'],mode=mode,limit=2)))
                package = request('packages/code/'+run['ID'])
                while run['Status']=='waiting':
                    v = next(v for v in run['Visits'] if v['Task'])
                    choice = {'action':'default','after_success':'continue'}[v['Status']]
                    run = json.loads(request('runs/'+run['ID'],dict(action='answer',task=v['Task'],choice=choice)))
                assert run['Status']=='success'
                online[mode]=run
                (out/(mode+'-online.json')).write_bytes(json.dumps(run,ensure_ascii=False,indent=2).encode())
        finally:
            server.terminate()
            server.wait(timeout=10)
            server.stderr.close()
            # Windows can briefly retain the executable mapping after process exit.
            # Fail closed if the isolated host cannot be removed within five seconds.
            deadline = time.monotonic() + 5
            while True:
                try:
                    exe.unlink()
                    break
                except PermissionError as exc:
                    if getattr(exc, 'winerror', None) != 32 or time.monotonic() >= deadline:
                        raise
                    time.sleep(0.1)
    assert not work.exists() and server.poll() is not None
    print('PASS server stopped, isolated workspace, executable, database and business sources removed')
    (out/'standalone.zip').write_bytes(package)
    print('ZIP SHA-256',hashlib.sha256(package).hexdigest())
    with zipfile.ZipFile(io.BytesIO(package)) as z:
        names = z.namelist()
        print('Files',names)
        assert len(names)==len(set(names))
        assert {'flow.py','runtime/bridge.py','runtime/session.py','configuration.json','manifest.json','manifest.sig'}<=set(names)
        assert any(x.startswith('modules/') and x.endswith('/meter.py') for x in names)
        for name in names:
            b=z.read(name)
            assert not Path(name).is_absolute() and '..' not in Path(name).parts
            assert Path(name).suffix in ('.json','.py','.txt','.sig')
            if name!='manifest.sig':
                assert not b.startswith((b'MZ',b'\x7fELF',b'PK')) and b'\x00' not in b
                assert str(work).encode() not in b and str(root).encode() not in b
                b.decode()
        assert len(z.read('manifest.sig'))==64
        for f in json.loads(z.read('manifest.json'))['Files']:
            assert f['SHA256']==hashlib.sha256(z.read(f['Path'])).hexdigest()
        for name,digest in json.loads(z.read('checksums.txt')).items():
            assert digest==hashlib.sha256(z.read(name)).hexdigest()
        for name,mode,cmd in [('serial','serial',b'\ncontinue\n'),('parallel','parallel',b'\n'),
                              ('rollback','serial',b'back 2 no recheck\n'),('tamper','serial',b'')]:
            with TemporaryDirectory() as dst:
                z.extractall(dst)
                if name=='tamper':
                    Path(dst,'configuration.json').write_bytes(b'{}')
                args=[sys.executable,'flow.py','--mode',mode]
                if mode=='parallel':
                    args.extend(['--max-parallel','2'])
                env={k:v for k,v in os.environ.items() if k.upper() in ('SYSTEMROOT','TMP','TEMP','WINDIR')}
                env.update(PYTHONUTF8='1',PATH=str(Path(sys.executable).parent))
                proc=subprocess.run(args,env=env,cwd=dst,input=cmd,timeout=45,capture_output=True)
                if name=='tamper':
                    assert proc.returncode!=0 and b'Integrity error' in proc.stderr
                    print('PASS modified configuration rejected before execution')
                    continue
                if proc.returncode:
                    raise RuntimeError(proc.stdout.decode(),proc.stderr.decode())
                result=json.loads(Path(dst,'result.json').read_bytes())
                (out/(name+'-offline.json')).write_bytes(json.dumps(result,ensure_ascii=False,indent=2).encode())
                print(name,result['Status'],'peak',result['Peak'],[(v['Node'],v.get('Route')) for v in result['Visits']])
                assert result['Digest']==online[mode]['Digest']
                if name=='rollback':
                    assert result['Status']=='escalated' and result['Generation']==2
                    assert sum(v['Node']=='temperature' and v['Kind']!='rollback' for v in result['Visits'])==1
                    continue
                def comparable(trace):
                    return [(v['Node'],v['Route'],v['Result']) for v in trace['Visits']]
                assert result['Status']=='success' and result['Peak']==(1 if mode=='serial' else 2)
                assert comparable(result)==comparable(online[mode]),(comparable(result),comparable(online[mode]))
                print('PASS all calls, measured values and routes identical online and offline',result['Visits'][1]['Result']['view'])

if __name__=='__main__':
    check()
