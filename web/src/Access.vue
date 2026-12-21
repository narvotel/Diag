<script setup lang="ts">
import {ref} from 'vue'
import {DsDialog,DsInput,DsButton} from '@mbse/studio-vue'
import {token} from './domain'
const emit=defineEmits<{change:[]}>()
const open=ref(false),admin=ref(''),review=ref('')
function show(){admin.value=token('admin');review.value=token('review');open.value=true}
function close(){open.value=false;admin.value='';review.value=''}
function save(){
  for(const [role,value] of Object.entries({admin:admin.value,review:review.value})){
    if(value.trim())sessionStorage.setItem('diag.'+role,value.trim())
    else sessionStorage.removeItem('diag.'+role)
  }
  close();emit('change')
}
</script>
<template>
  <DsButton @click="show">凭据设置</DsButton>
  <DsDialog :open="open" title="工作区凭据" width="440px" @close="close">
    <form id="access" class="stack" autocomplete="off" @submit.prevent="save">
      <label>管理凭据<DsInput v-model="admin" aria-label="管理凭据" type="password" autocomplete="new-password" placeholder="登记工程、试跑、发布及接管"/></label>
      <label>审核凭据<DsInput v-model="review" aria-label="审核凭据" type="password" autocomplete="new-password" placeholder="独立复核已验真接口"/></label>
      <small>仅保留在本标签页的会话存储。留空可清除对应凭据。未配置时仍可浏览已发布接口。</small>
    </form>
    <template #footer><DsButton @click="close">取消</DsButton><DsButton type="submit" form="access" variant="primary">保存凭据</DsButton></template>
  </DsDialog>
</template>

<style scoped>
#access {white-space:normal;overflow-wrap:anywhere}
</style>
