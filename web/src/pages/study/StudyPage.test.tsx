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
