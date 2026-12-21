<script setup lang="ts">
import {DsButton} from '@mbse/studio-vue'
const props=defineProps<{accept?:string;label:string}>()
const emit=defineEmits<{pick:[File]}>()
function choose(){
  const picker=document.createElement('input')
  picker.type='file'
  picker.accept=props.accept||''
  picker.onchange=()=>{const f=picker.files?.[0];if(f)emit('pick',f)}
  picker.click()
}
</script>
<template>
  <DsButton class="upload" @click="choose"><svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4"><path d="M8 11V2M4 6l4-4 4 4M2 10v4h12v-4"/></svg>{{label}}</DsButton>
</template>
