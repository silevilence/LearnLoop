import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { App } from './App'
import { MarkdownEditor } from './components/MarkdownEditor'

const taskFixture = {
  id: 'task-1',
  title: '学习任务',
  description: '',
  status: 'in_progress' as const,
  checkedInToday: false,
}

const materialFixture = {
  id: 'material-1',
  taskId: 'task-1',
  title: '学习资料',
  type: 'article' as const,
  links: [],
}

describe('App', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('renders the learning workspace heading', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ code: 0, message: 'ok', data: [] }),
      }),
    )
    render(<App />)
    expect(
      await screen.findByRole('heading', { name: '学习，不该淹没在管理里。' }),
    ).toBeInTheDocument()
  })

  it('shows a newly loaded task as the selected learning subject', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation(async (input: string) => ({
        ok: true,
        json: async () => ({
          code: 0,
          message: 'ok',
          data: input.endsWith('/tasks')
            ? [
                {
                  id: 'task-1',
                  title: '前端可见的任务',
                  description: '应该显示在主体区域',
                  status: 'in_progress',
                  checkedInToday: false,
                },
              ]
            : [],
        }),
      })),
    )
    render(<App />)
    expect(await screen.findByRole('heading', { name: '前端可见的任务' })).toBeInTheDocument()
  })

  it('edits a material and submits a PATCH request', async () => {
    const fetchMock = vi.fn().mockImplementation(async (input: string) => {
      const data = input.endsWith('/tasks')
        ? [
            {
              id: 'task-1',
              title: '学习任务',
              description: '',
              status: 'in_progress',
              checkedInToday: false,
            },
          ]
        : input.endsWith('/materials')
          ? [
              {
                id: 'material-1',
                taskId: 'task-1',
                title: '旧教材名',
                type: 'book',
                links: [],
              },
            ]
          : input.includes('/notes')
            ? []
            : { id: 'material-1', title: '新教材名', type: 'book', links: [] }
      return { ok: true, json: async () => ({ code: 0, message: 'ok', data }) }
    })
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)

    fireEvent.click(await screen.findByRole('button', { name: '编辑教材' }))
    fireEvent.change(screen.getByLabelText('教材名称'), { target: { value: '新教材名' } })
    fireEvent.click(screen.getByRole('button', { name: '保存教材' }))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/materials/material-1',
        expect.objectContaining({ method: 'PATCH' }),
      )
    })
  })

  it('checks in the selected task', async () => {
    const fetchMock = vi.fn().mockImplementation(async (input: string) => {
      const data = input.endsWith('/tasks')
        ? [{ id: 'task-1', title: '打卡任务', description: '', status: 'in_progress', checkedInToday: false }]
        : input.includes('/materials')
          ? []
          : { checkedIn: true }
      return { ok: true, json: async () => ({ code: 0, message: 'ok', data }) }
    })
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)

    fireEvent.click(await screen.findByRole('button', { name: /为 1 个任务打卡/ }))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/tasks/check-ins',
        expect.objectContaining({ method: 'POST' }),
      )
    })
  })

  it('creates a task from the management dialog', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ code: 0, message: 'ok', data: [] }),
    })
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)

    fireEvent.click(await screen.findByRole('button', { name: '+ 新建学习任务' }))
    fireEvent.change(screen.getByLabelText('任务名称'), { target: { value: '新的学习目标' } })
    fireEvent.click(screen.getByRole('button', { name: '创建任务' }))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/tasks',
        expect.objectContaining({ method: 'POST' }),
      )
    })
  })

  it('creates a material with a named link', async () => {
    const fetchMock = vi.fn().mockImplementation(async (input: string) => {
      const data = input.endsWith('/tasks')
        ? [taskFixture]
        : input.endsWith('/materials')
          ? []
          : input.includes('/notes')
            ? []
            : { id: 'material-1', title: '学习资料', type: 'article', links: [] }
      return { ok: true, json: async () => ({ code: 0, message: 'ok', data }) }
    })
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)

    fireEvent.click(await screen.findByRole('button', { name: '+ 添加教材' }))
    fireEvent.change(screen.getByLabelText('教材名称'), { target: { value: '学习资料' } })
    fireEvent.change(screen.getByPlaceholderText('链接名称（例如：课程主页）'), { target: { value: '课程主页' } })
    fireEvent.change(screen.getByPlaceholderText('https://...'), { target: { value: 'https://example.com' } })
    fireEvent.click(screen.getByRole('button', { name: '添加链接' }))
    fireEvent.click(screen.getByRole('button', { name: '保存教材' }))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/tasks/task-1/materials',
        expect.objectContaining({ method: 'POST' }),
      )
    })
  })

  it('deletes a selected task after confirmation', async () => {
    const fetchMock = vi.fn().mockImplementation(async (input: string) => {
      const data = input.endsWith('/tasks') ? [taskFixture] : []
      return { ok: true, json: async () => ({ code: 0, message: 'ok', data }) }
    })
    vi.stubGlobal('fetch', fetchMock)
    vi.stubGlobal('confirm', vi.fn().mockReturnValue(true))
    render(<App />)

    fireEvent.click(await screen.findByRole('button', { name: '删除任务' }))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith('/api/v1/tasks/task-1', expect.objectContaining({ method: 'DELETE' }))
    })
  })

  it('renders the reusable Markdown editor wrapper', () => {
    const { container } = render(<MarkdownEditor value="# 笔记" onChange={() => undefined} />)
    expect(container.querySelector('.w-md-editor')).not.toBeNull()
  })

  it('creates a note for a material and refreshes the task', async () => {
    const fetchMock = vi.fn().mockImplementation(async (input: string) => {
      const data = input.endsWith('/tasks')
        ? [taskFixture]
        : input.endsWith('/materials')
          ? [materialFixture]
          : input.includes('/notes')
            ? []
            : { id: 'note-1', materialId: 'material-1', title: '新笔记', content: '' }
      return { ok: true, json: async () => ({ code: 0, message: 'ok', data }) }
    })
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)

    fireEvent.click(await screen.findByRole('button', { name: '写笔记' }))
    fireEvent.change(await screen.findByPlaceholderText('给这页笔记一个标题'), { target: { value: '新笔记' } })
    fireEvent.click(screen.getByRole('button', { name: '保存笔记并打卡' }))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/v1/materials/material-1/notes',
        expect.objectContaining({ method: 'POST' }),
      )
    })
  })

  it('deletes a material after confirmation', async () => {
    const fetchMock = vi.fn().mockImplementation(async (input: string) => {
      const data = input.endsWith('/tasks') ? [taskFixture] : input.endsWith('/materials') ? [materialFixture] : []
      return { ok: true, json: async () => ({ code: 0, message: 'ok', data }) }
    })
    vi.stubGlobal('fetch', fetchMock)
    vi.stubGlobal('confirm', vi.fn().mockReturnValue(true))
    render(<App />)

    fireEvent.click(await screen.findByRole('button', { name: '删除 学习资料' }))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith('/api/v1/materials/material-1', expect.objectContaining({ method: 'DELETE' }))
    })
  })
})
