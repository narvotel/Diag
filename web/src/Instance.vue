<script setup lang="ts">
import {computed,ref,shallowRef,watch} from 'vue'
import {DsButton} from '@mbse/studio-vue'
import {FlowCanvas} from '@mbse/flow-canvas-vue'
import {savePackage,api,caption,clone,config,download,fail,modes,type Release,type Trace,type Visit} from './domain'
import {ask} from './ui'
import {useRunEvents} from './runEvents'
import ResultImages from './ResultImages.vue'
import ReadingPlot from './ReadingPlot.vue'
import Parameters from './Parameters.vue'
const props=defineProps<{initial:Trace;release:Release}>()
const run=shallowRef(props.initial)
const visits=computed(()=>run.value.Visits||[])
const graph=clone(props.release.Process.graph)
const target=(id:string)=>graph.nodes.find(n=>n.id===id)
// Keep decision text at the SDK ports, away from shared edge midpoints.
for(const edge of graph.edges){
  if(['yes','no'].includes(edge.sourcePort||'')&&['是','否'].includes(edge.label||''))edge.label=''
}
const trace=computed(()=>{
  const map=new Map<string,'passed'>()
  for(const v of visits.value.filter(v=>v.Current)){
    const parent=visits.value.find(a=>a.ID===v.Parent)
    const edge=graph.edges.find(e=>e.source===parent?.Node&&e.target===v.Node&&(!['yes','no'].includes(parent?.Route||'') || e.sourcePort===parent?.Route || visits.value.some(x=>x.Kind==='rollback'&&x.Parent===v.Parent&&x.Route===e.sourcePort)))
    if(edge)map.set(edge.id,'passed')
  }
  return map
})
const focus=ref(''),error=ref(''),reason=ref(''),busy=ref(false),back=ref(false)
const sync=useRunEvents(run,busy)
const inputs=config(graph.nodes.find(n=>n.kind==='start')).inputs
const inputLabel=(key:string)=>inputs?.find(p=>p.name===key)?.label||key
const slotNames:Record<string,string>={constructs:'构造',fetch:'拉取',process:'处理',present:'展示',decide:'判定'}
const failureNames={route:'排查失败',execution:'执行报错'}
function failure(v:Visit){
  if(!['failure','failed','cancelled'].includes(v.Status))return
  if(v.Reason?.startsWith('route/'))return 'route'
  if(v.Reason?.startsWith('execution/')||v.Status==='failure')return 'execution'
}
function detail(v:Visit){
  if(failure(v)==='route')return '无匹配分支，本分支已自然结束。'
  if(failure(v)==='execution'){
    if(v.Reason==='execution/interrupted')return '接口执行中断'
    const parts=v.Reason?.split(' · ').slice(1)||[]
    if(parts[0]===v.Node)parts.shift()
    return parts.join(' · ')||'接口调用异常'
  }
  return v.Reason
}
const problems=computed(()=>visits.value.filter(v=>v.Current&&failure(v)))
const incident=computed(()=>problems.value.find(v=>v.Task)||problems.value.at(-1))
function asset(f:{name:string;hash:string}){
  return '/api/files/'+encodeURIComponent(f.hash)+'?name='+encodeURIComponent(f.name)
}
const previewable=(name:string)=>/\.(png|jpe?g|gif|webp|pdf|txt|csv)$/i.test(name)
const selected=computed(()=>visits.value.find(v=>v.ID===focus.value)||visits.value.find(v=>v.Task)||(run.value.Status==='failed'&&incident.value)||visits.value.at(-1))
watch(()=>[selected.value?.ID,selected.value?.Task,selected.value?.Current,run.value.Generation].join('/'),()=>{
  reason.value=''
  back.value=false
},{flush:'sync'})
const node=computed(()=>target(selected.value?.Node||''))
const data=computed(()=>config(node.value))
const params=ref<InstanceType<typeof Parameters>>()
const choices=computed(()=>{
  const v=selected.value
  if(!v)return []
  const mode=back.value?v.Kind:v.Status
  const actions:Record<string,string[]>={
    decision:['是','否'],investigation:['是','否'],after_success:['结束本轮','继续排查'],failure:['结束分支'],parameters:['提交现场参数']
  }
  if(['choice','category'].includes(mode))
    return graph.edges.filter(e=>e.source===v.Node).map(e=>({key:e.target,label:target(e.target)?.title}))
  const keys:Record<string,string[]>={decision:['yes','no'],investigation:['yes','no'],after_success:['finish','continue'],failure:['finish']}
  return (actions[mode]||[back.value?'从此处继续':'确认完成']).map((label,i)=>({label,key:keys[mode]?.[i]||'default'}))
})
function select(v?:Visit){focus.value=v?.ID||'';back.value=false;reason.value='';error.value=''}
async function send(action:string,choice='',mode=''){
  if(busy.value)return
  const v=selected.value
  if(!v&&action!=='stop')return
  if(action==='stop'&&await ask({title:'终止诊断',message:'确定终止本次诊断？当前待办将失效。',danger:true})===null)return
  busy.value=true
  try{
    run.value=await api<Trace>('runs/'+run.value.ID,{action,mode,limit:2,task:v?.Task,target:v?.ID,choice,reason:reason.value,values:action==='answer'?params.value?.values():undefined})
    select()
  }catch(e){error.value=fail(e)}
  finally{busy.value=false}
}
const view=computed(()=>selected.value?.Result?.view)
const table=computed(()=>view.value?.value as {columns?:string[];rows?:unknown[][]})
const rows=computed(()=>{
  const value=view.value?.value
  return table.value?.rows || (Array.isArray(value)?value:typeof value==='object'&&value?Object.entries(value).map(([label,value])=>({label,value})):[])
})
function canReturn(v:Visit){
  return v.Current&&v.Status==='done'&&!['start','escalation','problemSolved'].includes(v.Kind)
}
const previous=computed(()=>visits.value.slice(0,visits.value.indexOf(selected.value!)).reverse().find(canReturn))
const guidance=computed(()=>{
  if(!selected.value?.Task)return '此到访已结束，无需答复。'
  return previous.value?'接口异常，已挂起。请选择有效到访回退，或结束分支。':'接口异常，已挂起。此前无可回退到访，请结束分支。'
})
const problem=computed(()=>selected.value&&failure(selected.value))
</script>
<template>
  <div class="instance">
    <div class="tools">
      <b>{{run.Name}}</b><span class="chip">v{{release.Number}}</span><span>{{modes[run.Mode]}}</span>
      <span v-if="!incident||run.Status!=='failed'" class="chip">{{caption(run.Status)}}</span>
      <button v-if="incident" class="incident" :class="failure(incident)" @click="select(incident)">{{failureNames[failure(incident)!]}} · {{incident.Task?'待人工处理':incident.Status==='cancelled'?'已取消':'分支结束'}}</button>
      <small class="sync" role="status">{{sync}}</small><small>代次 {{run.Generation}} · 并发 {{run.Peak}} / {{run.Limit}}</small>
      <span class="grow"/>
      <template v-if="run.Status==='waiting'&&run.Mode==='manual'">
        <DsButton :disabled="busy" @click="send('switch','','serial')">转自动串行</DsButton>
        <DsButton :disabled="busy" @click="send('switch','','parallel')">转自动并行</DsButton>
      </template>
      <DsButton v-if="run.Mode!=='manual'" @click="savePackage('code',run.ID).catch(e=>error=fail(e))">离线包</DsButton>
      <DsButton @click="download(run.Name+'-记录',run)">导出记录</DsButton>
      <DsButton v-if="['running','waiting'].includes(run.Status)" :disabled="busy" @click="send('stop')">终止</DsButton>
    </div>
    <section class="replay">
      <FlowCanvas :graph="graph" readonly show-exit-labels :selected-node-ids="selected?[selected.Node]:[]" :edge-trace="trace"
        @update:selected-node-ids="ids=>{if(ids.length)select(visits.slice().reverse().find(v=>v.Node===ids[0]))}"/>
      <div class="log">
        <table>
          <thead><tr><th>到访</th><th>节点</th><th>状态</th><th>出口</th><th>复核记录</th><th>时间</th></tr></thead>
          <tbody><tr v-for="(v,i) in visits" :key="v.ID" :class="{active:v.ID===selected?.ID,dim:!v.Current}" @click="select(v)">
            <td>{{i+1}} / G{{v.Generation}}</td><td><button class="link">{{v.Title}}</button></td>
            <td><span v-if="failure(v)" class="incident" :class="failure(v)">{{failureNames[failure(v)!]}}</span><span v-else-if="v.Current">{{caption(v.Status)}}</span><span v-if="!v.Current">已失效</span></td><td>{{v.Route==='yes'?'是':v.Route==='no'?'否':target(v.Route)?.title||'—'}}</td>
            <td class="comment">{{detail(v)}}</td><td>{{v.Started.slice(11)}}</td>
          </tr></tbody>
        </table>
      </div>
    </section>
    <aside class="inspector scroll stack" v-if="!selected"><h3>{{caption(run.Status)}}</h3><p :class="{bad:run.Status!=='running'}">{{run.Note||error||'正在准备目标业务接口…'}}</p></aside>
    <aside class="inspector scroll stack" v-else :key="selected.ID">
      <small>到访 #{{visits.indexOf(selected)+1}} · {{!selected.Current?'历史记录':problem?failureNames[problem]:caption(selected.Status)}}</small>
      <h2>{{selected.Title}}</h2>
      <div v-if="problem" class="incident explanation" :class="problem">
        <strong>{{failureNames[problem]}}</strong>
        <div>{{detail(selected)}}</div>
        <div v-if="problem==='execution'">{{guidance}}</div>
      </div>
      <div v-for="f in release.Process.fields[selected.Node]?.filter(f=>f.value)" :key="f.key"><small>{{f.label}}</small><div>{{f.value}}</div></div>
      <div v-if="data.attachments?.length" class="attachments">
        <div v-for="file in data.attachments" :key="file.hash+file.name" class="line">
          <span class="grow">{{file.name}}</span>
          <a v-if="previewable(file.name)" :href="asset(file)" target="_blank" rel="noopener noreferrer" :aria-label="'预览 '+file.name">预览</a>
          <a :href="asset(file)" :download="file.name" :aria-label="'下载 '+file.name">下载</a>
        </div>
      </div>
      <template v-if="view">
        <ResultImages v-if="view.type==='image'" :value="view.value"/>
        <div class="metrics" v-else-if="view.type==='metrics'">
          <div v-for="(m,i) in rows" :key="i"><small>{{m.label||m.name}}</small><strong>{{m.value}} {{m.unit}}</strong></div>
        </div>
        <table v-else-if="view.type==='table'"><thead v-if="table.columns"><tr><th v-for="col in table.columns" :key="col">{{col}}</th></tr></thead><tbody><tr v-for="(row,i) in rows" :key="i"><td v-for="(cell,j) in row" :key="j">{{cell}}</td></tr></tbody></table>
        <ReadingPlot v-else-if="view.type==='line'" :value="view.value"/>
        <pre v-else>{{view.value}}</pre>
      </template>
      <b v-if="selected.Reason&&!problem">{{selected.Reason}}</b>
      <template v-if="(selected.Task||back)&&run.Status==='waiting'">
        <h3>{{back?'回退并重选后继':problem?'人工处理':caption(selected.Status)}}</h3>
        <Parameters v-if="selected.Status==='parameters'" ref="params" :params="data.runtimeInputs||[]"/>
        <textarea v-if="back||!problem" v-model="reason" rows="3" :placeholder="back?'回退原因（必填）':selected.Status==='decision'?'判断依据（必填）':'补充记录'"/>
        <DsButton v-if="problem==='execution'&&previous" :disabled="busy" @click="select(previous);back=true">回退至「{{previous.Title}}」</DsButton>
        <DsButton v-for="c in choices" variant="primary" :key="c.key" :disabled="busy" @click="send(back?'rollback':'answer',c.key)">{{c.label}}</DsButton>
        <DsButton v-if="back" @click="back=false">取消回退</DsButton>
      </template>
      <template v-else-if="run.Status==='waiting'">
        <DsButton v-if="canReturn(selected)" @click="back=true">回退到本次到访</DsButton>
        <DsButton @click="select()">返回待办</DsButton>
      </template>
      <p v-if="error||run.Note" class="bad">{{error||run.Note}}</p>
      <section v-if="selected.Result?.calls?.length" class="calls">
        <h3>调用记录</h3>
        <div v-for="(c,i) in selected.Result.calls" :key="i" class="line"><small>{{slotNames[c.slot]||'调用'}}</small>{{c.interface}}<small v-if="c.cached">已用缓存</small></div>
      </section>
      <h3>启动参数</h3>
      <div v-for="(v,k) in run.Inputs" :key="k" class="line"><small>{{inputLabel(k)}}</small>{{v}}</div>
      <small>修订 {{run.Digest.slice(0,16)}}</small>
    </aside>
  </div>
</template>
<style scoped>
.instance {--route:#865000;--execution:#ad2525}
[data-theme=dark] .instance {--route:#f3bc62;--execution:#ff9999}
.incident {padding:2px 6px;font:inherit;font-weight:600;white-space:nowrap;background:var(--surface);border:1px solid currentColor}
button.incident {cursor:pointer}
.route {color:var(--route)}
.execution {color:var(--execution)}
.explanation {white-space:normal;line-height:1.6;font-weight:400;padding:8px 10px;border-left-width:3px}
.comment {max-width:320px;overflow-wrap:anywhere}
.calls .line,.attachments .line {padding:5px 0;border-bottom:1px solid var(--line)}
.calls small {min-width:3em}
.attachments a {flex:none}
.replay {--ink-secondary:var(--text);--bg-panel:var(--bg)}
.replay :deep(.fc-port text) {font-size:14px!important}
.replay :deep(.fc-port[data-fc-port="no"] text) {transform:translateY(26px)}
</style>
