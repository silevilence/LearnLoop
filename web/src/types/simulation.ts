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
  papers?: PaperOption[]
  mode: MockMode
  rules: ExamRules
  batches: ExamRules[]
  shortSeen: boolean
}
