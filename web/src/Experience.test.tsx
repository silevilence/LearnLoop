import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { App } from './App'
import { isValidCron } from './components/practice/frequency'

const task = {
  id: 't',
  title: '阅读',
  status: 'in_progress',
  checkedInToday: false,
}
const practice = {
  id: 'p',
  taskId: 't',
  title: '词汇',
  type: 'table',
  frequency: { kind: 'daily' },
  table: { mode: 'all', cells: [[{ value: 'cat', state: 'practice' }]] },
  passingMode: 'accuracy',
  passingValue: 80,
  associations: [],
}
const instance = {
  id: 'i',
  scheduledDate: '2026-01-02',
  status: 'pending',
  activeSeconds: 5,
  timerStatus: 'paused',
}
const session = {
  practice,
  instance,
  question: {
    cells: [[{ id: '0:0', required: true, value: '', state: 'practice' }]],
  },
}
function open(hash: string) {
  const mock = vi.fn(async (path: string, init?: RequestInit) => {
    const data: Record<string, unknown> = {
      '/tasks': [task],
      '/tasks/t/materials': [],
      '/tasks/t/practices': [],
      '/practices/todos': [
        {
          practice,
          instance: { ...instance, timerStatus: undefined },
          overdue: true,
        },
      ],
      '/practices/p': practice,
      '/practices/p/start': session,
      '/practices/p/instances/i/table-submissions': {
        instance: {
          ...instance,
          status: 'completed',
          timerStatus: 'ended',
          passed: false,
          totalCount: 1,
          correctCount: 0,
          resultJson: JSON.stringify({
            correct: { '0:0': false },
            answers: { '0:0': 'dog' },
          }),
        },
      },
    }
    return {
      ok: true,
      json: async () => ({
        code: 0,
        data:
          init?.method === 'POST' && path.endsWith('/materials')
            ? {}
            : (data[path.slice(7)] ?? []),
      }),
    }
  })
  vi.stubGlobal('fetch', mock)
  window.location.hash = hash
  render(<App />)
  return mock
}
afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})
it('opens the exact overdue instance selected on the dashboard', async () => {
  const mock = open('#/')
  fireEvent.click(await screen.findByRole('link', { name: /补做/ }))
  await waitFor(() =>
    expect(mock).toHaveBeenCalledWith(
      '/api/v1/practices/p/start',
      expect.objectContaining({ body: '{"instanceId":"i"}' }),
    ),
  )
})
it('shows incomplete answers, confirms submission and displays the real answer', async () => {
  const mock = open('#/practice/p/run')
  const submit = await screen.findByRole('button', { name: '提交并结束练习' })
  fireEvent.click(submit)
  expect(await screen.findByText(/还有 1 格/)).toBeInTheDocument()
  fireEvent.change(screen.getByRole('textbox'), { target: { value: 'dog' } })
  fireEvent.click(submit)
  expect(screen.getByRole('dialog')).toHaveTextContent('词汇')
  expect(
    mock.mock.calls.some(([path]) => path.endsWith('table-submissions')),
  ).toBe(false)
  fireEvent.click(screen.getByRole('button', { name: '确认提交' }))
  expect(await screen.findByText(/正确答案：cat/)).toBeInTheDocument()
  expect(screen.queryByRole('textbox')).toBeNull()
})
it('keeps keyboard focus when typing in a task dialog', async () => {
  open('#/tasks/t')
  await screen.findByRole('heading', { name: '阅读' })
  fireEvent.click(screen.getByRole('button', { name: /新建学习任务/ }))
  const field = screen.getByLabelText('任务名称')
  field.focus()
  fireEvent.change(field, { target: { value: '生物' } })
  expect(field).toHaveFocus()
})
it('saves the last typed material link even without a separate add click', async () => {
  const mock = open('#/tasks/t')
  fireEvent.click(await screen.findByRole('button', { name: /\+ 添加教材/ }))
  fireEvent.change(screen.getByLabelText('教材名称'), {
    target: { value: '手册' },
  })
  fireEvent.change(screen.getByPlaceholderText(/链接名称/), {
    target: { value: '首页' },
  })
  fireEvent.change(screen.getByPlaceholderText('https://...'), {
    target: { value: 'https://example.com' },
  })
  fireEvent.click(screen.getByRole('button', { name: '保存教材' }))
  await waitFor(() =>
    expect(mock).toHaveBeenCalledWith(
      '/api/v1/tasks/t/materials',
      expect.objectContaining({
        body: expect.stringContaining('"url":"https://example.com"'),
      }),
    ),
  )
})
it('rejects invalid review intervals instead of showing success', async () => {
  open('#/settings')
  fireEvent.change(screen.getByLabelText('间隔（天）'), {
    target: { value: '0, 3, 3651' },
  })
  fireEvent.click(screen.getByRole('button', { name: '保存设置' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('3650')
  expect(localStorage.getItem('learnloop.review-intervals')).toBeNull()
})
it.each(['70 9 * * *', '0 25 * * *', '0 9 * * 5-1', '*/0 * * * *'])(
  'rejects invalid time %s',
  (expression) => expect(isValidCron(expression)).toBe(false),
)
