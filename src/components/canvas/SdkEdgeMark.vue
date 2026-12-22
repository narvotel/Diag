<script setup lang="ts">
import type { Point } from '@mbse/flow-canvas-vue'
import type { EdgeBranchData } from '@/components/edges'

defineProps<{ data: EdgeBranchData; point: Point }>()
</script>

<template>
  <g
    class="path-mark"
    :class="[data.branch, data.trail, {
      faded: data.faded, flowing: data.flowing, invalid: data.issues.length,
    }]"
    :transform="`translate(${point.x} ${point.y - (data.branch ? 20 : 0)})`"
  >
    <g v-if="data.issues.length" class="edge-alert">
      <title>{{ data.issues.map((issue) => issue.message).join('\n') }}</title>
      <circle r="9" :fill="data.issues[0].level === 'error' ? '#dc2626' : '#d97706'" />
      <text text-anchor="middle" fill="white" y="4" font-size="12" font-weight="700">!</text>
    </g>
  </g>
</template>

<style>
/* SDK 提供逐边插槽；用同组的标记区分实际走过、回退作废和从未经过。 */
.flow-canvas .fc-edge:has(.path-mark.yes) { --fc-muted: #16a34a; }
.flow-canvas .fc-edge:has(.path-mark.no) { --fc-muted: #dc2626; }
.flow-canvas .fc-edge:has(.path-mark.taken) .fc-edge__line { stroke-width: 2.4; }
.flow-canvas .fc-edge:has(.path-mark.faded:not(.invalid)) { opacity: 0.25; }
.flow-canvas .fc-edge:has(.path-mark.dropped) .fc-edge__line {
  stroke-dasharray: 5 4;
  opacity: 0.5;
}
.flow-canvas .fc-edge:has(.path-mark.invalid) .fc-edge__line { stroke-dasharray: 6 4; }
.flow-canvas .fc-edge:has(.path-mark.flowing) .fc-edge__line {
  stroke-dasharray: 7 5;
  stroke-width: 2.5;
  animation: diagnosis-edge-flow 0.7s linear infinite;
}
@keyframes diagnosis-edge-flow { to { stroke-dashoffset: -12; } }
@media (prefers-reduced-motion: reduce) {
  .flow-canvas .fc-edge:has(.path-mark.flowing) .fc-edge__line { animation: none; }
}
</style>
