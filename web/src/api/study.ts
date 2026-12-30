import { request } from './request'
export interface FlowContext {
  from: string
  process: string
  to: string
  input: string
  output: string
  blank: 'in' | 'out'
}
export interface Question {
  dfd?: FlowContext
  repeat?: boolean
  id: string
  params?: number[]
  prompt: string
  options: string[]
}
export interface Solved extends Question {
  source?: string
  location?: string
  answer: number
  feedback: string[]
  focus: string[]
  explanation: string
  hint: string
}
export interface Lesson {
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
  skipped?: boolean
  practiced?: boolean
  read: boolean
  step: string
  params?: number[]
}
export type WritingKind = 'case' | 'outline' | 'paragraph' | 'essay'
export type Mark = 'met' | 'missed' | ''
export interface RubricPoint {
  id: string
  name: string
  reference: string
  mark?: Mark
}
export interface Writing {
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
export interface Goal {
  examDate: string
  weekdays: number[]
  minutes: number
  priority: string
}
export interface Step {
  kind: 'learn' | 'practice' | 'review' | 'case' | 'rewrite'
  lesson?: string
  name: string
  minutes: number
  attempt?: string
}
export interface Exam {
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
  id: string
  date: string
  timeout: boolean
  objectives: string[]
  correct: number
  unanswered: number
  caseId: string
  essayId: string
}
export interface Study {
  ai?: { host: string; model: string }
  exam?: Exam
  exams?: ExamResult[]
  preview?: BankRow[]
  goal?: Goal
  agenda?: {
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
  lesson: string
  title: string
  problem?: string
}
export type Command =
  | { action: 'startExam'; minutes: number }
  | { action: 'saveExam' | 'finishExam'; attempt: string; paper: PaperInput }
  | { action: 'previewBank' | 'importBank'; bank: unknown[] }
  | { action: 'publish'; draft: Draft; confirmed: true }
  | { action: 'setGoal'; goal: Goal | null }
  | { action: 'diagnose' | 'skip'; lesson: string }
  | { action: 'startWriting'; kind: WritingKind; minutes?: number }
  | { action: 'newDraft'; attempt: string }
  | { action: 'collect' }
  | { action: 'saveWriting' | 'handIn'; attempt: string; texts: string[] }
  | { action: 'rate'; attempt: string; point: string; mark: Mark }
  | { action: 'rewrite'; attempt: string; point: string }
  | { action: 'mixed' }
  | { action: 'upgrade' }
  | { action: 'note'; attempt: string; note: string }
  | { action: 'correct'; attempt: string }
  | { action: 'open' | 'review'; lesson: string }
  | { action: 'submit'; attempt: string; choice: number }
  | { action: 'hint'; attempt: string }
  | { action: 'enroll'; course: string }
  | { action: 'position'; lesson: string; step: string; params?: number[] }
  | { action: 'read'; lesson: string }

const path = (id: string) => `/tasks/${encodeURIComponent(id)}/study`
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
export const studyApi = {
  timers: () => request<StudyTimer[]>('/study/timers'),
  assist: (
    task: string,
    input: { source: string; text: string; target: 'lesson' | 'variants' },
  ) =>
    request<Draft>(path(task) + '/draft', {
      method: 'POST',
      body: JSON.stringify(input),
    }),
  today: () => request<TodayStudy[]>('/study/today'),
  load: (id: string) => request<Study>(path(id)),
  save: (study: Study, command: Command) =>
    request<Study>(path(study.taskId), {
      method: 'POST',
      body: JSON.stringify({ ...command, revision: study.revision }),
    }),
}
