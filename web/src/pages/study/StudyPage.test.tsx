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
  fireEvent.click(await screen.findByText('最大流'))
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
