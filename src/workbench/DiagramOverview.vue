<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Bounds, OverviewLink, OverviewNode, Point, Size } from './types'

const props = defineProps<{
  nodes: readonly OverviewNode[]
  links: readonly OverviewLink[]
  bounds: Bounds | null
  viewport: Point & { zoom: number }
  dimensions: Size
  label: string
}>()
const emit = defineEmits<{ center: [x: number, y: number]; zoom: [zoom: number] }>()
const svg = ref<SVGSVGElement | null>(null)

const view = computed(() => ({
  x: -props.viewport.x / props.viewport.zoom,
  y: -props.viewport.y / props.viewport.zoom,
  width: props.dimensions.width / props.viewport.zoom,
  height: props.dimensions.height / props.viewport.zoom,
}))

const viewBox = computed(() => {
  const a = props.bounds ?? view.value
  const b = view.value
  const left = Math.min(a.x, b.x)
  const top = Math.min(a.y, b.y)
  const width = Math.max(a.x + a.width, b.x + b.width) - left
  const height = Math.max(a.y + a.height, b.y + b.height) - top
  const pad = Math.max(width, height, 1) * 0.035
  return [left - pad, top - pad, width + pad * 2, height + pad * 2].join(' ')
})

function center(x: number, y: number) {
  emit('center', x, y)
}

// 固定按下时的映射，拖出原有图面边界时也不会因缩略比例变化而跳动。
let drag: { id: number; inverse: DOMMatrix; dx: number; dy: number } | null = null

function pointerDown(event: PointerEvent) {
  if (!event.isPrimary || event.button !== 0) return
  const matrix = svg.value?.getScreenCTM()
  if (!matrix || !svg.value) return
  const inverse = matrix.inverse()
  const p = new DOMPoint(event.clientX, event.clientY).matrixTransform(inverse)
  const v = view.value
  const inside = p.x >= v.x && p.x <= v.x + v.width && p.y >= v.y && p.y <= v.y + v.height
  drag = {
    id: event.pointerId, inverse,
    dx: inside ? v.x + v.width / 2 - p.x : 0,
    dy: inside ? v.y + v.height / 2 - p.y : 0,
  }
  svg.value.setPointerCapture(event.pointerId)
  if (!inside) center(p.x, p.y)
}

function pointerMove(event: PointerEvent) {
  if (!drag || event.pointerId !== drag.id) return
  const p = new DOMPoint(event.clientX, event.clientY).matrixTransform(drag.inverse)
  center(p.x + drag.dx, p.y + drag.dy)
}

function endDrag(event: PointerEvent) {
  if (drag?.id === event.pointerId) drag = null
}

function wheelZoom(event: WheelEvent) {
  const unit = event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? 120 : 1
  emit('zoom', props.viewport.zoom * Math.exp(-event.deltaY * unit * 0.002))
}

function navigate(event: KeyboardEvent) {
  const v = view.value
  const cx = v.x + v.width / 2
  const cy = v.y + v.height / 2
  switch (event.key) {
    case 'ArrowLeft': center(cx - v.width / 4, cy); break
    case 'ArrowRight': center(cx + v.width / 4, cy); break
    case 'ArrowUp': center(cx, cy - v.height / 4); break
    case 'ArrowDown': center(cx, cy + v.height / 4); break
    case '+': case '=': emit('zoom', props.viewport.zoom * 1.2); break
    case '-': emit('zoom', props.viewport.zoom / 1.2); break
    default: return
  }
  event.preventDefault()
  event.stopPropagation()
}
</script>

<template>
  <svg
    ref="svg"
    class="overview"
    tabindex="0"
    role="group"
    :aria-label="label"
    :viewBox="viewBox"
    @pointerdown.stop="pointerDown"
    @pointermove.stop="pointerMove"
    @pointerup="endDrag"
    @pointercancel="endDrag"
    @lostpointercapture="endDrag"
    @wheel.stop.prevent="wheelZoom"
    @keydown="navigate"
  >
    <g aria-hidden="true" pointer-events="none">
      <path
        v-for="link in links" :key="link.id" :d="link.path" fill="none" :stroke="link.color || 'var(--diagram-muted)'"
        :opacity="link.faded ? 0.45 : 1" stroke-width="1.2" vector-effect="non-scaling-stroke"
      />
      <g
        v-for="card in nodes" :key="card.id" :transform="`translate(${card.x} ${card.y})`"
        :opacity="card.faded ? 0.55 : 1"
      >
        <slot name="node" :node="card">
          <g
            :stroke="card.selected ? 'var(--diagram-accent)' : 'var(--diagram-muted)'"
            :fill="card.selected ? 'var(--diagram-highlight)' : 'var(--diagram-paper)'"
            stroke-width="6"
          >
            <circle
              v-if="card.shape === 'circle' || card.shape === 'double-circle'"
              :cx="card.width / 2" :cy="card.height / 2"
              :r="Math.min(card.width, card.height) / 2" fill="var(--diagram-text)"
            />
            <template v-else>
              <polygon v-if="card.shape === 'diamond'"
                :points="`${card.width/2},0 ${card.width},${card.height/2} ${card.width/2},${card.height} 0,${card.height/2}`" />
              <rect v-else :width="card.width" :height="card.height" rx="4" />
              <text
                :x="card.width / 2" :y="card.height / 2 + 9" stroke="none"
                text-anchor="middle" fill="var(--diagram-text)" font-size="27"
              >{{ card.label }}</text>
            </template>
            <title>{{ card.title }}</title>
          </g>
        </slot>
      </g>
      <rect
        v-bind="view" fill="var(--diagram-accent)" fill-opacity="0.045"
        stroke="var(--diagram-accent)" stroke-width="1.5" vector-effect="non-scaling-stroke"
      />
    </g>
  </svg>
</template>

<style scoped>
.overview {
  display: block;
  width: clamp(140px, 18vw, 220px);
  height: auto;
  aspect-ratio: 8 / 5;
  border: 1px solid var(--diagram-line);
  border-radius: 6px;
  background: var(--diagram-paper);
  cursor: grab;
  touch-action: none;
  user-select: none;
}
.overview:active { cursor: grabbing; }
.overview:focus-visible { outline: 2px solid var(--diagram-accent); outline-offset: 2px; }
</style>
