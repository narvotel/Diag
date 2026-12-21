"""Terminal diagnosis. Each branch has an immutable object snapshot."""
import argparse
import concurrent.futures
import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path


class Session:
    def __init__(self, root, files, mode, limit):
        self.root = root
        self.files = files
        self.cfg = json.loads((root / 'configuration.json').read_bytes())
        self.nodes = {n['id']: n for n in self.cfg['flow']['nodes']}
        self.edges = self.cfg['flow']['edges']
        self.mode = mode
        self.limit = limit if mode == 'parallel' else 1
        self.queue = [(next(k for k, n in self.nodes.items() if n['kind']=='start'), 0)]
        self.visits = []
        self.states = {0: b''}
        self.retained = {}
        self.latest = self.peak = 0
        self.generation = 1
        self.status = 'running'

    def successors(self, node, port=None):
        return [e['to'] for e in self.edges if e['from']==node
                and (port is None or e.get('branch','default')==port)]

    def route(self, parent, ids):
        work = []
        def expand(key, path):
            if key in path or len(work)>2048:
                raise ValueError('分类回路或分支超过上限')
            if self.nodes[key]['kind']=='category' and self.mode!='manual':
                for target in self.successors(key):
                    expand(target, path | {key})
            else:
                work.append((key, parent))
        for key in ids:
            expand(key, set())
        if self.mode=='parallel':
            self.queue.extend(work)
        else:
            self.queue[:0] = work

    def finish(self, v, choice, reason=''):
        v.update(Status='done', Route=choice, Reason=reason)
        targets = [choice] if v['Kind']=='category' else self.successors(v['Node'],choice)
        if not targets and v['Kind'] not in ('problemSolved','escalation'):
            v.update(Status='failed', Reason='route/no-successor')
        self.latest = v['ID']
        if v['Kind']=='problemSolved' and self.mode=='serial' and self.queue:
            v['Status'] = 'after_success'
        self.route(v['ID'],targets)

    def execute(self, v, parameters=None):
        node = self.nodes[v['Node']]
        before = self.states[v['ID']]
        slots = node.get('slots')
        if self.mode=='manual' or not slots or slots=={'decide':{'human':True}}:
            return {}, before
        if node.get('runtimeInputs') and parameters is None:
            return None, before
        with tempfile.TemporaryDirectory() as tmp:
            task = Path(tmp)
            for name in self.files:
                if name.startswith(('modules/','uploads/')):
                    path = task / name
                    path.parent.mkdir(parents=True,exist_ok=True)
                    shutil.copyfile(self.root / name, path)
            if before:
                (task/'objects.bin').write_bytes(before)
            req = dict(action='execute',input=self.cfg['inputs'],parameter=parameters or {},
                       slots=slots,retained=self.retained,targets=self.cfg['targets'])
            (task/'visit.json').write_text(json.dumps(req),encoding='utf8')
            proc = subprocess.run([sys.executable, '-I','-B',str(self.root/'runtime/bridge.py')],
                                  cwd=task,timeout=120,capture_output=True,check=True)
            result = json.loads(proc.stdout)
            if result.get('error'):
                raise ValueError(result['error'])
            for file in (task/'files').glob('*'):
                import hashlib
                data = file.read_bytes()
                if hashlib.sha256(data).hexdigest()!=file.name:
                    raise ValueError('展示文件摘要不符')
                (self.root/'files').mkdir(exist_ok=True)
                (self.root/'files'/file.name).write_bytes(data)
            if parameters is not None:
                result['parameters'] = parameters
            return result, (task/'after.bin').read_bytes()

    def accept(self, v, future):
        try:
            result, state = future.result()
        except Exception as exc:
            v.update(Status='failure',Reason='execution/exception · '+str(exc))
            return
        if result is None:
            v['Status'] = 'parameters'
            return
        cache = result.pop('_retained',{})
        if self.mode=='serial':
            self.retained.update(cache)
        self.states[v['ID']] = state
        v['Result'] = result
        k = v['Kind']
        if k=='investigation' and not result.get('result'):
            v['Status'] = 'decision'
        elif k=='category':
            v['Status'] = 'choice'
        elif k in ('remediation','jump','investigationAction') or (k=='conclusion' and self.mode=='manual'):
            v['Status'] = 'action'
        else:
            self.finish(v,result.get('result','default'),result.get('reason',''))

    def rollback(self, command):
        _, number, choice, reason = command.split(maxsplit=3)
        number = int(number)
        if not 1<=number<=len(self.visits):
            raise ValueError('无效到访')
        v = self.visits[number-1]
        if (not v['Current'] or v['Status']!='done' or
                v['Kind'] in ('start','problemSolved','escalation') or not reason.strip()):
            raise ValueError('不能回退至该到访')
        ids = self.successors(v['Node'],choice)
        if v['Kind']=='category':
            ids = [choice] if choice in self.successors(v['Node']) else []
        if not ids:
            raise ValueError('不存在该出口')
        keep = set()
        i = number
        while i:
            keep.add(i)
            i = self.visits[i-1]['Parent']
        for old in self.visits:
            if old['ID'] not in keep:
                old['Current'] = False
                if old['Status'] not in ('done','failed','rollback'):
                    old['Status'] = 'cancelled'
                self.states.pop(old['ID'],None)
        self.latest = number
        self.queue.clear()
        self.generation += 1
        self.visits.append(dict(ID=len(self.visits)+1,Parent=number,Node=v['Node'],Kind='rollback',
                                Generation=self.generation,Status='rollback',Current=True,Route=choice,Reason=reason))
        self.route(number,ids)

    def parameters(self, v, raw):
        data = json.loads(raw)
        out = {}
        for field in self.nodes[v['Node']]['runtimeInputs']:
            key = field['name']
            x = data.get(key,field.get('default'))
            kind = field.get('type')
            if x is None or x=='':
                if field.get('required'):
                    raise ValueError(key+' 必填')
                x = None
            elif kind in ('number','integer'):
                if (type(x) not in (float,int) or kind=='integer' and int(x)!=x or
                        not field.get('min',x)<=x<=field.get('max',x)):
                    raise ValueError(key+' 超出范围')
            elif kind=='file':
                if not isinstance(x,dict) or 'uploads/'+str(x.get('hash')) not in self.files:
                    raise ValueError(key+' 缺少冻结附件')
            elif kind not in (None,'json'):
                expected = {'text':str,'string':str,'datetime':str,'boolean':bool,'bool':bool,
                            'array':list,'list':list,'object':dict,'dict':dict}
                if type(x) is not expected.get(kind):
                    raise ValueError(key+' 类型不符')
            out[key] = x
        return out

    def ask(self,v,pool):
        task = v['Status']
        hints = {'parameters':'输入 JSON 参数','failure':'finish','after_success':'finish / continue',
                 'decision':'yes 或 no 加判断依据','action':'回车确认','choice':'选择 '+str(self.successors(v['Node']))}
        print(v['Reason'] or v['Result'].get('view',''))
        cmd = input(f"#{v['ID']} {v['Title']} {hints[task]} | back 到访号 出口 原因 | stop > ").strip()
        if cmd=='stop':
            self.status = 'terminated'
        elif cmd.startswith('back '):
            self.rollback(cmd)
        elif task=='parameters':
            args = self.parameters(v,cmd)
            self.accept(v,pool.submit(self.execute,v,args))
        elif task=='failure' and cmd=='finish':
            v['Status'] = 'failed'
            if self.mode!='parallel':
                self.status = 'failed'
        elif task=='after_success' and cmd in ('finish','continue'):
            v['Status'] = 'done'
            if cmd=='finish':
                self.status = 'success'
        else:
            choice, _, reason = cmd.partition(' ')
            if task=='action' and not choice:
                choice = 'default'
            if not ((task=='choice' and choice in self.successors(v['Node'])) or
                    (task=='decision' and choice in ('yes','no') and reason.strip()) or
                    (task=='action' and choice=='default')):
                raise ValueError('无效待办答复')
            v['Result']['answer'] = choice
            self.finish(v,choice,reason)

    def run(self):
        with concurrent.futures.ThreadPoolExecutor(max_workers=self.limit) as pool:
            while self.status=='running':
                pending = [v for v in self.visits if v['Current'] and v['Status'] not in ('done','failed','rollback')]
                count = min(self.limit-len(pending), len(self.queue))
                if pending and (not count or any(v['Status'] in ('failure','after_success') for v in pending)):
                    try:
                        self.ask(pending[0],pool)
                    except (TypeError,ValueError,AttributeError) as exc:
                        print(exc)
                    except EOFError:
                        self.status = 'waiting'
                    continue
                if not count:
                    done = {v['Kind'] for v in self.visits if v['Current'] and v['Status']=='done'}
                    self.status = 'success' if 'problemSolved' in done else 'escalated' if 'escalation' in done else 'failed'
                    break
                if len(self.visits)+count>4096:
                    raise ValueError('到访超过上限')
                self.peak = max(self.peak,len(pending)+count)
                jobs = []
                for _ in range(count):
                    key,parent = self.queue.pop(0)
                    node = self.nodes[key]
                    i = len(self.visits)+1
                    v = dict(ID=i,Node=key,Parent=parent,Title=node['title'],Kind=node['kind'],
                             Generation=self.generation,Current=True,Reason='',Result={},Status='running')
                    self.visits.append(v)
                    self.states[i] = self.states[self.latest if self.mode=='serial' else parent]
                    jobs.append((v,pool.submit(self.execute,v)))
                for v,job in jobs:
                    self.accept(v,job)
                    print('#',v['ID'],v['Title'],v.get('Route',''),v['Result'].get('view',''))
        result = dict(Status=self.status,Visits=self.visits,Mode=self.mode,Limit=self.limit,Peak=self.peak,
                      Digest=self.cfg['digest'],Release=self.cfg['release'],Generation=self.generation)
        (self.root/'result.json').write_text(json.dumps(result,ensure_ascii=False,indent=2),encoding='utf8')
        print(self.status)
        if self.status in ('failed','waiting'):
            raise SystemExit(1)


def main(root,files):
    parser = argparse.ArgumentParser()
    parser.add_argument('--mode',choices=('serial','parallel','manual'),default='serial')
    parser.add_argument('--max-parallel',type=int,default=4,choices=range(1,65),metavar='1..64')
    args = parser.parse_args()
    Session(root,files,args.mode,args.max_parallel).run()
