export type DiagramShape = 'card' | 'diamond' | 'circle' | 'double-circle'

export interface DiagramField {
  key: string
  label: string
  value: string
}

export interface Point { x: number; y: number }
export interface Size { width: number; height: number }
export type Bounds = Point & Size

export interface OverviewNode extends Bounds {
  id: string
  label: string
  title: string
  shape: DiagramShape
  color?: string
  faded?: boolean
  selected?: boolean
}

export interface OverviewLink {
  id: string
  path: string
  color?: string
  faded?: boolean
}
