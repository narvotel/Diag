<script setup lang="ts" generic="T extends string">
const props = defineProps<{
  value: T
  label: string
  color?: string
  dragType?: string
  disabled?: boolean
}>()

const emit = defineEmits<{ choose: [value: T] }>()

function drag(event: DragEvent) {
  if (props.disabled || !props.dragType || !event.dataTransfer) {
    event.preventDefault()
    return
  }
  event.dataTransfer.setData(props.dragType, props.value)
  event.dataTransfer.setData('text/plain', props.value)
  event.dataTransfer.effectAllowed = 'copy'
}
</script>

<template>
  <button
    type="button"
    class="palette-item"
    :disabled="disabled"
    :draggable="!disabled && !!dragType"
    @click="emit('choose', value)"
    @dragstart="drag"
  >
    <slot name="icon">
      <span class="swatch" aria-hidden="true" :style="{ background: color }" />
    </slot>
    <span>{{ label }}</span>
  </button>
</template>

<style scoped>
.palette-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 6px;
  border: 1px solid transparent;
  border-radius: 4px;
  background: none;
  font: inherit;
  font-size: 12px;
  text-align: left;
  cursor: grab;
}

.palette-item:focus-visible {
  outline: 2px solid var(--diagram-accent);
  outline-offset: 1px;
}

.palette-item:hover {
  border-color: var(--diagram-line);
  background: var(--diagram-faint);
}

.palette-item:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

.swatch {
  width: 8px;
  height: 8px;
  border-radius: 2px;
}

</style>
