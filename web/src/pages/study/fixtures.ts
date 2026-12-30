import type { Study, Lesson, Solved, Answer } from '../../api/study'

export const sampleQuestion: Solved = {
  id: 'q',
  options: ['甲', '乙'],
  prompt: '哪个正确？',
  answer: 0,
  feedback: ['对', '错'],
  explanation: '比较',
  hint: '想一想',
  focus: ['body', 'body'],
}
export const sampleLesson: Lesson = {
  id: 'flow',
  title: '起步',
  body: '内容',
  chapter: '原创',
  source: '示例',
  version: 1,
  goal: '知道',
  kind: 'text',
  warmup: sampleQuestion,
}
export const sampleAnswer: Answer = {
  id: 'a',
  question: sampleQuestion,
  hinted: false,
  choice: 0,
  correct: true,
  date: '2026-12-30',
  mode: 'first',
  kind: 'text',
  version: 1,
  lesson: 'flow',
}
export function sampleStudy(patch: Partial<Study> = {}): Study {
  return {
    taskId: 't',
    revision: 1,
    title: '试学',
    course: 'analyst',
    current: '',
    today: '2026-12-30',
    progress: {},
    lessons: [sampleLesson],
    history: [],
    ...patch,
  }
}
