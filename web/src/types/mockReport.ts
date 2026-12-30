import type { ExamRules } from './simulation'
import type { Solved, Writing } from './study'

export interface MockRating {
  point: string
  score: number
  note?: string
}
export interface MockLoss {
  kind: 'learn' | 'review' | 'case' | 'essay'
  target: string
  number: number
  name: string
  reason: string
  lost: number
  point?: string
  parent?: string
  day?: string
}
export interface MockScore {
  kind: 'knowledge' | 'case' | 'essay'
  status: 'auto' | 'self' | 'pending' | 'blank' | 'absent'
  score: number
  seconds: number
  timeout: boolean
  missing: number
  vacant: number
  pending: number
}
export interface MockSummary {
  id: string
  name: string
  code: string
  date: string
  mode: 'strict' | 'practice'
  seen: boolean
  edition: string
  applied: boolean
  line: number
  scores: MockScore[]
  weak?: string[]
  outcome: 'absent' | 'pending' | 'below' | 'met'
}
export interface GradedChoice {
  number: number
  name: string
  target: string
  flag: boolean
  choice: number
  question: Solved
}
export interface MockReport extends MockSummary {
  rules: ExamRules
  previous?: MockSummary
  choices: GradedChoice[]
  unselected?: number[]
  works?: { number: number; flag: boolean; work: Writing; example?: string }[]
  ratings?: Record<string, MockRating>
  losses?: MockLoss[]
}
