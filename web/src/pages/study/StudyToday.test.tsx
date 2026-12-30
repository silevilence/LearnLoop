import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { StudyTimerLink } from '../../components/study/StudyTimerLink'
import { MemoryRouter, Routes, Route, Link } from 'react-router-dom'
import { AppShell } from '../../components/AppShell'
import { ToastProvider } from '../../components/ui/Toast'
import { DashboardPage } from '../dashboard/DashboardPage'

afterEach(() => vi.unstubAllGlobals())
it('课程不可用时旧待办和打卡仍然可用，单独重试课程', async () => {
  let failure = true
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string) => {
      if (url.endsWith('study/timers'))
        return {
          ok: true,
          json: async () => ({
            code: 0,
            data: [
              {
                deadline: 120000,
                serverNow: 60000,
                taskId: 't',
                writing: 'essay',
              },
            ],
          }),
        }
      if (url.endsWith('study/today') && failure) throw new TypeError('offline')
      const data = url.endsWith('tasks')
        ? [
            {
              id: 't',
              title: '备考',
              status: 'in_progress',
              studyEnabled: true,
            },
          ]
        : url.endsWith('todos')
          ? [
              {
                instance: { id: 'one' },
                practice: { title: '原有填表', id: 'p', type: 'table' },
              },
            ]
          : [
              {
                mode: 'review',
                count: 1,
                title: '备考',
                taskId: 't',
                lesson: 'flow',
              },
            ]
      return { ok: true, json: async () => ({ code: 0, data }) }
    }),
  )
  render(
    <MemoryRouter>
      <ToastProvider>
        <Routes>
          <Route element={<AppShell />}>
            <Route index element={<DashboardPage />} />
          </Route>
        </Routes>
      </ToastProvider>
    </MemoryRouter>,
  )
  expect(await screen.findByText(/互动课程暂时加载失败/)).toBeVisible()
  expect(screen.getByText('原有填表')).toBeVisible()
  expect(screen.getByText('今日打卡')).toBeVisible()
  expect(screen.getByRole('link', { name: /限时全文/ })).toHaveAttribute(
    'href',
    '/tasks/t/study?writing=essay',
  )
  failure = false
  fireEvent.click(screen.getByText('重试'))
  expect(await screen.findByRole('link', { name: '去复测' })).toHaveAttribute(
    'href',
    '/tasks/t/study?review=flow',
  )
})

it('其他页面交卷后离开看板，空计时列表清除已结束的计时入口', async () => {
  const request = vi
    .fn()
    .mockResolvedValueOnce({
      ok: true,
      json: async () => ({
        code: 0,
        data: [
          { deadline: 120000, serverNow: 60000, taskId: 't', writing: '' },
        ],
      }),
    })
    .mockResolvedValueOnce({
      ok: true,
      json: async () => ({ code: 0, data: [] }),
    })
  vi.stubGlobal('fetch', request)
  render(
    <MemoryRouter>
      <StudyTimerLink />
      <Link to="/tasks">返回任务</Link>
    </MemoryRouter>,
  )
  expect(await screen.findByRole('link', { name: /三科模拟卷/ })).toBeVisible()
  fireEvent.click(screen.getByText('返回任务'))
  await waitFor(() =>
    expect(
      screen.queryByRole('link', { name: /三科模拟卷/ }),
    ).not.toBeInTheDocument(),
  )
})
