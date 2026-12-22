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

  if (nodes.length === 0) {
    return { ...doc, nodes: [], edges: edges.map((e) => ({ ...e })) }
  }

  const indegree = new Map<string, number>()
  const successors = new Map<string, string[]>()
  for (const node of nodes) {
    indegree.set(node.id, 0)
    successors.set(node.id, [])
  }
  for (const edge of edges) {
    if (!successors.has(edge.from) || !indegree.has(edge.to)) continue
    successors.get(edge.from)!.push(edge.to)
    indegree.set(edge.to, indegree.get(edge.to)! + 1)
  }

  const depth = new Map<string, number>()
  const queue: string[] = []
  for (const node of nodes) {
    if (indegree.get(node.id) !== 0) continue
    // 没有任何连线的孤立节点不占首列，统一挪到最后一列
    if ((successors.get(node.id) ?? []).length === 0) continue
    depth.set(node.id, 0)
    queue.push(node.id)
  }

  for (let head = 0; head < queue.length; head += 1) {
    const id = queue[head]
    const current = depth.get(id) ?? 0
    for (const next of successors.get(id) ?? []) {
      depth.set(next, Math.max(depth.get(next) ?? 0, current + 1))
      const remaining = (indegree.get(next) ?? 1) - 1
      indegree.set(next, remaining)
      if (remaining === 0) queue.push(next)
    }
  }

  const columns = new Map<number, DocNode[]>()
  const pending: DocNode[] = []
  for (const node of nodes) {
    const level = depth.get(node.id)
    if (level === undefined) {
      pending.push(node)
      continue
    }
    const column = columns.get(level) ?? []
    column.push(node)
    columns.set(level, column)
  }

  let lastLevel = -1
  for (const level of columns.keys()) lastLevel = Math.max(lastLevel, level)
  if (pending.length > 0) {
    const column = columns.get(lastLevel + 1) ?? []
    column.push(...pending)
    columns.set(lastLevel + 1, column)
  }

  const position = new Map<string, { x: number; y: number }>()
  for (const [level, column] of columns) {
    column.forEach((node, row) => {
      position.set(node.id, { x: level * COL_GAP, y: row * ROW_GAP })
    })
  }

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
