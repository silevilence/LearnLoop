import { request } from './request'
export interface Question {
  id: string
  params?: number[]
  prompt: string
  options: string[]
}
export interface Solved extends Question {
  answer: number
  feedback: string[]
  focus: string[]
  explanation: string
  hint: string
}
export interface Lesson {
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
  read: boolean
  step: string
  params?: number[]
}
export interface Study {
  notes?: Record<string, string>
  open?: Question & {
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
export type Command =
  | { action: 'note'; attempt: string; note: string }
  | { action: 'correct'; attempt: string }
  | { action: 'open'; lesson: string }
  | { action: 'submit'; attempt: string; choice: number }
  | { action: 'hint'; attempt: string }
  | { action: 'enroll'; course: string }
  | { action: 'position'; lesson: string; step: string; params?: number[] }
  | { action: 'read'; lesson: string }

const path = (id: string) => `/tasks/${encodeURIComponent(id)}/study`
export interface Answer {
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
export const studyApi = {
  load: (id: string) => request<Study>(path(id)),
  save: (study: Study, command: Command) =>
    request<Study>(path(study.taskId), {
      method: 'POST',
      body: JSON.stringify({ ...command, revision: study.revision }),
    }),
}
