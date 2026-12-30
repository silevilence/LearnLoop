import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { AuthorPage } from './AuthorPage'
import { sampleStudy } from './fixtures'

afterEach(() => sessionStorage.clear())
it('建课可增删题目，核对后才提交', () => {
  const send = vi.fn()
  render(
    <MemoryRouter>
      <AuthorPage data={sampleStudy()} busy={false} send={send} />
    </MemoryRouter>,
  )
  fireEvent.change(screen.getByLabelText('课程标题'), {
    target: { value: '配送员培训' },
  })
  fireEvent.change(screen.getByLabelText('实验模板'), {
    target: { value: 'route' },
  })
  fireEvent.click(screen.getByText('再加一道变式题'))
  expect(screen.getAllByLabelText('题干')).toHaveLength(2)
  fireEvent.click(screen.getAllByText('移除此题')[1])
  expect(screen.getByText('发布课程')).toBeDisabled()
  fireEvent.click(screen.getByLabelText(/已核对/))
  fireEvent.click(screen.getByText('发布课程'))
  expect(send).toHaveBeenCalledWith(
    {
      action: 'publish',
      confirmed: true,
      draft: expect.objectContaining({
        title: '配送员培训',
        template: 'route',
      }),
    },
    expect.any(String),
  )
})

it('只发送选定摘录，生成后可编辑，修改会取消发布确认', async () => {
  const send = vi.fn()
  const ai = { host: 'localhost', model: '本地' }
  const draft = {
    title: '草稿标题',
    goal: '目标',
    body: '正文',
    source: '教材',
    template: '',
    image: '',
    alt: '',
    link: '',
    questions: [],
  }
  const fetcher = vi.fn(async () => ({
    ok: true,
    json: async () => ({ code: 0, data: draft }),
  }))
  vi.stubGlobal('fetch', fetcher)
  render(
    <MemoryRouter>
      <AuthorPage data={sampleStudy({ ai })} busy={false} send={send} />
    </MemoryRouter>,
  )
  fireEvent.click(screen.getByText(/AI 辅助编写/))
  fireEvent.change(screen.getByLabelText('选材来源'), {
    target: { value: '教材' },
  })
  fireEvent.change(screen.getByLabelText('待发送摘录'), {
    target: { value: '选定内容' },
  })
  fireEvent.click(screen.getByText('发送摘录并生成草稿'))
  expect(await screen.findByText('草稿标题')).toBeVisible()
  expect(fetcher).toHaveBeenCalledWith(
    '/api/v1/tasks/t/study/draft',
    expect.objectContaining({
      body: JSON.stringify({
        source: '教材',
        text: '选定内容',
        target: 'lesson',
      }),
    }),
  )
  fireEvent.click(screen.getByText('用这份草稿填入编辑器'))
  expect(screen.getByLabelText('课程标题')).toHaveValue('草稿标题')
  expect(send).not.toHaveBeenCalled()
  fireEvent.click(screen.getByLabelText(/已核对/))
  fireEvent.change(screen.getByLabelText('课程标题'), {
    target: { value: '新标题' },
  })
  expect(screen.getByText('发布课程')).toBeDisabled()
  vi.unstubAllGlobals()
})
