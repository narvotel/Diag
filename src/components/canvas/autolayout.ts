import { layeredLayout } from '@/workbench'
import type { DocNode, FlowDoc, StoredFlow } from '@/domain/types'

const COL_GAP = 280
const ROW_GAP = 120

function isFiniteNumber(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

/** position 在类型上必填，导入的老文档却可能整个缺掉，或带着字符串坐标 */
function isPositioned(node: DocNode): boolean {
  const position = (node as { position?: { x?: unknown; y?: unknown } } | null)?.position
  if (!position || typeof position !== 'object') return false
  return isFiniteNumber(position.x) && isFiniteNumber(position.y)
}

/**
 * BFS 分层：列按最长路径深度，行按文档顺序。
 * 环里的节点没有稳定深度，与孤立节点一起放到最后一列。
 */
export function layoutDoc(doc: FlowDoc): FlowDoc {
  const nodes = doc.nodes ?? []
  const edges = doc.edges ?? []

  const position = layeredLayout(nodes.map((node) => node.id), edges, {
    columnGap: COL_GAP,
    rowGap: ROW_GAP,
  })
  return {
    ...doc,
    nodes: nodes.map((node) => ({
      ...node,
      position: position.get(node.id) ?? { ...node.position },
    })),
    edges: edges.map((edge) => ({ ...edge })),
  }
}

/** 旧数据可能仅缺少个别位置，不能因此移动用户排好的整张图。 */
export function ensureLayout(doc: FlowDoc): { doc: FlowDoc; changed: boolean } {
  const nodes = doc.nodes ?? []
  const fixed = nodes.filter(isPositioned)
  if (fixed.length === nodes.length) return { doc, changed: false }

  const layout = layoutDoc(doc)
  if (!fixed.length) return { doc: layout, changed: true }

  // 从拓扑层级建议的位置向下找空位，已补位的节点也参与避让。
  const occupied = fixed.map((node) => node.position)
  const placed = nodes.map((node, index) => {
    if (isPositioned(node)) return node
    const { x, y } = layout.nodes[index].position
    const column = occupied
      .filter((p) => Math.abs(p.x - x) < COL_GAP)
      .sort((a, b) => a.y - b.y)
    let top = y
    for (const p of column) {
      if (p.y >= top + ROW_GAP) break
      if (p.y > top - ROW_GAP) top = p.y + ROW_GAP
    }
    const position = { x, y: top }
    occupied.push(position)
    return { ...node, position }
  })
  return { doc: { ...doc, nodes: placed }, changed: true }
}

/** 格式 2 的位置单独保存。导入前补位，避免服务端用通用默认坐标覆盖缺失信息。 */
export function ensureStoredLayout(record: StoredFlow): StoredFlow {
  const { flow, presentation } = record
  if (!Array.isArray(flow?.nodes) || !Array.isArray(flow.edges)) return record
  if (presentation && presentation.format !== 1) return record
  const positions = presentation?.nodes ?? {}
  const projected = flow.nodes.map((node) => ({
    ...node,
    position: positions[node.id]?.position,
  }))
  const result = ensureLayout({ ...flow, nodes: projected })
  if (!result.changed) return record
  const patched = Object.fromEntries(result.doc.nodes.map(({ id, position }) =>
    [id, { ...positions[id], position }],
  ))
  return {
    ...record,
    presentation: { ...presentation, format: 1, nodes: { ...positions, ...patched } },
  }
}
