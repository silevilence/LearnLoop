export interface Target {
  id: string
  area: string
  ref: string
  goal: string
  textbook: string
  page?: number
  needs?: string[]
}
export interface Scope {
  version: string
  sources: Record<string, string>
  areas: { id: string; subject: 'knowledge' | 'case' | 'essay'; name: string }[]
  targets: Target[]
  pending: Record<string, string>
}

export interface Lab {
  mode: 'switch' | 'map' | 'evidence' | 'order'
  instruction: string
  columns: string[]
  frames: {
    label: string
    cells: string[]
    focus: number
    result: string
    note: string
  }[]
}

export interface Topic {
  id: string
  kind: 'case' | 'essay'
  area: string
  title: string
  needs: string[]
  guided: boolean
}

export interface PathItem {
  id: string
  area: string
  name: string
  phase: string
  kind: 'learn' | 'case' | 'paragraph'
  done: boolean
  attempt?: string
  needs?: string[]
  missing?: string[]
}

export interface StudyPath {
  items: PathItem[]
  order: string[]
  next?: string
  reason: string
}

export interface ProgressRow {
  id: string
  aligned: boolean
  verified: boolean
  learnable: boolean
  practice: boolean
  studied: boolean
  passed: boolean
  questions?: string[]
  variants?: number
  bindings?: { topic: string; part: number; point: string }[]
  scheduled?: string
  pending?: number
  written?: string[]
  gaps?: string[]
}
