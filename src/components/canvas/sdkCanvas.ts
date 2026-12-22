import { computed, ref, type Ref } from 'vue'
import { useElementSize } from '@vueuse/core'
import type {
  FlowCanvasInstance,
  FlowGraph,
  FlowNodePresets,
  FlowPort,
  Point,
  Viewport,
} from '@mbse/flow-canvas-vue'
import type { NodeCardData } from '@/components/nodes'
import type { EdgeBranchData } from '@/components/edges'
import { KIND_META } from '@/domain/kinds'

export const cardPresets: FlowNodePresets = {
  diagnosis: { shape: 'card', icon: 'none', width: 220, height: 112 },
}

type Card = { id: string; position: Point; data?: NodeCardData; connectable?: unknown }
type Link = { id: string; source: string; target: string; data?: EdgeBranchData }

function ports(card: Card, data: NodeCardData): FlowPort[] {
  const result: FlowPort[] = []
  if (data.kind !== 'start') result.push({ id: 'in', direction: 'in', side: 'left' })
  const branch = KIND_META[data.kind].branch
  if (branch === 'yesno') {
    result.push(
      { id: 'yes', direction: 'out', side: 'right', label: '是' },
      { id: 'no', direction: 'out', side: 'right', label: '否' },
    )
  } else if (branch === 'single' && !(data.kind === 'start' && card.connectable === false)) {
    result.push({ id: 'out', direction: 'out', side: 'right' })
  }
  return result
}

/** 只投影绘图字段。卡片内容、分支顺序与接口配置均由宿主持有。 */
export function projectGraph(cards: Card[], links: Link[]): FlowGraph {
  const sources = new Map(cards.map((card) => [card.id, card.data]))
  return {
    id: 'diagnosis',
    direction: 'LR',
    nodes: cards.map((card) => {
      const data = card.data!
      return {
        id: card.id,
        title: data.title || '未命名节点',
        position: { ...card.position },
        kind: data.kind,
        preset: 'diagnosis',
        ports: ports(card, data),
      }
    }),
    edges: links.map((edge) => {
      const source = sources.get(edge.source)
      const branched = source && KIND_META[source.kind].branch === 'yesno'
      return {
        id: edge.id,
        source: edge.source,
        target: edge.target,
        sourcePort: branched ? edge.data?.branch ?? 'yes' : 'out',
        targetPort: 'in',
        label: edge.data?.branch === 'yes' ? '是' : edge.data?.branch === 'no' ? '否' : '',
      }
    }),
  }
}

/** 保持工具栏、投放位置和小地图使用同一个视口，不创建第二个画布实例。 */
export function useSdkView(
  wrapper: Ref<HTMLElement | null>,
  canvas: Ref<FlowCanvasInstance | null>,
  selection: Ref<string[]>,
) {
  const { width, height } = useElementSize(wrapper)
  const dimensions = computed(() => ({ width: width.value, height: height.value }))
  const viewport = ref<Viewport>({ x: 0, y: 0, zoom: 1 })
  function sync() {
    if (canvas.value) viewport.value = canvas.value.getViewport()
  }
  function setViewport(view: Viewport) {
    canvas.value?.setViewport(view)
    sync()
  }
  function project(point: Point) {
    const { x, y, zoom } = viewport.value
    return { x: (point.x - x) / zoom, y: (point.y - y) / zoom }
  }
  function setCenter(x: number, y: number, options: { zoom: number; duration?: number }) {
    const zoom = Math.min(3, Math.max(0.15, options.zoom))
    setViewport({ x: width.value / 2 - x * zoom, y: height.value / 2 - y * zoom, zoom })
  }
  function zoomTo(zoom: number, _options?: { duration?: number }) {
    const p = project({ x: width.value / 2, y: height.value / 2 })
    setCenter(p.x, p.y, { zoom })
  }
  return {
    sync, viewport, dimensions, setViewport, project, setCenter, zoomTo,
    zoomIn: () => canvas.value?.zoomIn(),
    zoomOut: () => canvas.value?.zoomOut(),
    fitView: () => canvas.value?.fitView(),
    getSelectedNodes: computed(() => selection.value.map((id) => ({ id }))),
    connectionStartHandle: ref(false),
  }
}
