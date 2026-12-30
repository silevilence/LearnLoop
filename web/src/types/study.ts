import type { ExamRules, Simulation, MockMode, MockCommand } from './simulation'
import type { DailyView } from './daily'
import type { Lab, Scope, Topic, StudyPath, ProgressRow } from './analyst'

export interface FlowContext {
  from: string
  process: string
  to: string
  input: string
  output: string
  blank: 'in' | 'out'
}
export interface Question {
  material?: string
  dfd?: FlowContext
  repeat?: boolean
  id: string
  params?: number[]
  prompt: string
  options: string[]
}
export interface Solved extends Question {
  nextBlank?: string
  source?: string
  location?: string
  answer: number
  feedback: string[]
  focus: string[]
  explanation: string
  hint: string
}
export interface Lesson {
  lab?: Lab
  image?: string
  alt?: string
  link?: string
  id: string
  title: string
  chapter: string
  body: string
  goal: string
  version: number
  source: string
  kind: string
  warmup: Solved
}
export interface Progress {
  readOn?: string
  skipped?: boolean
  practiced?: boolean
  read: boolean
  step: string
  params?: number[]
}
export type WritingKind = 'case' | 'outline' | 'paragraph' | 'essay'
export type Mark = 'met' | 'missed' | ''
export interface RubricPoint {
  score?: number
  target?: string
  id: string
  name: string
  reference: string
  mark?: Mark
}
export interface Writing {
  part?: number
  trace?: { label: string; actor: string; fact: string }[]
  guided?: boolean
  source?: string
  materialId?: string
  target?: string
  deadline?: number
  id: string
  kind: WritingKind
  title: string
  version: number
  brief: string
  submitted?: string
  parent?: string
  focus?: string
  items: { prompt: string; text: string; points?: RubricPoint[] }[]
}
export interface Allocation {
  name: string
  target?: string
  day?: string
  minutes: number
}
export interface Forecast {
  dated: boolean
  days: number
  required: number
  available: number
  gap: number
  reason: string
  mockMinutes: number
  blocked: number
  placed?: Allocation[]
  unplaced?: Allocation[]
}
export interface Goal {
  paused?: boolean
  leave?: string[]
  longDay?: number
  longMinutes?: number
  examDate: string
  weekdays: number[]
  minutes: number
  priority: string
}
export interface Step {
  parent?: string
  point?: string
  item?: string
  day?: string
  kind: 'learn' | 'practice' | 'review' | 'case' | 'rewrite' | 'topic'
  lesson?: string
  name: string
  minutes: number
  attempt?: string
}
export interface Exam {
  rules?: ExamRules
  id: string
  deadline: number
  items: (Question & { lesson: string; kind: string })[]
  choices: number[]
  case: Writing
  essay: Writing
}
export interface PaperInput {
  choices: number[]
  caseTexts: string[]
  essay: string
}
export interface ExamResult {
  rules?: ExamRules
  id: string
  date: string
  timeout: boolean
  objectives: string[]
  correct: number
  unanswered: number
  caseId: string
  essayId: string
}
export interface PointReview {
  origin: string
  attempt: string
  point: string
  part: number
  draft?: string
  name: string
  due?: string
  title: string
  status: 'passed' | 'missed' | 'pending'
  transfer?: boolean
}
export interface RecallItem {
  target: string
  name: string
  due: string
  strengthen: boolean
  blocked?: boolean
  parent?: string
  point?: string
  attempt?: string
}
export interface Study {
  simulation?: Simulation
  recall?: {
    ready: RecallItem[]
    week: RecallItem[]
    next?: string
    due: number
    overdue: number
    deferred: number
    missing: number
  }
  points?: {
    items: PointReview[]
    scheduled: number
    due: number
    pending: number
    pendingRetries: number
    checked: number
    passed: number
  }
  daily?: DailyView
  path?: StudyPath
  coverage?: ProgressRow[]
  scope?: Scope
  topics?: Topic[]
  unmapped?: string[]
  library?: LibraryEntry[]
  nextLesson?: string
  ai?: { host: string; model: string }
  exam?: Exam
  exams?: ExamResult[]
  preview?: BankRow[]
  goal?: Goal
  forecast?: Forecast
  agenda?: {
    limit?: number
    long?: Step[]
    week?: Step[]
    rest: boolean
    steps: Step[]
    spent: number
    planned: number
    deferred: number
    extraMinutes: number
  }
  serverNow?: number
  writings?: Writing[]
  available?: string[]
  reviews?: Record<
    string,
    { due: string; last: string; streak: number; needsVariant: boolean }
  > | null
  notes?: Record<string, string>
  open?: Question & {
    diagnostic?: boolean
    lesson: string
    mode: string
    kind: string
    hint?: string
  }
  history: Answer[]
  taskId: string
  title: string
  revision: number
  course: string
  lessons: Lesson[]
  progress: Record<string, Progress>
  current: string
  today: string
}
export interface DraftQuestion {
  prompt: string
  options: string[]
  answer: number | null
  hint: string
  explanation: string
  location: string
  source: string
}
export interface Draft {
  title: string
  goal: string
  body: string
  template: string
  source: string
  image: string
  alt: string
  link: string
  questions: DraftQuestion[]
}
export interface BankRow extends DraftQuestion {
  kind?: 'choice' | 'case' | 'essay'
  material?: string
  figure?: string
  max?: number
  items?: Writing['items']
  family?: string
  replaces?: string
  change?: string
  lesson: string
  title: string
  problem?: string
}
export interface LibraryEntry {
  id: string
  kind: 'choice' | 'case' | 'essay'
  lesson: string
  title: string
  source: string
  family?: string
  retired?: string
  replaces?: string
}
export type Command =
  | MockCommand
  | { action: 'mockRules'; kind: MockMode; version: string }
  | { action: 'openStep'; item: string }
  | { action: 'dailyStart' }
  | { action: 'dailyOpen'; attempt: string; item: string }
  | { action: 'dailyAppend' | 'dailyRefresh'; attempt: string }
  | { action: 'dailyClose'; attempt: string; confirmed: true }
  | { action: 'dailyLimit'; limit: number }
  | { action: 'prepare' | 'leaveProgram' }
  | { action: 'withdrawBank'; attempt: string; note: string }
  | { action: 'startPrivate'; attempt: string }
  | { action: 'startExam'; minutes: number }
  | { action: 'saveExam' | 'finishExam'; attempt: string; paper: PaperInput }
  | {
      action: 'previewBank' | 'importBank'
      bank: unknown[]
      confirmed?: boolean
    }
  | { action: 'publish'; draft: Draft; confirmed: true }
  | { action: 'setGoal'; goal: Goal | null }
  | { action: 'diagnose' | 'skip'; lesson: string }
  | {
      action: 'startTopic'
      lesson: string
      kind: WritingKind
      minutes?: number
    }
  | { action: 'startWriting'; kind: WritingKind; minutes?: number }
  | { action: 'newDraft'; attempt: string }
  | { action: 'collect' }
  | { action: 'saveWriting' | 'handIn'; attempt: string; texts: string[] }
  | { action: 'rate'; attempt: string; point: string; mark: Mark }
  | { action: 'rewrite' | 'transfer'; attempt: string; point: string }
  | { action: 'mixed' }
  | { action: 'upgrade' }
  | { action: 'note'; attempt: string; note: string }
  | { action: 'correct'; attempt: string }
  | { action: 'open' | 'review' | 'dailyRepeat'; lesson: string }
  | { action: 'submit'; attempt: string; choice: number }
  | { action: 'hint'; attempt: string }
  | { action: 'enroll'; course: string }
  | { action: 'position'; lesson: string; step: string; params?: number[] }
  | { action: 'read'; lesson: string }

export interface Answer {
  diagnostic?: boolean
  originalId?: string
  repeat?: boolean
  id: string
  lesson: string
  kind: string
  mode: string
  version: number
  question: Solved
  choice: number
  correct: boolean
  hinted: boolean
  date: string
}
export interface TodayStudy {
  item?: string
  parent?: string
  point?: string
  taskId: string
  title: string
  lesson: string
  name: string
  mode: 'resume' | 'exam' | Step['kind']
  attempt?: string
  count: number
  due?: string
}
export interface StudyTimer {
  taskId: string
  writing: string
  deadline: number
  serverNow: number
}

export type Point = [number, number]
