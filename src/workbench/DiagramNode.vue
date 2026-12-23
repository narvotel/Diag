<script setup lang="ts">
import type { DiagramField, DiagramShape } from './types'

defineProps<{
  shape: DiagramShape
  title: string
  label?: string
  caption?: string
  detail?: string
  tooltip?: string
  fields?: readonly DiagramField[]
  density?: 'compact' | 'minimal'
  selected?: boolean
  emphasized?: boolean
  dashed?: boolean
  stroke?: string
}>()
</script>

<template>
  <div
    class="diagram-node"
    :class="{ selected, dashed, emphasized: selected || emphasized }"
    :data-shape="shape"
    :data-density="density"
    :style="{ '--outline': stroke || undefined }"
  >
    <template v-if="shape === 'card'">
      <div class="block-head">
        <span v-if="label">«{{ label }}»</span>
        <strong :title="tooltip || title">{{ title }}</strong>
      </div>
      <div v-for="field in fields" :key="field.key" class="block-row">
        <slot name="field" :field="field">
          <span>{{ field.label }}</span>
          <span class="block-value" :title="field.value">{{ field.value }}</span>
        </slot>
      </div>
    </template>
    <template v-else-if="shape === 'diamond'">
      <svg class="role-shape" viewBox="0 0 164 84" preserveAspectRatio="none" aria-hidden="true">
        <polygon points="82,1 162,42 82,83 2,42" />
      </svg>
      <div class="decision-name" :title="tooltip || title">
        <strong>{{ title }}</strong>
        <span v-if="caption">{{ caption }}</span>
      </div>
      <span v-if="detail" class="decision-detail" :title="detail">{{ detail }}</span>
    </template>
    <template v-else>
      <svg class="role-shape" viewBox="0 0 36 36" aria-hidden="true">
        <circle v-if="shape === 'double-circle'" cx="18" cy="18" r="17" />
        <circle class="solid" cx="18" cy="18" :r="shape === 'circle' ? 16 : 11" />
      </svg>
      <div class="role-caption" :title="tooltip || title">
        <strong>{{ title }}</strong>
        <span v-if="caption">{{ caption }}</span>
      </div>
    </template>
    <div v-if="$slots.badges" class="block-state"><slot name="badges" /></div>
  </div>
</template>

<style scoped>
.diagram-node {
  position: relative;
  box-sizing: border-box;
  width: 100%;
  height: 100%;
  color: var(--diagram-text);
  font-size: 12px;
  line-height: 1.4;
  --outline: var(--diagram-stroke);
  --shape-fill: var(--diagram-paper);
}
.selected {
  --outline: var(--diagram-accent);
  --shape-fill: var(--diagram-highlight);
}
.diagram-node[data-shape="card"] {
  display: flex;
  flex-direction: column;
  border-radius: 4px;
  border: 1px solid var(--outline);
  background: var(--diagram-paper);
}
.diagram-node[data-shape="card"].emphasized { outline: 1px solid var(--outline); }
.diagram-node[data-shape="card"].dashed { border-style: dashed; }
.dashed .role-shape { stroke-dasharray: 5 3; }
.dashed .block-head { background: var(--diagram-faint); }

.block-head,
.block-row {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 27px;
  padding: 0 9px;
  white-space: nowrap;
}

.block-head {
  flex: none;
  background: var(--diagram-head);
  border-bottom: 1px solid var(--diagram-line);
  border-radius: 4px 4px 0 0;
}

.block-head span,
.decision-name span,
.role-caption span,
.decision-detail {
  font-size: 11px;
  color: var(--diagram-muted);
}

.block-head strong,
.role-caption strong,
.role-caption span,
.decision-detail,
.block-value {
  display: block;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.block-head strong {
  flex: 1;
  text-align: center;
  font-size: 14px;
}

.block-row { justify-content: space-between; }
.block-row { flex: 1; min-height: 0; }
.block-row + .block-row { border-top: 1px solid var(--diagram-faint); }
.block-row > :first-child { flex: none; }
.block-value { font-weight: 600; color: var(--diagram-accent); }

.role-shape {
  width: 100%;
  height: 100%;
  display: block;
  fill: var(--shape-fill);
  stroke: var(--outline);
  stroke-width: 1.5;
}

.role-shape .solid { fill: var(--diagram-text); }
.diagram-node.emphasized .role-shape {
  stroke-width: 2.5;
}

.decision-name,
.role-caption,
.decision-detail,
.block-state {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
  text-align: center;
}

.decision-name { top: 50%; transform: translate(-50%, -50%); width: 65%; }
.decision-name strong {
  display: -webkit-box;
  overflow: hidden;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  font-size: 14px;
  line-height: 16px;
  overflow-wrap: anywhere;
}
.decision-name span { display: block; line-height: 14px; }
.role-caption { top: calc(100% + 3px); width: 136px; font-size: 14px; line-height: 18px; }
.decision-detail { bottom: 100%; max-width: 100%; }
.block-state {
  bottom: calc(100% + 3px);
  display: flex;
  gap: 4px;
  align-items: center;
  width: max-content;
  white-space: nowrap;
  background: var(--diagram-paper);
}
.decision-detail + .block-state { bottom: calc(100% + 16px); }

.diagram-node[data-density="compact"] .block-row { font-size: 14px; }
.diagram-node[data-density="compact"] .block-head strong { font-size: 16px; }
.diagram-node[data-density="compact"] .decision-name span { font-size: 13px; }
.diagram-node[data-density="minimal"] .block-row { display: none; }
.diagram-node[data-density="minimal"] .block-head { height: 100%; flex-direction: column; gap: 0; }
.diagram-node[data-density="minimal"] .block-head strong {
  flex: none;
  max-width: 100%;
  font-size: 19px;
}

</style>
