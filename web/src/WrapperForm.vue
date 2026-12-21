<script setup lang="ts">
import {ref,computed} from 'vue'
import {DsInput,DsButton} from '@mbse/studio-vue'
import {api,fail} from './domain'
import {kinds,slots,views,dataType,type Entry,type Port} from './ui'
import ValueTree from './ValueTree.vue'
type MapField={kind:string;path?:string;value?:unknown}
type Definition={symbol:string;kind:string;objectBinding?:string;objectOutput?:string;inputs:Port[];outputs:Port[];publicInputs:Port[];publicOutputs:Port[];inputMap:Record<string,MapField>;outputMap:Record<string,MapField>}
export type Draft={slotRole?:string;defaultView?:string;id:string;version:string;name:string;module:string;generation:number;stage:string;sample:Record<string,unknown>;expected:Record<string,unknown>;constructor?:Record<string,unknown>;spec:Definition;signatureFingerprint?:string}
type Line={key:string;label:string;alias:string;type:string;required:boolean;mode:string;value?:unknown;sample?:unknown}
const props=defineProps<{base:string;entry:Entry;items:Entry[];draft?:Draft;readonly?:boolean}>()
const emit=defineEmits<{saved:[];close:[]}>()
const item=props.entry,d=props.draft,locked=!!props.readonly
const auth=ref(d?.id||item.name.replaceAll('.','_')),name=ref(d?.name||''),version=ref(d?.version||'1.0.0')
if(!locked&&d&&d.stage!=='returned')version.value=d.version.replace(/\d+$/,s=>String(Number(s)+1))
const object=ref(d?.spec.objectOutput||d?.spec.objectBinding||item.name.split('.')[0].toLowerCase())
const role=ref(d?.slotRole||''),view=ref(d?.defaultView||'metrics')
const options:Record<string,string>={number:'数值',text:'文本',judgment:'布尔','file-resource':'文件引用',collection:'数值数组'}
const owner=computed(()=>props.items.find(x=>x.name===item.name.split('.')[0]))
const constructorArgs=ref<Record<string,unknown>>({...d?.constructor})
const inputs=ref<Line[]>((item.parameters||[]).map(p=>{
  const t=dataType(p.type)
  return {key:p.name,alias:p.name,label:p.name,type:t==='boolean'?'judgment':t==='array'?'collection':t==='number'?'number':'text',
    mode:p.required?'source':'omit',value:item.defaults?.[p.name],required:p.required}
}))
const outputs=ref<Line[]>([])
const busy=ref(false),error=ref('')
function decode(p:Port,output=false):Line{
  const spec=d!.spec
  const m=spec.inputMap?.[p.key]
  const pub=output?spec.publicOutputs?.find(x=>spec.outputMap[x.key]?.path===p.key):spec.publicInputs?.find(x=>x.key===m?.path)
  const alias=pub?.key||p.key
  return {key:p.key,type:p.schema.type,label:pub?.label||p.label,alias,mode:output?'source':m?.kind||'omit',required:!!p.schema.required,value:pub?.value??m?.value,sample:(output?d!.expected:d!.sample)?.[alias]}
}
if(d){
  inputs.value=(d.spec.inputs||[]).map(p=>decode(p))
  outputs.value=(d.spec.outputs||[]).map(p=>decode(p,true))
}
function add(){
  const key=outputs.value.length?'value'+(outputs.value.length+1):'result'
  outputs.value.push({key,alias:key,label:'结果',type:'number',required:true,mode:'source'})
}
function port(x:Line,expose=false):Port{
  return {key:expose?x.alias:x.key,label:expose?x.label:x.key,schema:{type:x.type,required:x.required,...(x.type==='collection'?{item:{type:'number',required:true}}:{})}}
}
async function save(){
  busy.value=true;error.value=''
  try{
    const spec:Definition={symbol:item.name,kind:item.kind,inputs:[],outputs:[],publicInputs:[],publicOutputs:[],inputMap:{},outputMap:{}}
    const sample:Record<string,unknown>={},expected:Record<string,unknown>={}
    if(item.kind==='constructor')spec.objectOutput=object.value
    if(item.kind==='instance_method')spec.objectBinding=object.value
    for(const x of inputs.value){
      if(x.mode==='omit')continue
      spec.inputs.push(port(x))
      if(x.mode==='literal'){
        spec.inputMap[x.key]={kind:'literal',value:x.value}
      }else{
        spec.publicInputs.push({...port(x,true),value:x.value})
        spec.inputMap[x.key]={kind:'source',path:x.alias}
        if(x.sample!==undefined)sample[x.alias]=x.sample
        else if(x.value===undefined)throw Error('请填写试跑值或默认值 · '+x.alias)
      }
    }
    for(const x of outputs.value){
      spec.outputs.push(port(x));spec.publicOutputs.push(port(x,true))
      spec.outputMap[x.alias]={kind:'source',path:x.key}
      if(x.sample===undefined)throw Error('请填写预期值 · '+x.alias)
      expected[x.alias]=x.sample
    }
    await api(props.base,{id:auth.value,name:name.value,version:version.value,module:item.module,slotRole:role.value||undefined,defaultView:role.value==='present'?view.value:undefined,spec,sample,expected,signatureFingerprint:item.signatureFingerprint,constructor:constructorArgs.value},'admin')
    emit('saved')
  }catch(e){error.value=fail(e)}
  finally{busy.value=false}
}
</script>
<template>
  <div class="stack wrapper-form">
    <div class="line section-name">
      <b class="grow">{{locked?'封装复核':'封装业务接口'}} · {{item.name}}</b>
      <span>{{kinds[item.kind]}}</span><DsButton @click="emit('close')">返回目录</DsButton>
    </div>
    <div v-if="item.docstring&&!item.docstring.startsWith('Initialize self.')"  class="sub">{{item.docstring}}</div>
    <fieldset :disabled="locked||busy" class="stack">
      <div class="columns">
        <label>业务名称<DsInput aria-label="业务名称" v-model="name" placeholder="中文名称"/></label>
        <label>接口标识<DsInput aria-label="接口标识" v-model="auth"/></label>
        <label>版本号<DsInput aria-label="版本号" v-model="version"/></label>
        <label v-if="['constructor','instance_method'].includes(item.kind)">{{item.kind==='constructor'?'输出对象':'绑定对象'}}<DsInput aria-label="对象句柄" v-model="object"/></label>
      </div>
      <div class="line wrap">
        <label v-if="item.kind!=='constructor'" class="grow">默认诊断槽位
          <select v-model="role" aria-label="默认诊断槽位">
            <option value="">自动推断</option>
            <option v-for="key in (['fetch','process','present','decide'] as const)" :key="key" :value="key">{{slots[key]}}</option>
          </select>
        </label>
        <small v-else>构造器将挂载到开始节点的构造槽。</small>
        <label v-if="role==='present'" class="grow">默认展示类型
          <select v-model="view" aria-label="默认展示类型"><option v-for="(label,key) in views" :key="key" :value="key">{{label}}</option></select>
        </label>
        <small>公开输入默认值会随图元填入。敏感值请勿公开，试跑输入仅供验真。</small>
      </div>
      <template v-if="item.kind==='instance_method'">
        <b>试跑用构造参数 · {{item.name.split('.')[0]}}</b>
        <div class="columns">
          <label v-for="p in owner?.parameters" :key="p.name">{{p.name}}{{p.required?' *':''}}<ValueTree v-model="constructorArgs[p.name]" :label="'构造 '+p.name" :type="p.type"/></label>
          <ValueTree v-if="!owner" v-model="constructorArgs" type="object"/>
        </div>
      </template>
      <b>输入映射 · {{inputs.length}}</b>
      <div class="port-table">
        <div class="port-row head"><span>原形参</span><span>映射方式</span><span>端口类型</span><span>公开标识</span><span>显示名</span><span>默认 / 常量</span><span>试跑输入</span></div>
        <div v-for="x in inputs" :key="x.key" class="port-row">
          <span>{{x.key}}{{x.required?' *':''}}</span>
          <select v-model="x.mode" :aria-label="x.key+' 映射'"><option value="source">公开端口</option><option value="literal">固定常量</option><option v-if="!x.required" value="omit">函数默认</option></select>
          <template v-if="x.mode!=='omit'">
            <select v-model="x.type" @change="x.value=undefined;x.sample=undefined" :aria-label="x.key+' 类型'"><option v-for="(label,t) in options" :value="t" :key="t">{{label}}</option></select>
            <DsInput v-model="x.alias" :disabled="x.mode!=='source'" :aria-label="x.key+' 公开标识'"/>
            <DsInput v-model="x.label" :disabled="x.mode!=='source'" :aria-label="x.key+' 显示名'"/>
            <ValueTree :type="x.type" v-model="x.value" :label="x.key+' 默认'"/>
            <ValueTree v-if="x.mode==='source'" :type="x.type" v-model="x.sample" :label="x.key+' 试跑'"/>
          </template>
        </div>
      </div>
      <template v-if="item.kind!=='constructor'">
        <div class="line"><b class="grow">返回映射 · {{outputs.length}}</b><DsButton v-if="!locked" size="sm" @click="add">新增返回端口</DsButton></div>
        <div class="port-table">
          <div class="port-row out head"><span>返回字段</span><span>端口类型</span><span>公开标识</span><span>显示名</span><span>预期值</span><span/></div>
          <div class="port-row out" v-for="(x,i) in outputs" :key="i">
            <DsInput v-model="x.key" aria-label="返回字段"/>
            <select v-model="x.type" aria-label="返回类型" @change="x.sample=undefined"><option v-for="(label,t) in options" :value="t" :key="t">{{label}}</option></select>
            <DsInput v-model="x.alias" aria-label="返回标识"/>
            <DsInput v-model="x.label" aria-label="返回显示名"/>
            <ValueTree :type="x.type" v-model="x.sample" :label="x.key+' 预期'"/>
            <DsButton v-if="!locked" size="sm" @click="outputs.splice(i,1)">移除</DsButton>
          </div>
        </div>
      </template>
    </fieldset>
    <small v-if="d?.stage==='returned'">退回修订保留原版本号，保存后重新试跑。</small>
    <small v-else-if="!locked">已登记的版本保留原契约。修改请使用新版本号。试跑结果须与预期逐项一致。</small>
    <p v-if="error" class="bad">{{error}}</p>
    <div class="line" v-if="!locked"><DsButton variant="primary" :disabled="busy||!name.trim()||!auth.trim()" @click="save">保存封装草稿</DsButton></div>
  </div>
</template>
