<script setup lang="ts">
import { computed, ref } from 'vue'

const props = defineProps<{
  id: string
  label: string
  minWidth: number
  maxWidth: number
  defaultWidth: number
}>()
const width = defineModel<number>('width', { required: true })
const expanded = defineModel<boolean>('expanded', { default: true })
const emit = defineEmits<{ resizeEnd: [width: number] }>()
const toggleLabel = computed(() => (expanded.value ? '收起' : '展开') + props.label)
const drag = ref<{ pointer: number; x: number; width: number } | null>(null)

function clamp(value: number) {
  return Math.min(props.maxWidth, Math.max(props.minWidth, value))
}

function start(event: PointerEvent) {
  if (!event.isPrimary || event.button !== 0) return
  const handle = event.currentTarget as HTMLElement
  handle.setPointerCapture(event.pointerId)
  drag.value = { pointer: event.pointerId, x: event.clientX, width: width.value }
}

function move(event: PointerEvent) {
  const origin = drag.value
  if (origin?.pointer === event.pointerId) {
    width.value = clamp(origin.width + origin.x - event.clientX)
  }
}

function finish(event: PointerEvent) {
  if (event.pointerId !== drag.value?.pointer) return
  drag.value = null
  emit('resizeEnd', width.value)
}

function resize(value: number) {
  const next = clamp(value)
  width.value = next
  emit('resizeEnd', next)
}
</script>

<template>
  <div class="panel-dock">
    <button
      class="panel-toggle" type="button" :aria-controls="id" :aria-expanded="expanded"
      :aria-label="toggleLabel" :title="toggleLabel" @click="expanded = !expanded"
    >
      <slot name="toggle" :expanded="expanded">{{ expanded ? '›' : '‹' }}</slot>
    </button>
    <aside
      v-show="expanded" :id="id" class="panel" :aria-label="label"
      :style="{ width: clamp(width) + 'px' }"
    >
      <slot />
    </aside>
    <div
      v-show="expanded"
      class="panel-resizer"
      :class="{ active: !!drag }"
      role="separator" tabindex="0" aria-orientation="vertical" :aria-controls="id"
      :aria-label="label + '宽度'" :aria-valuemin="minWidth" :aria-valuemax="maxWidth"
      :aria-valuenow="clamp(width)" title="拖动调整宽度，双击还原"
      @pointerdown.prevent="start" @pointermove="move" @lostpointercapture="finish"
      @dblclick="resize(defaultWidth)" @keydown.left.stop.prevent="resize(width + 10)"
      @keydown.right.stop.prevent="resize(width - 10)"
    />
  </div>
</template>

<style scoped>
.panel-dock {
  display: flex;
  flex: none;
  position: relative;
}

.panel {
  position: relative;
  flex: none;
  box-sizing: border-box;
  min-width: 0;
  height: 100%;
  border-left: 1px solid var(--diagram-line);
  background: var(--diagram-paper);
  padding: 14px 16px 24px;
  overflow: auto;
}

/* 左缘的拖拽条压在边框上，留 6px 好抓，视觉上只比发丝线略重 */
.panel-resizer {
  position: absolute;
  top: 0;
  left: 0;
  bottom: 0;
  width: 6px;
  cursor: col-resize;
  touch-action: none;
  z-index: 4;
}

.panel-resizer:hover,
.panel-resizer.active {
  background: var(--diagram-highlight);
}

/* 展开与收起共用同一位置：整块贴在属性栏左边框外侧，收起后自然落在画布右缘 */
.panel-toggle {
  position: absolute;
  left: 0;
  top: 50%;
  transform: translate(-100%, -50%);
  z-index: 3;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 44px;
  padding: 0;
  border: 1px solid var(--diagram-line);
  border-right: none;
  border-radius: 6px 0 0 6px;
  background: var(--diagram-paper);
  color: var(--diagram-muted);
  cursor: pointer;
  transition: color 0.15s, border-color 0.15s;
}

.panel-toggle:hover {
  color: var(--diagram-accent);
  border-color: var(--diagram-accent);
}
</style>
