import type { MockReport, MockSummary, MockRating } from './mockReport'
export interface ExamRules {
  version: string
  batch: string
  joint: number
  earliest: number
  lock: number
  caseSubmit: number
  essay: number
  max: number
  line: number
  timingSource: string
  policySource: string
  scoreSource: string
  format: {
    status: string
    source: string
    order: string
    questions: number
    perChoice: number
    cases: number
    requiredCase: number
    choose: number
    perCase: number
    essays: number
    wordsMin: number
    wordsMax: number
  }
}
export type MockMode = 'strict' | 'practice' | 'short'
export interface PaperOption {
  code: string
  name: string
  seen: boolean
  ready: boolean
  reason?: string
  version: string
}
export interface Simulation {
  runs?: MockSummary[]
  report?: MockReport
  active?: Sitting
  papers?: PaperOption[]
  mode: MockMode
  rules: ExamRules
  batches: ExamRules[]
  shortSeen: boolean
}

export type MockPhase = 'knowledge' | 'case' | 'break' | 'essay'
export interface MockDraft {
  phase: MockPhase
  cursor: number
  flags: boolean[]
  choices?: number[]
  texts?: string[][]
  picks?: number[]
}
export interface MockPrompt {
  title?: string
  material?: string
  prompt?: string
  options?: string[]
  trace?: { label: string; actor: string; fact: string }[]
  parts?: string[]
}
export interface Sitting {
  id: string
  phase: MockPhase
  name: string
  edition: string
  seen: boolean
  started: number
  deadline: number
  earliest: number
  knowledgeTimeout: boolean
  caseEntered: boolean
  caseTimeout: boolean
  caseAbsent: boolean
  savedAt?: number
  draft?: MockDraft
  items?: MockPrompt[]
  missing?: string[]
  unselected?: number[]
  vacant?: number
}
export type MockCommand =
  | { action: 'mockReport'; attempt: string }
  | { action: 'gradeMock'; attempt: string; ratings: MockRating[] }
  | { action: 'planMock'; attempt: string; confirmed: true }
  | {
      action: 'beginMock'
      kind: MockMode
      item: string
      version: string
      confirmed: true
    }
  | { action: 'saveMock'; attempt: string; card: MockDraft }
  | {
      action: 'handKnowledge' | 'handCases' | 'handEssay'
      attempt: string
      confirmed: true
      card: MockDraft
    }
  | {
      action: 'enterCases' | 'skipCases' | 'openEssay'
      attempt: string
      confirmed: true
    }
