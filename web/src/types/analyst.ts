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
