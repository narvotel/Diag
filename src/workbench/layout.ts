import type { Point } from './types'

export interface LayoutOptions {
  columnGap: number
  rowGap: number
}

export interface LayoutEdge {
  from: string
  to: string
}

/** 只返回坐标，节点数据的合并和历史坐标的保留由宿主决定。 */
export function layeredLayout(
  ids: readonly string[],
  edges: readonly LayoutEdge[],
  { columnGap, rowGap }: LayoutOptions,
): Map<string, Point> {
  const indegree = new Map<string, number>()
  const successors = new Map<string, string[]>()
  for (const id of ids) {
    indegree.set(id, 0)
    successors.set(id, [])
  }
  for (const edge of edges) {
    if (!successors.has(edge.from) || !indegree.has(edge.to)) continue
    successors.get(edge.from)!.push(edge.to)
    indegree.set(edge.to, indegree.get(edge.to)! + 1)
  }

  const depth = new Map<string, number>()
  const queue: string[] = []
  for (const id of ids) {
    if (indegree.get(id) !== 0) continue
    // 没有任何连线的孤立节点不占首列，统一挪到最后一列
    if ((successors.get(id) ?? []).length === 0) continue
    depth.set(id, 0)
    queue.push(id)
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

  const columns = new Map<number, string[]>()
  const pending: string[] = []
  for (const id of ids) {
    const level = depth.get(id)
    if (level === undefined) {
      pending.push(id)
      continue
    }
    const column = columns.get(level) ?? []
    column.push(id)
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
    column.forEach((id, row) => {
      position.set(id, { x: level * columnGap, y: row * rowGap })
    })
  }

  return position
}
