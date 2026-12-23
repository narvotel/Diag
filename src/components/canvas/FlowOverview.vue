<script setup lang="ts">
import { computed } from 'vue'
import { DiagramOverview, type OverviewNode } from '@/workbench'
import { getBezierPath, getRectOfNodes, Panel, Position, useVueFlow } from '@vue-flow/core'
import { KIND_META } from '@/domain/kinds'
import type { NodeCardData } from '@/components/nodes'
import type { EdgeBranchData } from '@/components/edges'

import { edgeGeometry, graphBounds, nodeSize, type FlowGraph, type Viewport } from '@mbse/flow-canvas-vue'
import { cardPresets } from './sdkCanvas'

const props = defineProps<{
  sdk?: {
    graph: FlowGraph
    viewport: Viewport
    dimensions: { width: number; height: number }
    cardData: Map<string, NodeCardData>
    linkData: Map<string, EdgeBranchData>
    selectedIds: string[]
  }
}>()
const emit = defineEmits<{ center: [x: number, y: number]; zoom: [zoom: number] }>()
const flow = props.sdk ? null : useVueFlow()
const viewport = computed(() => props.sdk?.viewport ?? flow!.viewport.value)
const dimensions = computed(() => props.sdk?.dimensions ?? flow!.dimensions.value)
const visibleNodes = computed(() => flow?.getNodesInitialized.value.filter((node) => !node.hidden) ?? [])
const bounds = computed(() => props.sdk
  ? graphBounds(props.sdk.graph, cardPresets) ?? null
  : visibleNodes.value.length ? getRectOfNodes(visibleNodes.value) : null)
const displayNodes = computed(() => {
  const sdk = props.sdk
  if (!sdk) return visibleNodes.value
  return sdk.graph.nodes.map((node) => ({
    id: node.id, data: sdk.cardData.get(node.id), selected: sdk.selectedIds.includes(node.id),
    computedPosition: node.position, dimensions: nodeSize(node, cardPresets),
  }))
})
const cards = computed(() => displayNodes.value.map((node): OverviewNode => {
  const data = node.data as NodeCardData
  const title = Array.from(data.title || '未命名节点')
  const meta = KIND_META[data.kind]
  return {
    id: node.id, ...node.computedPosition, ...node.dimensions,
    color: meta.color, label: meta.label,
    shape: data.kind === 'start' || meta.terminal ? 'circle'
      : meta.branch === 'yesno' ? 'diamond' : 'card',
    title: title.length > 8 ? title.slice(0, 7).join('') + '…' : title.join(''),
    faded: data.trailState === 'unvisited', selected: data.selected || node.selected,
  }
}))

function overviewLink(id: string, path: string, data?: EdgeBranchData) {
  return {
    id, path, faded: data?.faded,
    color: props.sdk ? 'var(--diagram-muted)' : data?.branch === 'yes' ? '#16a34a' : data?.branch === 'no' ? '#dc2626' : '#8292a6',
  }
}

const links = computed(() => {
  const sdk = props.sdk
  if (sdk) return sdk.graph.edges.flatMap((edge) => {
    const geometry = edgeGeometry(edge, sdk.graph, cardPresets)
    return geometry ? [overviewLink(edge.id, geometry.path, sdk.linkData.get(edge.id))] : []
  })
  return flow!.getEdges.value.filter((edge) =>
    !edge.hidden && !edge.sourceNode.hidden && !edge.targetNode.hidden
    && [edge.sourceX, edge.sourceY, edge.targetX, edge.targetY].every(Number.isFinite),
  ).map((edge) => {
    const [path] = getBezierPath({
      sourceX: edge.sourceX, sourceY: edge.sourceY, sourcePosition: Position.Right,
      targetX: edge.targetX, targetY: edge.targetY, targetPosition: Position.Left,
    })
    return overviewLink(edge.id, path, edge.data)
  })
})

function center(x: number, y: number) {
  if (flow) void flow.setCenter(x, y, { zoom: viewport.value.zoom })
  else emit('center', x, y)
}

function zoomTo(level: number) {
  if (flow) void flow.zoomTo(level)
  else emit('zoom', level)
}

</script>

<template>
  <component :is="sdk ? 'div' : Panel" position="bottom-right" class="overview-panel"
    :class="{ 'sdk-overview': sdk }">
    <DiagramOverview
      class="nopan nodrag nowheel"
      label="流程小地图。方向键移动视野，加减键缩放。"
      :nodes="cards"
      :links="links"
      :viewport="viewport"
      :dimensions="dimensions"
      :bounds="bounds"
      @center="center"
      @zoom="zoomTo"
    >
      <template v-if="!sdk" #node="{ node: card }">
        <rect
          :width="card.width" :height="card.height" rx="8" class="card"
          :stroke="card.selected ? 'var(--el-color-primary)' : 'var(--el-border-color-dark)'"
          vector-effect="non-scaling-stroke"
        />
        <rect x="2" y="3" width="7" :height="Math.max(0, card.height - 6)" rx="3" :fill="card.color" />
        <text x="16" :y="card.height * 0.34" :fill="card.color" font-size="17">{{ card.label }}</text>
        <text x="16" :y="card.height * 0.72" class="card-title">{{ card.title }}</text>
        <template v-if="card.shape === 'diamond'">
          <circle :cx="card.width" :cy="card.height * 0.34" r="5" fill="#16a34a" />
          <circle :cx="card.width" :cy="card.height * 0.68" r="5" fill="#dc2626" />
        </template>
      </template>
    </DiagramOverview>
  </component>
</template>

<style scoped>
.sdk-overview { position: absolute; bottom: 12px; right: 12px; z-index: 4; }
.overview {
  --diagram-accent: var(--el-color-primary);
  --diagram-line: var(--el-border-color);
  --diagram-paper: var(--el-bg-color);
}
.card { fill: var(--el-bg-color-overlay); }
.card-title { fill: var(--el-text-color-primary); font-size: 23px; font-weight: 600; }
</style>
