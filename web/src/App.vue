<script setup lang="ts">
import {computed,ref,shallowRef,onMounted} from 'vue'
import {DsButton,DsInput} from '@mbse/studio-vue'
import {api,savePackage,fail,caption,modes,type Catalog,type Row,type Flow,type Trace} from './domain'
import Overlay from './Overlay.vue'
import Projects from './Projects.vue'
import UploadButton from './UploadButton.vue'
import {ask} from './ui'
import Design from './Design.vue'
import Launch from './Launch.vue'
import Instance from './Instance.vue'

const theme=ref<'light'|'dark'>(localStorage.getItem('diag.theme')==='dark'?'dark':'light')
const tabs:Record<string,string>={flows:'流程库',runs:'诊断记录',sources:'业务接口',bin:'回收站'}
const route=ref(''),error=ref(''),query=ref(''),name=ref(''),dirty=ref(false),key=ref(0)
const rows=shallowRef<Row[]>([]),history=shallowRef<Trace[]>([]),catalog=shallowRef<Catalog>()
const flow=shallowRef<Flow>(),trace=shallowRef<Trace>(),launch=shallowRef<Flow>()
type Folder={id:string;name:string;parent:string;path:string}
const folder=ref(''),dirs=ref<Folder[]>([]),folded=ref(new Set<string>())
const sorted=computed(()=>[...dirs.value].sort((a,b)=>a.path.split('/').map(x=>x+'\0').join('').localeCompare(b.path.split('/').map(x=>x+'\0').join(''),'zh')))
const selected=computed(()=>dirs.value.find(d=>d.id===folder.value))
const visible=computed(()=>sorted.value.filter(d=>!dirs.value.some(a=>folded.value.has(a.id)&&d.path.startsWith(a.path+'/'))))
function matches(r:Row,d?:Folder){return !d||r.folder===d.path||r.folder.startsWith(d.path+'/')}
const active=computed(()=>rows.value.filter(r=>!r.trashed))
const list=computed(()=>rows.value.filter(r=>r.trashed===(route.value==='bin')&&(folder.value==='-'?!r.folder:matches(r,selected.value))&&(r.name+r.folder).includes(query.value)).sort((a,b)=>b.updated.localeCompare(a.updated)))
const choices=(omit?:Folder)=>[{value:'',text:'根目录'},...sorted.value.filter(d=>!omit||d.id!==omit.id&&!d.path.startsWith(omit.path+'/')).map(d=>({value:d.id,text:d.path}))]
async function refresh(){
  const [items,tree]=await Promise.all([api<Row[]>('flows'),api<Folder[]>('folders')])
  rows.value=items;dirs.value=tree
}
async function editFolder(action:string){
  const d=selected.value
  if(action!=='new'&&!d)return
  try{
    error.value=''
    if(action==='new'||action==='rename'){
      const value=await ask({title:action==='new'?'新建子目录':'重命名目录',message:'位置 · '+(action==='new'?d?.path||'根目录':d!.path),label:'目录名称',value:action==='new'?'':d!.name})
      if(!value)return
      const f=action==='new'?await api<Folder>('folders',{name:value,parent:d?.id||''}):await api<Folder>('folders/'+d!.id,{name:value},undefined,'PATCH')
      folded.value.delete(f.parent);folder.value=f.id
    }else if(action==='move'){
      const parent=await ask({title:'移动父目录',message:d!.path,label:'目标目录',choices:choices(d),value:d!.parent})
      if(parent===null)return
      await api('folders/'+d!.id,{parent},undefined,'PATCH')
      folded.value.clear()
    }else{
      if(await ask({title:'删除目录',message:'删除「'+d!.path+'」？只能删除空目录。',danger:true})===null)return
      await api('folders/'+d!.id,undefined,undefined,'DELETE')
      folder.value=d!.parent
    }
    await refresh()
  }catch(e){error.value=fail(e)}
}
const release=computed(()=>flow.value?.Releases.find(r=>r.ID===trace.value?.Release))
let last=''
async function load(){
  const hash=location.hash
  if(dirty.value&&await ask({title:'离开设计页',message:'尚有未暂存的修改。离开将保留最近的工作副本和持锁状态，丢弃未暂存部分。',ok:'离开'})===null){
    window.history.replaceState(null,'',last||'#flows')
    return
  }
  const [page,id]=hash.slice(1).split('/')
  error.value=''
  try{
    if(!catalog.value||page==='sources')catalog.value=await api<Catalog>('catalog')
    if(id && (page==='design'||page==='run')){
      const run=page==='run'?await api<Trace>('runs/'+id):undefined
      const f=await api<Flow>('flows/'+(run?.Flow||id))
      trace.value=run
      flow.value=f
      key.value++
    }else if(page==='runs')history.value=await api<Trace[]>('runs')
    else if(page!=='sources')await refresh()
    dirty.value=false
    launch.value=undefined
    route.value=page||'flows'
    last=hash
    folder.value=''
    query.value=''

  }catch(e){error.value=fail(e)}
}
onMounted(()=>{
  void load()
  window.addEventListener('hashchange',load)

})
function open(id:string){location.hash='design/'+id}
function run(id:string){location.hash='run/'+id}
async function create(file?:File){
  try{
    const f=file?.name.toLowerCase().endsWith('.zip')?await api<Flow>('packages/import',file):
      await api<Flow>('flows',file?{import:JSON.parse(await file.text())}:{name:name.value})
    if(selected.value)await api('flows/'+f.ID,{action:'folder',stamp:f.Stamp,folderId:selected.value.id})
    open(f.ID)
    name.value=''
  }catch(e){error.value=fail(e)}
}
async function action(row:Row,action:string){
  try{
    if(action==='start'){
      launch.value=await api<Flow>('flows/'+row.id)
      return
    }
    const folderId=action==='folder'?await ask({title:'移动流程',message:row.name,label:'目标目录',value:dirs.value.find(d=>d.path===row.folder)?.id,choices:choices()}):''
    if(folderId===null||action==='trash'&&await ask({title:'移入回收站',message:'确定回收「'+row.name+'」？',danger:true})===null)return
    await api('flows/'+row.id,{action,stamp:row.stamp,folderId})
    await refresh()
  }catch(e){error.value=fail(e)}
}
async function createNew(){
  const v=await ask({title:'新建流程',label:'输入流程名称',ok:'创建',message:'所属目录 · '+(selected.value?.path||'未分类')})
  if(v){name.value=v;await create()}
}
function toggle(){
  theme.value=theme.value==='dark'?'light':'dark'
  localStorage.setItem('diag.theme',theme.value)
}
</script>
<template>
  <main class="product ds-shell" :data-theme="theme" data-density="compact">
    <header class="mast">
      <a href="#flows" class="identity"><svg viewBox="0 0 28 28"><path d="M2 14h6l4-10 5 20 4-10h5" stroke="currentColor" stroke-width="2.4" fill="none"/></svg>Diag</a>
      <nav><a v-for="(label,k) in tabs" :key="k" :href="'#'+k" :aria-current="route===k||(k==='flows'&&route==='design')||(k==='runs'&&route==='run')">{{label}}</a></nav>
      <span class="grow"/>
      <span class="sub">本地工作区</span>
      <DsButton size="sm" @click="toggle">{{theme==='dark'?'浅色':'深色'}}</DsButton>
    </header>
    <div v-if="error" class="fault">{{error}} <button @click="error=''">关闭</button></div>
    <Design v-if="route==='design'&&flow&&catalog" :key="key" :initial="flow" :catalog="catalog" :theme="theme" @changed="dirty=$event" @reopen="flow=$event;dirty=false;key++" @run="run"/>
    <Instance v-else-if="route==='run'&&trace&&release" :key="key" :initial="trace" :release="release"/>
    <Projects v-else-if="route==='sources'"/>
    <div v-else-if="route" class="workspace">
      <aside v-if="route==='flows'" class="rail">
        <div class="rail-head line"><b class="grow">流程目录</b><DsButton size="sm" @click="editFolder('new')">新建子目录</DsButton></div>
        <div class="tree" role="tree" aria-label="流程目录">
          <button class="tree-item" :aria-current="!folder" @click="folder=''"><span class="grow">全部流程</span>{{active.length}}</button>
          <button class="tree-item" :aria-current="folder==='-'" @click="folder='-'"><span class="grow">未分类</span>{{active.filter(r=>!r.folder).length}}</button>
          <div v-for="d in visible" :key="d.id" class="tree-row" :style="{paddingLeft:(d.path.split('/').length-1)*14+'px'}" :aria-current="folder===d.id">
            <button v-if="dirs.some(x=>x.parent===d.id)" class="expand" :aria-label="folded.has(d.id)?'展开':'折叠'" @click="folded.has(d.id)?folded.delete(d.id):folded.add(d.id)">{{folded.has(d.id)?'+':'−'}}</button>
            <span v-else class="stub"></span>
            <button class="tree-item" role="treeitem" :title="d.path" :aria-selected="folder===d.id" @click="folder=d.id">
              <svg width="15" height="15" viewBox="0 0 16 16" fill="none" stroke="currentColor"><path d="M1.5 3h5l2 2h6v8h-13Z M2 6.5h12"/></svg>
              <span class="grow">{{d.name}}</span>{{active.filter(r=>matches(r,d)).length}}
            </button>
          </div>
        </div>
        <div class="line rail-actions"><DsButton size="sm" :disabled="!selected" @click="editFolder('rename')">重命名</DsButton><DsButton size="sm" :disabled="!selected" @click="editFolder('move')">移动父目录</DsButton><DsButton size="sm" :disabled="!selected" @click="editFolder('delete')">删除目录</DsButton></div>
      </aside>
      <div class="library">
      <div class="line">
        <h2>{{tabs[route]}}</h2>
        <span class="grow"/>
        <small v-if="route==='flows'">{{selected?.path||(folder==='-'?'未分类':'全部流程')}} · {{list.length}} 项</small>
        <DsInput v-model="query" placeholder="搜索名称或目录"/>
        <DsButton @click="load">刷新</DsButton>
        <template v-if="route==='flows'">
          <UploadButton label="导入流程" accept=".json,.zip" @pick="create"/>
          <DsButton variant="primary" @click="createNew">新建流程</DsButton>
        </template>
      </div>
      <table v-if="route==='runs'">
        <thead><tr><th>流程</th><th>方式</th><th>状态</th><th>到访</th><th>启动时间</th><th>固定修订</th></tr></thead>
        <tbody><tr v-for="r in history.filter(r=>r.Name.includes(query))" :key="r.ID">
          <td><button class="link" @click="run(r.ID)">{{r.Name}}</button></td><td>{{modes[r.Mode]}}</td><td>{{caption(r.Status)}}</td><td>{{r.Visits?.length}}</td><td>{{r.Started}}</td><td>{{r.Digest.slice(0,12)}}</td>
        </tr></tbody>
      </table>
      <table v-else>
        <thead><tr><th>诊断流程</th><th>目录</th><th>节点</th><th>最新版本</th><th>修改时间</th><th>操作</th></tr></thead>
        <tbody><tr v-for="r in list" :key="r.id">
          <td><button class="link" :disabled="r.trashed" @click="open(r.id)">{{r.name}}</button> <small v-if="r.working">{{r.owner||"有暂存"}}</small></td>
          <td>{{r.folder||'根目录'}}</td><td>{{r.size}}</td><td>{{r.count?'v'+r.count:'未发布'}}</td><td>{{r.updated}}</td>
          <td><div class="line">
            <DsButton v-if="r.trashed" @click="action(r,'restore')">恢复</DsButton>
            <template v-else>
              <DsButton @click="open(r.id)">设计</DsButton>
              <DsButton :disabled="!r.count" @click="action(r,'start')">启动诊断</DsButton>
              <DsButton variant="ghost" @click="savePackage('flow',r.id).catch(e=>error=fail(e))">导出流程包</DsButton>
              <DsButton variant="ghost" @click="action(r,'folder')">移动</DsButton>
              <DsButton variant="ghost" @click="action(r,'trash')">回收</DsButton>
            </template>
          </div></td>
        </tr></tbody>
      </table>
      <p v-if="route==='flows'&&!list.length">没有匹配的流程。新建诊断流程，或导入已保存的流程文件。</p>
      <p v-if="route==='runs'&&!history.length">尚无诊断记录。</p>
    </div>
    </div>
    <Overlay/>
    <Launch v-if="launch" :flow="launch" @cancel="launch=undefined" @run="run"/>
  </main>
</template>