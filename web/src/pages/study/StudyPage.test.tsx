import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter, Routes, Route } from 'react-router-dom'
import { ToastProvider } from '../../components/ui/Toast'
import { StudyPage } from './StudyPage'

afterEach(() => {
  vi.unstubAllGlobals()
})
function show() {
  render(
    <MemoryRouter initialEntries={['/tasks/t/study']}>
      <ToastProvider>
        <Routes>
          <Route path="/tasks/:taskId/study" element={<StudyPage />} />
        </Routes>
      </ToastProvider>
    </MemoryRouter>,
  )
}
it('选课后可打开目标并保留已学与待练两个状态', async () => {
  const data = {
    taskId: 't',
    title: '备考',
    course: '',
    revision: 0,
    lessons: [] as object[],
    history: [],
    progress: {},
  }
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_: string, init: RequestInit) => {
      if (init.method === 'POST') {
        const { action } = JSON.parse(String(init.body))
        if (action === 'enroll')
          Object.assign(data, {
            course: 'analyst',
            lessons: [
              {
                id: 'flow',
                title: '最大流',
                goal: '测试目标',
                body: '试学内容',
                kind: 'text',
              },
            ],
          })
        if (action === 'read') data.progress = { flow: { read: true } }
        data.revision++
      }
      return { ok: true, json: async () => ({ code: 0, data: { ...data } }) }
    }),
  )
  show()
  fireEvent.click(
    await screen.findByRole('button', { name: '选用系统分析师课程' }),
  )
  fireEvent.click(await screen.findByRole('button', { name: '最大流' }))
  expect(await screen.findByText('试学内容')).toBeVisible()
  fireEvent.click(screen.getByText('标记学完'))
  expect(await screen.findByText('已学 · 待练')).toBeVisible()
})
it('加载失败可重试', async () => {
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('offline')))
  show()
  expect(await screen.findByText('重试')).toBeVisible()
})

it('恢复未交卷，确认后提交并展示原始解析', async () => {
  const q = { prompt: '每分钟最多几箱？', options: ['3', '5'], id: 'q' }
  const data = {
    taskId: 't',
    title: '备考',
    course: 'analyst',
    revision: 2,
    lessons: [],
    open: { ...q, id: 'attempt', lesson: 'flow', kind: 'text' },
    history: [],
  }
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_: string, init: RequestInit) => ({
      ok: true,
      json: async () => ({
        code: 0,
        data:
          init.method === 'POST'
            ? {
                ...data,
                open: null,
                history: [
                  {
                    id: 'attempt',
                    choice: 1,
                    correct: true,
                    question: {
                      ...q,
                      answer: 1,
                      explanation: '两路相加',
                      feedback: ['偏小', '做对了'],
                    },
                  },
                ],
              }
            : data,
      }),
    })),
  )
  show()
  fireEvent.click(await screen.findByText('继续答题'))
  fireEvent.click(screen.getByLabelText(/5/))
  fireEvent.click(screen.getByText('提交答案'))
  fireEvent.click(screen.getByText('确认提交'))
  expect(await screen.findByText('两路相加')).toBeVisible()
})

it('错题回到原图并保留考点筛选', async () => {
  const q = {
    prompt: '扩宽出口？',
    id: 'A',
    params: [6, 4, 3, 5, 9],
    answer: 0,
    options: ['7', '9'],
    feedback: ['正确', '只看了出口'],
    explanation: '两路最多送 7 箱',
    focus: ['MT', 'AM,SB'],
  }
  const data = {
    taskId: 't',
    title: '备考',
    course: 'analyst',
    revision: 3,
    lessons: [{ id: 'flow', title: '最大流' }],
    progress: {},
    history: [
      {
        id: 'a',
        lesson: 'flow',
        kind: 'flow',
        correct: false,
        choice: 1,
        question: q,
      },
    ],
  }
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => ({ ok: true, json: async () => ({ code: 0, data }) })),
  )
  show()
  fireEvent.click(await screen.findByText(/错题本/))
  fireEvent.change(screen.getByRole('combobox'), { target: { value: 'flow' } })
  fireEvent.click(screen.getByText('扩宽出口？'))
  fireEvent.click(screen.getByText('回到原图'))
  expect(screen.getByRole('slider')).toHaveValue('9')
  fireEvent.click(screen.getByText('返回错题本'))
  expect(screen.getByRole('combobox')).toHaveValue('flow')
})

it('将首答、待复测、未完成分开，能打开到期变式和原答卷', async () => {
  const first = {
    id: 'attempt',
    lesson: 'x',
    mode: 'first',
    correct: false,
    date: '2026-12-28',
    question: { prompt: '原题' },
  }
  const data = {
    taskId: 't',
    title: '备考',
    course: 'analyst',
    revision: 2,
    today: '2026-12-29',
    lessons: [{ id: 'x', title: '流量' }],
    history: [first],
    progress: {},
    reviews: { x: { due: '2026-12-29', streak: 0 } },
  }
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_: string, init: RequestInit) => ({
      ok: true,
      json: async () => ({
        code: 0,
        data:
          init.method === 'POST' &&
          JSON.parse(String(init.body)).action === 'review'
            ? {
                ...data,
                open: {
                  id: 'new',
                  mode: 'review',
                  options: ['a', 'b'],
                  prompt: '全新的问法',
                },
              }
            : data,
      }),
    })),
  )
  show()
  expect(await screen.findByText(/独立首答答对 0 \/ 1/)).toBeVisible()
  fireEvent.click(screen.getByText(/仍需练习/))
  expect(screen.getByRole('link', { name: /首答.*答错/ })).toHaveAttribute(
    'href',
    '/tasks/t/study?answer=attempt',
  )
  fireEvent.click(screen.getByText('开始复测'))
  expect(await screen.findByText('全新的问法')).toBeVisible()
})

it('提交失败仍保留已选答案，可以再次确认', async () => {
  const data = {
    taskId: 't',
    course: 'analyst',
    revision: 2,
    lessons: [],
    history: [],
    open: { id: 'retry', options: ['甲', '乙'], prompt: '选择项目' },
  }
  let tries = 0
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_: string, init: RequestInit) => {
      if (init.method === 'POST') {
        if (++tries === 1) throw new TypeError('offline')
        return {
          ok: true,
          json: async () => ({
            code: 0,
            data: {
              ...data,
              open: null,
              history: [
                {
                  id: 'retry',
                  correct: true,
                  choice: 0,
                  question: { ...data.open, answer: 0, feedback: ['对', '错'] },
                },
              ],
            },
          }),
        }
      }
      return { ok: true, json: async () => ({ code: 0, data }) }
    }),
  )
  show()
  fireEvent.click(await screen.findByText('继续答题'))
  fireEvent.click(screen.getByLabelText('甲'))
  fireEvent.click(screen.getByText('提交答案'))
  fireEvent.click(screen.getByText('确认提交'))
  await screen.findByRole('button', { name: '提交答案' })
  expect(screen.getByLabelText('甲')).toBeChecked()
  fireEvent.click(screen.getByText('提交答案'))
  fireEvent.click(await screen.findByText('确认提交'))
  expect(await screen.findByText('答对了')).toBeVisible()
})

it('优先展示下节实验，支持在路线内按需查看关联教材及笔记', async () => {
  const data = {
    taskId: 't',
    title: '准备考试',
    course: 'analyst',
    current: '',
    revision: 1,
    lessons: [
      {
        id: 'flow',
        title: '最大流',
        kind: 'flow',
        body: '原文',
        goal: '找瓶颈',
        warmup: { id: '1', params: [5, 3, 2, 4, 8], options: ['4', '5'] },
      },
    ],
    history: [],
    progress: {},
    nextLesson: 'flow',
  }
  const request = vi.fn(async (url: string) => ({
    ok: true,
    json: async () => ({
      code: 0,
      data: url.endsWith('/materials')
        ? [{ id: 'book', title: '讲义' }]
        : url.endsWith('/notes')
          ? [{ id: 'n', title: '容量', content: '单条通道取最小值' }]
          : data,
    }),
  }))
  vi.stubGlobal('fetch', request)
  show()
  const next = await screen.findByRole('button', { name: '开始学习 · 最大流' })
  expect(screen.getByRole('progressbar', { name: '已学小节' })).toHaveAttribute(
    'max',
    '1',
  )
  expect(screen.getByRole('img', { name: /共用出口/ })).toBeInTheDocument()
  expect(request).toHaveBeenCalledTimes(1)
  fireEvent.click(screen.getByText('教材与笔记'))
  fireEvent.change(await screen.findByLabelText('选择教材'), {
    target: { value: 'book' },
  })
  fireEvent.click(await screen.findByText('容量'))
  expect(screen.getByText('单条通道取最小值')).toBeVisible()
  expect(screen.queryByText('引用这条笔记')).not.toBeInTheDocument()
  document.documentElement.scrollTop = 500
  fireEvent.click(next)
  expect(await screen.findByText('原文')).toBeVisible()
  expect(document.documentElement.scrollTop).toBe(0)
})
