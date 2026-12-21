<script setup lang="ts">
import {ref,watch} from 'vue'
import {type Parameter} from './domain'
import ValueTree from './ValueTree.vue'
const props=defineProps<{params:Parameter[];defaults?:Record<string,unknown>}>()
const raw=ref<Record<string,unknown>>({})
watch(()=>props.params,ps=>{
  raw.value=Object.fromEntries(ps.map(p=>[p.name,p.default??props.defaults?.[p.name]]))
},{immediate:true})
function values(){return Object.fromEntries(Object.entries(raw.value).filter(([,v])=>v!==undefined&&v!==''))}
defineExpose({values})
</script>
<template>
  <div v-for="p in params" :key="p.name" class="labeled">
    {{p.label||p.name}}{{p.required?' *':''}}
    <ValueTree v-model="raw[p.name]" :type="p.type" :label="p.label||p.name"/>
  </div>
</template>
