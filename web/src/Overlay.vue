<script setup lang="ts">
import {ref,watch} from 'vue'
import {DsDialog,DsButton,DsInput} from '@mbse/studio-vue'
import {dialog} from './ui'
const input=ref('')
watch(dialog,d=>input.value=d?.value||'')
</script>
<template>
  <DsDialog v-if="dialog" open :title="dialog.title" width="420px" @close="dialog.done(null)">
    <form id="ask" class="stack" @submit.prevent="dialog.done(input.trim())">
      <div v-if="dialog.message">{{dialog.message}}</div>
      <label v-if="dialog.label">{{dialog.label}}
        <select v-if="dialog.choices" v-model="input" :aria-label="dialog.label">
          <option v-for="c in dialog.choices" :key="c.value" :value="c.value">{{c.text}}</option>
        </select>
        <DsInput v-else v-model="input" :aria-label="dialog.label" :placeholder="dialog.label"/>
      </label>
    </form>
    <template #footer>
      <DsButton @click="dialog.done(null)">取消</DsButton>
      <DsButton type="submit" form="ask" :disabled="!!dialog.label&&!dialog.choices&&!input.trim()" :variant="dialog.danger?'danger':'primary'">{{dialog.ok||'确定'}}</DsButton>
    </template>
  </DsDialog>
</template>
