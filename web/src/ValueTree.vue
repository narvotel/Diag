<script setup lang="ts">
import {computed,ref} from 'vue'
import {DsButton,DsInput} from '@mbse/studio-vue'
import {dataType,emptyValue,types,valueKind} from './ui'
import {fail,upload} from './domain'
import UploadButton from './UploadButton.vue'
const props=defineProps<{modelValue?:unknown;type?:string;label?:string}>()
const emit=defineEmits<{'update:modelValue':[unknown]}>()
const key=ref(''),error=ref('')
const dynamic=computed(()=>!props.type||!types[dataType(props.type)]||dataType(props.type)==='json')
const kind=computed(()=>dynamic.value?valueKind(props.modelValue):dataType(props.type!))
const entries=computed(()=>Object.entries((props.modelValue??{}) as Record<string,unknown>))
const file=computed(()=>props.modelValue as {hash:string;name:string}|undefined)
const put=(x:unknown)=>emit('update:modelValue',x)
function change(name:string,v:unknown,remove=false){
  if(kind.value==='array'){
    const items=[...(props.modelValue as unknown[]||[])]
    if(remove)items.splice(Number(name),1)
    else items[Number(name)]=v
    put(items)
  }else{
    const item={...(props.modelValue as Record<string,unknown>)}
    if(remove)delete item[name]
    else item[name]=v
    put(item)
  }
}
function add(){
  const name=kind.value==='array'?String(entries.value.length):key.value.trim()
  if(!name||['prototype','constructor','__proto__'].includes(name)||entries.value.some(([k])=>k===name)){error.value='请输入有效且未重复的字段名';return}
  change(name,'');key.value='';error.value=''
}
async function attach(f:File){try{put(await upload(f));error.value=''}catch(e){error.value=fail(e)}}
</script>
<template>
  <div class="value-tree">
    <select v-if="dynamic" aria-label="值类型" :value="kind" @change="e=>{const t=(e.target as HTMLSelectElement).value;put(t==='null'?null:emptyValue(t))}">
      <option v-for="t in ['text','number','boolean','array','object','null']" :key="t" :value="t">{{types[t]||'空值'}}</option>
    </select>
    <select v-if="kind==='boolean'" :aria-label="label" :value="String(modelValue)" @change="e=>put((e.target as HTMLSelectElement).value==='true')">
      <option value="undefined" disabled>请选择</option><option value="true">是</option><option value="false">否</option>
    </select>
    <div v-else-if="kind==='array'||kind==='object'" class="nested">
      <div v-for="([k,value]) in entries" :key="k" class="line">
        <b>{{kind==='array'?Number(k)+1:k}}</b>
        <ValueTree :model-value="value" :label="k" @update:model-value="change(k,$event)"/>
        <DsButton size="sm" variant="ghost" @click="change(k,null,true)">移除</DsButton>
      </div>
      <div class="line"><DsInput v-if="kind==='object'" v-model="key" placeholder="字段名"/><DsButton size="sm" @click="add">{{kind==='array'?'添加元素':'添加字段'}}</DsButton></div>
    </div>
    <div v-else-if="kind==='file'" class="line wrap">
      <UploadButton :label="file?.hash?'更换文件':'选择文件'" @pick="attach"/>
      <template v-if="file?.hash"><a :href="'/api/files/'+file.hash" :download="file.name">{{file.name}}</a><DsButton size="sm" @click="put(undefined)">移除</DsButton></template>
    </div>
    <DsInput v-else-if="kind!=='null'" :aria-label="label" :model-value="String(modelValue??'')" :type="kind==='number'?'number':kind==='datetime'?'datetime-local':'text'" @update:model-value="put(kind==='number'?($event===''?undefined:Number($event)):$event)"/>
    <small v-if="error" class="bad">{{error}}</small>
  </div>
</template>
