export type TaskStatus = 'in_progress' | 'completed'
export type MaterialType = 'book' | 'video' | 'article'

export interface StudyTask {
  id: string
  title: string
  description: string
  status: TaskStatus
  createdAt: string
  updatedAt: string
  checkedInToday: boolean
}

export interface MaterialLink {
  id: string
  materialId: string
  name: string
  url: string
}

export interface Material {
  id: string
  taskId: string
  title: string
  type: MaterialType
  links: MaterialLink[]
}

export interface StudyNote {
  id: string
  materialId: string
  title: string
  content: string
  createdAt: string
  updatedAt: string
}

interface ApiEnvelope<T> {
  code: number
  message: string
  data: T
}

export interface TaskInput {
  title: string
  description: string
  status: TaskStatus
}

export interface MaterialInput {
  title: string
  type: MaterialType
  links: Array<{ name: string; url: string }>
}

export interface NoteInput {
  title: string
  content: string
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`/api/v1${path}`, {
    ...options,
    headers: { 'Content-Type': 'application/json', ...options?.headers },
  })
  const body = (await response.json()) as ApiEnvelope<T>
  if (!response.ok || body.code !== 0) {
    throw new Error(body.message || '请求失败，请稍后重试')
  }
  return body.data
}

export const learningApi = {
  listTasks: () => request<StudyTask[]>('/tasks'),
  createTask: (input: TaskInput) =>
    request<StudyTask>('/tasks', {
      method: 'POST',
      body: JSON.stringify(input),
    }),
  updateTask: (id: string, input: TaskInput) =>
    request<StudyTask>(`/tasks/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(input),
    }),
  deleteTask: (id: string) =>
    request<{ deleted: boolean }>(`/tasks/${id}`, { method: 'DELETE' }),
  checkIn: (taskIds: string[]) =>
    request<{ checkedIn: boolean }>('/tasks/check-ins', {
      method: 'POST',
      body: JSON.stringify({ taskIds }),
    }),
  listMaterials: (taskId: string) =>
    request<Material[]>(`/tasks/${taskId}/materials`),
  createMaterial: (taskId: string, input: MaterialInput) =>
    request<Material>(`/tasks/${taskId}/materials`, {
      method: 'POST',
      body: JSON.stringify(input),
    }),
  updateMaterial: (id: string, input: MaterialInput) =>
    request<Material>(`/materials/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(input),
    }),
  deleteMaterial: (id: string) =>
    request<{ deleted: boolean }>(`/materials/${id}`, { method: 'DELETE' }),
  listNotes: (materialId: string) =>
    request<StudyNote[]>(`/materials/${materialId}/notes`),
  createNote: (materialId: string, input: NoteInput) =>
    request<StudyNote>(`/materials/${materialId}/notes`, {
      method: 'POST',
      body: JSON.stringify(input),
    }),
  updateNote: (id: string, input: NoteInput) =>
    request<StudyNote>(`/notes/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(input),
    }),
  deleteNote: (id: string) =>
    request<{ deleted: boolean }>(`/notes/${id}`, { method: 'DELETE' }),
}
