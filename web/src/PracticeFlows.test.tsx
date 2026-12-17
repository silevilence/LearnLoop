import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import { App } from './App'
import {
  frequencyError,
  frequencyLabel,
  parseIntervals,
  nextCronRuns,
} from './components/practice/frequency'

const practice = {
  id: 'p',
  taskId: 't',
  title: '日语单词',
  type: 'table',
  frequency: { kind: 'daily' },
  table: {
    mode: 'all',
    cells: [
      [
        { value: '苹果', state: 'fixed' },
        { value: 'りんご', state: 'practice' },
      ],
    ],
  },
  passingMode: 'accuracy',
  passingValue: 80,
  associations: [],
}
const instance = {
  id: 'i',
  scheduledDate: '2026-12-17',
  status: 'pending',
  activeSeconds: 3,
  timerStatus: 'running',
  timerStartedAt: new Date().toISOString(),
}
const file = {
  id: 'doc',
  role: 'question',
  kind: 'document',
  name: '习题.pdf',
  url: '/doc',
}
const task = {
  id: 't',
  title: '日语',
  status: 'in_progress',
  checkedInToday: false,
}
const button = (name: string) => screen.getByRole('button', { name })
const click = (name: string) => fireEvent.click(button(name))
const change = (label: string | RegExp, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } })
function setup(path = '#/practices/p', offline = false) {
  const item = { ...practice, type: offline ? 'offline' : 'table' }
  const mock = vi.fn(async (url: string, init?: RequestInit) => {
    const method = init?.method ?? 'GET'
    const map: Record<string, unknown> = {
      '/tasks': [task],
      '/tasks/t/materials': [],
      '/tasks/t/practices': method === 'POST' ? item : [item],
      '/practices/todos': [{ instance, practice: item }],
      '/practices/p': item,
      '/practices/p/history': {
        instances: [
          {
            ...instance,
            passed: true,
            status: 'completed',
            totalCount: offline ? 0 : 1,
            correctCount: 1,
          },
        ],
        frequencyChanges: [
          {
            id: 'c',
            effectiveDate: '2026-12-19',
            frequencyJson: '{"kind":"weekly","weekdays":[3,5]}',
            note: '周末休息',
          },
        ],
      },
      '/practices/p/start': { practice: item, instance },
      '/practice-instances/i/pause': { ...instance, timerStatus: 'paused' },
      '/practice-instances/i/resume': instance,
      '/practices/p/instances/i/offline-submissions': {
        ...instance,
        status: 'completed',
        timerStatus: 'ended',
        passed: false,
        completionNote: '已订正',
      },
      '/practices/p/frequency': {
        ...item,
        pendingFrequency: { kind: 'monthly', monthDays: [1, 7] },
        pendingFrequencyDate: '2026-12-18',
      },
      '/practices/p/files':
        method === 'POST'
          ? { ...file, id: 'a', role: 'answer', name: '答案.pdf' }
          : [file],
      '/practices/p/files?instanceId=i': offline
        ? [{ ...file, kind: 'result_image', name: '作业.png' }]
        : [],
      '/practice-files/doc': { ...file, role: 'answer' },
    }
    return {
      ok: true,
      json: async () => ({ code: 0, data: map[url.slice(7)] ?? [] }),
    }
  })
  vi.stubGlobal('fetch', mock)
  window.location.hash = path
  render(<App />)
  return mock
}
afterEach(() => {
  vi.unstubAllGlobals()
  sessionStorage.clear()
})
it('edits cell types by touch, checks random size and saves rules', async () => {
  const mock = setup()
  await screen.findByDisplayValue('りんご')
  click('+ 行')
  click('+ 列')
  change('第 2 行第 2 列内容', 'みかん')
  click('第 2 行第 2 列类型')
  click('整行固定显示')
  fireEvent.contextMenu(screen.getByLabelText('第 1 行第 1 列内容'))
  click('整列固定显示')
  click('第 1 行第 2 列类型')
  click('不出题')
  expect(screen.getByRole('alert')).toHaveTextContent('至少填写')
  click('第 1 行第 2 列类型')
  click('参与练习')
  click('− 列')
  click('− 行')
  click('删除行')
  change(/练习范围/, 'random')
  change('随机数量', '3')
  expect(button('保存设置')).toBeDisabled()
  change('随机数量', '1')
  change(/合格规则/, 'correct_count')
  change('要求（题）', '2')
  expect(button('保存设置')).toBeDisabled()
  change('要求（题）', '1')
  click('保存设置')
  expect(await screen.findByText('练习设置已保存。')).toBeVisible()
  expect(mock).toHaveBeenCalledWith(
    '/api/v1/practices/p',
    expect.objectContaining({
      method: 'PATCH',
      body: expect.stringContaining('"randomCount":1'),
    }),
  )
})
it('keeps edits when changing frequency and shows history with effective date', async () => {
  setup()
  await screen.findByDisplayValue('りんご')
  change('练习名称', '练习草稿')
  click('修改频率')
  fireEvent.click(screen.getByText('每周'))
  fireEvent.click(screen.getByLabelText('周一'))
  change('修改说明', '周末休息')
  click('保存，明天生效')
  expect(screen.getByText('请至少选择一个复习日期。')).toBeVisible()
  fireEvent.click(screen.getByText('自定义时间'))
  click('1-5')
  change('从别处粘贴表达式', '0 9 * * 1,3,5')
  click('还原到字段')
  expect(screen.getByText('0 9 * * 1,3,5')).toBeVisible()
  fireEvent.click(screen.getByText('间隔复习'))
  change(/间隔天数/, '1, ')
  click('保存，明天生效')
  expect(screen.getByText(/请输入 1 到/)).toBeVisible()
  change(/间隔天数/, '1, 5')
  fireEvent.click(screen.getByText('每月'))
  fireEvent.click(screen.getByLabelText('7'))
  click('保存，明天生效')
  expect(await screen.findByText(/2026-12-18 生效/)).toBeVisible()
  expect(screen.getByDisplayValue('练习草稿')).toBeVisible()
  expect(button('继续练习')).toBeDisabled()
  click('练习记录')
  expect(await screen.findByText('1/1 正确')).toBeVisible()
  expect(screen.getByText(/周末休息/)).toBeVisible()
  fireEvent.keyDown(window, { key: 'Escape' })
  expect(screen.queryByRole('dialog')).toBeNull()
})
it('creates a real starting question from the workspace', async () => {
  const mock = setup('#/tasks/t')
  await screen.findByRole('button', { name: '练习记录' })
  click('练习记录')
  await screen.findByText('1/1 正确')
  click('关闭')
  click('+ 新建练习')
  change('练习名称', '日语单词')
  change(/第一题/, '苹果')
  change('标准答案', 'りんご')
  fireEvent.click(screen.getByText('每周'))
  fireEvent.click(screen.getByLabelText('周三'))
  click('创建练习')
  await screen.findByDisplayValue('りんご')
  expect(mock).toHaveBeenCalledWith(
    '/api/v1/tasks/t/practices',
    expect.objectContaining({
      method: 'POST',
      body: expect.stringContaining('"weekdays":[1,3]'),
    }),
  )
})
it('stages, uploads, previews and removes PDFs, hiding print for answers', async () => {
  setup('#/practices/p', true)
  await screen.findByText('习题.pdf')
  click('预览')
  expect(screen.getByTitle('预览 习题.pdf')).toHaveAttribute('src', '/doc')
  click('关闭')
  change(/用途/, 'answer')
  await waitFor(() => expect(screen.queryByText('打开并打印')).toBeNull())
  const upload = () =>
    fireEvent.change(screen.getByLabelText('选择答案 PDF'), {
      target: {
        files: [new File(['abc'], '答案.pdf', { type: 'application/pdf' })],
      },
    })
  upload()
  click('移除')
  upload()
  expect(screen.getByText('待保存')).toBeVisible()
  click('保存设置')
  await screen.findByText('练习设置已保存。')
  fireEvent.click(screen.getAllByRole('button', { name: '删除' })[0])
  click('删除 PDF')
  expect(await screen.findByText('PDF 已删除。')).toBeVisible()
  expect(screen.queryByText('习题.pdf')).toBeNull()
})
it('pauses, resumes, uploads an image, and reschedules a failed offline submission', async () => {
  setup('#/practice/p/run', true)
  await screen.findByText('线下练习记录')
  fireEvent.click(
    await screen.findByRole('button', { name: /习题 · 习题.pdf/ }),
  )
  expect(screen.getByTitle('预览 习题.pdf')).toBeVisible()
  click('关闭')
  click('暂停')
  await screen.findByText('已暂停')
  click('继续计时')
  await screen.findByText('正在计时')
  change('练习说明', '已订正')
  change(/自评结果/, 'false')
  fireEvent.change(screen.getByLabelText('上传结果图片'), {
    target: { files: [new File(['abc'], '习题.jpg', { type: 'image/jpeg' })] },
  })
  await screen.findByText('已上传结果图片')
  fireEvent.keyDown(window, { key: 'Enter', ctrlKey: true })
  expect(screen.getByRole('dialog')).toHaveTextContent('自评不合格')
  click('取消')
  click('提交并结束练习')
  click('确认提交')
  await screen.findByText('本次未达标')
  click('重新安排到明天')
  expect(
    await screen.findByRole('button', { name: '已安排明天复习' }),
  ).toBeDisabled()
})
it('confirms a practice deletion and returns to the task', async () => {
  const mock = setup()
  await screen.findByDisplayValue('りんご')
  click('删除练习')
  fireEvent.click(
    within(screen.getByRole('dialog')).getByRole('button', {
      name: '删除练习',
    }),
  )
  await screen.findByRole('heading', { name: '日语' })
  expect(mock).toHaveBeenCalledWith(
    '/api/v1/practices/p',
    expect.objectContaining({ method: 'DELETE' }),
  )
})
it('checks in from the dashboard and asks before skipping a pending practice', async () => {
  const mock = setup('#/')
  await screen.findByText('今日打卡')
  click('打卡')
  await screen.findByText('已打卡')
  click('忽略')
  expect(mock).not.toHaveBeenCalledWith(
    '/api/v1/practice-instances/i/ignore',
    expect.anything(),
  )
  click('确认忽略')
  await screen.findByText('已忽略本次练习')
  expect(mock).toHaveBeenCalledWith(
    '/api/v1/practice-instances/i/ignore',
    expect.objectContaining({ method: 'POST' }),
  )
})
it('preserves interval order and handles schedule boundaries', () => {
  expect(parseIntervals('1，2 / 2  7')).toEqual([1, 2, 2, 7])
  expect(parseIntervals('1,2.1')).toEqual([])
  expect(
    frequencyLabel({ kind: 'ebbinghaus', ebbinghausIntervals: [1, 3] }),
  ).toContain('1 / 3')
  expect(frequencyError({ kind: 'cron', cron: '*/0 1 * * *' })).toBeTruthy()
  expect(nextCronRuns('bad')).toEqual([])
  expect(nextCronRuns('0/15 9-18 */2 * 1-5')).toHaveLength(5)
  expect(nextCronRuns('0 0 31 2 *')).toEqual([])
})
it('keeps only the latest message when actions follow one another', async () => {
  setup('#/')
  await screen.findByText('今日打卡')
  click('打卡')
  await screen.findByText('已完成今日打卡')
  click('忽略')
  click('确认忽略')
  await screen.findByText('已忽略本次练习')
  expect(screen.queryByText('已完成今日打卡')).toBeNull()
})
it('preserves typed answers when cancelling removal of a populated column', async () => {
  setup()
  await screen.findByDisplayValue('りんご')
  click('− 列')
  expect(screen.getByRole('dialog')).toHaveTextContent('最后一列')
  click('取消')
  expect(screen.getByDisplayValue('りんご')).toBeVisible()
})
it('explains a failed network request and offers retry', async () => {
  window.location.hash = '#/practice/p/run'
  vi.stubGlobal(
    'fetch',
    vi.fn().mockRejectedValue(new TypeError('Failed to fetch')),
  )
  render(<App />)
  expect(await screen.findByRole('alert')).toHaveTextContent('连接')
  expect(button('重试')).toBeVisible()
})

it('loads past offline images only when expanded', async () => {
  const mock = setup('#/practices/p', true)
  await screen.findByText('习题.pdf')
  click('练习记录')
  const summary = await screen.findByText('结果图片')
  expect(mock.mock.calls.some(([url]) => url.includes('instanceId=i'))).toBe(
    false,
  )
  fireEvent.click(summary)
  expect(await screen.findByRole('link', { name: '作业.png' })).toHaveAttribute(
    'href',
    '/doc',
  )
})
it('checks interval validation and fallback frequency labels', () => {
  expect(frequencyError({ kind: 'monthly', monthDays: [] })).toBeTruthy()
  expect(frequencyLabel({ kind: 'monthly' })).toContain('1 日')
  expect(frequencyLabel({ kind: 'weekly' })).toContain('一')
  expect(frequencyLabel({ kind: 'cron' })).toContain('任意时间')
  expect(frequencyLabel({ kind: 'cron', cron: '30 * 1 3 1-5' })).toContain(
    '每小时',
  )
  expect(frequencyLabel({ kind: 'ebbinghaus' })).toContain('30')
})
