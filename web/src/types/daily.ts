import type { WritingKind } from './study'
export interface SubjectOption {
  kind: WritingKind
  topic: string
  name: string
  part?: number
  attempt?: string
}
export interface DailyView {
  gaps?: {
    target: string
    title: string
    reserved: number
    canRepeat: boolean
    oldPrompt?: string
  }[]
  session?: DailySession
  limit?: number
  minutes?: number
  proposed?: DailyItem[]
  day: string
  eligible: string[]
  subjects: SubjectOption[]
}

export interface DailyItem {
  key: string
  kind: WritingKind | 'resume' | 'first' | 'extra' | 'review' | 'rewrite'
  target: string
  part?: number
  title: string
  minutes: number
  reason: string
  attempt?: string
  version?: number
  repeat?: boolean
  done?: boolean
}

export interface DailySession {
  id: string
  day: string
  items: DailyItem[]
  position: number
}
