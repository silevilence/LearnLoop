export type PracticeType = 'table' | 'offline'
export type FrequencyKind = 'daily' | 'weekly' | 'monthly' | 'cron' | 'ebbinghaus'
export type CellState = 'practice' | 'fixed' | 'empty'

export interface PracticeFrequency {
  kind: FrequencyKind
  weekdays?: number[]
  monthDays?: number[]
  cron?: string
  ebbinghausIntervals?: number[]
}
export interface TableCell { value: string; state: CellState }
export interface PracticeTable { cells: TableCell[][]; mode: 'all' | 'random'; randomCount?: number }
export interface PracticeAssociation { id: string; practiceId: string; resourceType: 'material' | 'note'; resourceId: string }
export interface Practice {
  id: string; taskId: string; title: string; type: PracticeType; frequency: PracticeFrequency; pendingFrequency?: PracticeFrequency
  pendingFrequencyDate?: string; pendingFrequencyNote?: string; table: PracticeTable; passingMode: 'accuracy' | 'correct_count' | 'error_count'; passingValue: number
  nextDueDate: string; associations: PracticeAssociation[]; createdAt: string; updatedAt: string
}
export interface PracticeInstance { id: string; practiceId: string; scheduledDate: string; status: 'pending' | 'completed' | 'ignored'; startedAt?: string; endedAt?: string; timerStatus?: 'running' | 'paused' | 'ended'; activeSeconds: number; correctCount: number; totalCount: number; passed?: boolean; completionNote: string; resultJson?: string; questionJson?: string }
export interface PracticeFrequencyChange { id: string; practiceId: string; frequencyJson: string; note: string; effectiveDate: string; createdAt: string }
export interface TableQuestionCell { id: string; state: CellState; value: string; required: boolean }
export interface TableQuestion { cells: TableQuestionCell[][] }
export interface StartedPractice { practice: Practice; instance: PracticeInstance; question?: TableQuestion }
export interface PracticeTodo { practice: Practice; instance: PracticeInstance; overdue: boolean }
export interface PracticeFile { id: string; practiceId: string; instanceId?: string; kind: 'document' | 'result_image'; role?: 'question' | 'answer'; name: string; contentType: string; url: string }
export interface PracticeInput { title: string; type: PracticeType; frequency: PracticeFrequency; table: PracticeTable; passingMode: 'accuracy' | 'correct_count' | 'error_count'; passingValue: number; associations: Array<{resourceType: 'material' | 'note'; resourceId: string}> }

interface ApiEnvelope<T> { code: number; message: string; data: T }
async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`/api/v1${path}`, { ...options, headers: { 'Content-Type': 'application/json', ...options?.headers } })
  const body = await response.json() as ApiEnvelope<T>
  if (!response.ok || body.code !== 0) throw new Error(body.message || '请求失败，请稍后重试')
  return body.data
}
export const practiceApi = {
  listTodos: () => request<PracticeTodo[]>('/practices/todos'),
  listForTask: (taskId: string) => request<Practice[]>(`/tasks/${taskId}/practices`),
  create: (taskId: string, input: PracticeInput) => request<Practice>(`/tasks/${taskId}/practices`, { method: 'POST', body: JSON.stringify(input) }),
  get: (id: string) => request<Practice>(`/practices/${id}`),
  update: (id: string, input: PracticeInput) => request<Practice>(`/practices/${id}`, { method: 'PATCH', body: JSON.stringify(input) }),
  remove: (id: string) => request<{ deleted: boolean }>(`/practices/${id}`, { method: 'DELETE' }),
  changeFrequency: (id: string, frequency: PracticeFrequency, note: string) => request<Practice>(`/practices/${id}/frequency`, { method: 'POST', body: JSON.stringify({ frequency, note }) }),
  history: (id: string) => request<{ instances: PracticeInstance[]; frequencyChanges: PracticeFrequencyChange[] }>(`/practices/${id}/history`),
  start: (id: string, instanceId?: string) => request<StartedPractice>(`/practices/${id}/start`, { method: 'POST', body: JSON.stringify({ instanceId }) }),
  pause: (id: string) => request<PracticeInstance>(`/practice-instances/${id}/pause`, { method: 'POST' }),
  resume: (id: string) => request<PracticeInstance>(`/practice-instances/${id}/resume`, { method: 'POST' }),
  end: (id: string) => request<PracticeInstance>(`/practice-instances/${id}/end`, { method: 'POST' }),
  ignore: (id: string) => request<PracticeInstance>(`/practice-instances/${id}/ignore`, { method: 'POST' }),
  submitTable: (practiceId: string, instanceId: string, answers: Array<{cellId: string; value: string}>) => request<{ instance: PracticeInstance }>(`/practices/${practiceId}/instances/${instanceId}/table-submissions`, { method: 'POST', body: JSON.stringify({ answers }) }),
  submitOffline: (practiceId: string, instanceId: string, note: string, passed: boolean) => request<PracticeInstance>(`/practices/${practiceId}/instances/${instanceId}/offline-submissions`, { method: 'POST', body: JSON.stringify({ note, passed }) }),
  rescheduleTomorrow: (practiceId: string, instanceId: string) => request<PracticeInstance>(`/practices/${practiceId}/instances/${instanceId}/reschedule-tomorrow`, { method: 'POST' }),
  listFiles: (practiceId: string, instanceId?: string) => request<PracticeFile[]>(`/practices/${practiceId}/files${instanceId ? `?instanceId=${instanceId}` : ''}`),
  uploadFile: async (practiceId: string, data: FormData) => {
    const response = await fetch(`/api/v1/practices/${practiceId}/files`, { method: 'POST', body: data })
    const body = await response.json() as ApiEnvelope<PracticeFile>
    if (!response.ok || body.code !== 0) throw new Error(body.message || '上传失败')
    return body.data
  },
  deleteFile: (fileId: string) => request<{ deleted: boolean }>(`/practice-files/${fileId}`, { method: 'DELETE' }),
  updateFileRole: (fileId: string, role: 'question' | 'answer') => request<PracticeFile>(`/practice-files/${fileId}`, { method: 'PATCH', body: JSON.stringify({ role }) }),
}
