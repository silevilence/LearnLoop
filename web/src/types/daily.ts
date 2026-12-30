import type { WritingKind } from './study'
export interface SubjectOption {
  kind: WritingKind
  topic: string
  name: string
  part?: number
  attempt?: string
}
export interface DailyView {
  day: string
  eligible: string[]
  subjects: SubjectOption[]
}
