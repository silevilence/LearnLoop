import { request } from './request'
import type {
  StudyTimer,
  Draft,
  Study,
  TodayStudy,
  Command,
} from '../types/study'
const path = (id: string) => `/tasks/${encodeURIComponent(id)}/study`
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
