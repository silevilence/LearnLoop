import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { App } from './App'

const task = {
  id: 'task-1',
  title: '前端可见的任务',
  description: '应该显示在主体区域',
  status: 'in_progress' as const,
  checkedInToday: false,
}

const material = {
  id: 'material-1',
  taskId: task.id,
  title: '学习资料',
  type: 'article' as const,
  links: [
    {
      id: 'link-1',
      materialId: 'material-1',
      name: '课程主页',
      url: 'https://example.com',
    },
  ],
}

const note = {
  id: 'note-1',
  materialId: 'material-1',
  title: '学习笔记',
  content: '# 笔记',
}

function mockApi() {
  return vi.fn().mockImplementation(async (input: string) => {
    const data = input.endsWith('/tasks')
      ? [task]
      : input.endsWith('/practices/todos')
        ? []
        : input.includes('/materials')
          ? []
          : input.includes('/notes')
            ? []
            : { id: 'task-1' }
    return { ok: true, json: async () => ({ code: 0, message: 'ok', data }) }
  })
}

function mockWorkspaceApi(overrides: Partial<Record<string, unknown>> = {}) {
  return vi
    .fn()
    .mockImplementation(async (input: string, init?: RequestInit) => {
      const method = init?.method ?? 'GET'
      const data =
        input.endsWith('/practices') || input.endsWith('/practices/todos')
          ? []
          : input.endsWith('/tasks')
            ? method === 'GET'
              ? [task]
              : { ...task, id: 'task-2' }
            : input.endsWith('/tasks/task-1/materials')
              ? method === 'GET'
                ? [material]
                : material
              : input.endsWith('/materials/material-1/notes')
                ? method === 'GET'
                  ? [note]
                  : note
                : input.includes('/check-ins')
                  ? { checkedIn: true }
                  : input.includes('/materials/material-1')
                    ? material
                    : input.includes('/notes/note-1')
                      ? note
                      : { deleted: true }
      const result = overrides[`${method} ${input}`]
      if (result instanceof Error) throw result
      return {
        ok: true,
        json: async () => ({ code: 0, message: 'ok', data: result ?? data }),
      }
    })
}

async function openWorkspace() {
  fireEvent.click(screen.getByRole('link', { name: '任务' }))
  await screen.findByRole('heading', { name: task.title })
}

describe('App', () => {
  beforeEach(() => {
    window.location.hash = '#/'
  })
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('renders the dashboard and loaded task overview', async () => {
    vi.stubGlobal('fetch', mockApi())
    render(<App />)
    expect(
      await screen.findByRole('heading', { name: '今日学习' }),
    ).toBeInTheDocument()
    expect(await screen.findByText('前端可见的任务')).toBeInTheDocument()
  })

  it('navigates to the task workspace and shows its selected task', async () => {
    vi.stubGlobal('fetch', mockApi())
    render(<App />)
    fireEvent.click(screen.getByRole('link', { name: '任务' }))
    expect(
      await screen.findByRole('heading', { name: '前端可见的任务' }),
    ).toBeInTheDocument()
  })

  it('选择系统分析师时连同任务一起创建三科路线', async () => {
    const fetchMock = mockWorkspaceApi({
      'GET /api/v1/task-templates': ['analyst'],
    })
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    fireEvent.click(screen.getByRole('link', { name: '任务' }))
    fireEvent.click(
      await screen.findByRole('button', { name: '+ 新建学习任务' }),
    )
    fireEvent.change(await screen.findByLabelText('备考模板'), {
      target: { value: 'analyst' },
    })
    expect(screen.getByLabelText('任务名称')).toHaveValue(
      '软考 · 系统分析师备考',
    )
    fireEvent.click(screen.getByRole('button', { name: '创建任务' }))
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/tasks',
        expect.objectContaining({
          method: 'POST',
          body: expect.stringContaining('"template":"analyst"'),
        }),
      ),
    )
  })

  it('creates a task from the workspace dialog', async () => {
    const fetchMock = mockApi()
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    fireEvent.click(screen.getByRole('link', { name: '任务' }))
    fireEvent.click(
      await screen.findByRole('button', { name: '+ 新建学习任务' }),
    )
    fireEvent.change(screen.getByLabelText('任务名称'), {
      target: { value: '新的学习目标' },
    })
    fireEvent.click(screen.getByRole('button', { name: '创建任务' }))
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/tasks',
        expect.objectContaining({ method: 'POST' }),
      ),
    )
  })

  it('confirms a destructive task deletion in the application dialog', async () => {
    const fetchMock = mockApi()
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    fireEvent.click(screen.getByRole('link', { name: '任务' }))
    fireEvent.click(await screen.findByRole('button', { name: '删除任务' }))
    expect(
      screen.getByRole('dialog', { name: '确认删除？' }),
    ).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '删除' }))
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/tasks/task-1',
        expect.objectContaining({ method: 'DELETE' }),
      ),
    )
  })

  it('shows empty dashboard state and can dismiss a loading error', async () => {
    const fetchMock = vi.fn(async (url: string) => {
      const failed = url.endsWith('/tasks')
      return {
        ok: !failed,
        json: async () => ({
          code: failed ? 1 : 0,
          message: failed ? '看板加载失败' : 'ok',
          data: [],
        }),
      }
    })
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    expect(await screen.findByRole('alert')).toHaveTextContent('看板加载失败')
    fireEvent.click(screen.getByRole('button', { name: '关闭错误提示' }))
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(
      screen.getByRole('heading', { name: '今天还没有进行中的任务' }),
    ).toBeInTheDocument()
  })

  it('saves the settings preference and displays a toast', async () => {
    vi.stubGlobal('fetch', mockApi())
    render(<App />)
    fireEvent.click(screen.getByRole('link', { name: '设置' }))
    fireEvent.change(screen.getByLabelText('间隔（天）'), {
      target: { value: '1, 3, 7' },
    })
    fireEvent.click(screen.getByRole('button', { name: '保存设置' }))
    expect(localStorage.getItem('learnloop.review-intervals')).toBe('1, 3, 7')
    expect(await screen.findByText('已保存默认复习间隔')).toBeInTheDocument()
  })

  it('checks in a task from the workspace', async () => {
    const fetchMock = mockWorkspaceApi()
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    await openWorkspace()
    fireEvent.click(screen.getByRole('button', { name: '为当前任务打卡' }))
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/tasks/check-ins',
        expect.objectContaining({ method: 'POST' }),
      ),
    )
    expect(screen.getByText('已完成今日打卡')).toBeInTheDocument()
  })

  it('edits a material and saves the PATCH request', async () => {
    const fetchMock = mockWorkspaceApi()
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    await openWorkspace()
    expect(await screen.findByText('学习资料')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '编辑教材' }))
    fireEvent.change(screen.getByLabelText('教材名称'), {
      target: { value: '更新后的教材' },
    })
    fireEvent.click(screen.getByRole('button', { name: '保存教材' }))
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/materials/material-1',
        expect.objectContaining({ method: 'PATCH' }),
      ),
    )
  })

  it('confirms deletion of a material and a note', async () => {
    const fetchMock = mockWorkspaceApi()
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    await openWorkspace()
    await screen.findByText('学习资料')
    fireEvent.click(screen.getByRole('button', { name: '删除 学习资料' }))
    fireEvent.click(screen.getByRole('button', { name: '删除' }))
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/materials/material-1',
        expect.objectContaining({ method: 'DELETE' }),
      ),
    )
    fireEvent.click(screen.getByRole('button', { name: /学习笔记/ }))
    fireEvent.click(screen.getByRole('button', { name: '删除笔记' }))
    fireEvent.click(screen.getByRole('button', { name: '删除' }))
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/notes/note-1',
        expect.objectContaining({ method: 'DELETE' }),
      ),
    )
  })

  it('shows a toast when saving a task fails', async () => {
    const fetchMock = mockWorkspaceApi({
      'POST /api/v1/tasks': new Error('无法保存任务'),
    })
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    await openWorkspace()
    fireEvent.click(screen.getByRole('button', { name: '+ 新建学习任务' }))
    fireEvent.change(screen.getByLabelText('任务名称'), {
      target: { value: '失败任务' },
    })
    fireEvent.click(screen.getByRole('button', { name: '创建任务' }))
    expect(await screen.findByText('无法保存任务')).toBeInTheDocument()
  })
})
