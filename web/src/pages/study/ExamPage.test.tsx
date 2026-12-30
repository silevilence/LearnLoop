import { render, screen, fireEvent, act } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { ExamPage } from './ExamPage'
import { sampleStudy } from '../../test/studyFixtures'
import type { Writing, Exam } from '../../types/study'

const mock: Writing = {
  id: 'c',
  title: '订单',
  kind: 'case',
  brief: '题干',
  items: [{ prompt: '案例问题', text: '' }],
  version: 1,
}
const exam: Exam = {
  id: 'x',
  items: [
    {
      id: 'q',
      lesson: 'db',
      kind: 'text',
      prompt: '哪一个？',
      options: ['甲', '乙'],
    },
  ],
  choices: [-1],
  case: mock,
  essay: {
    ...mock,
    id: 'e',
    kind: 'essay',
    items: [{ prompt: '写一段', text: '' }],
  },
  deadline: 200000,
}
it('切换科目保留选择，整卷确认才提交', async () => {
  const send = vi.fn()
  render(
    <MemoryRouter>
      <ExamPage
        data={sampleStudy({ exam, serverNow: 100 })}
        send={send}
        busy={false}
      />
    </MemoryRouter>,
  )
  fireEvent.click(screen.getByLabelText('乙'))
  fireEvent.click(screen.getByText('下一科'))
  fireEvent.change(screen.getByLabelText('案例问题'), {
    target: { value: '方案' },
  })
  fireEvent.click(screen.getByText('下一科'))
  fireEvent.change(screen.getByLabelText('写一段'), {
    target: { value: '项目' },
  })
  expect(screen.queryByText(/解析/)).not.toBeInTheDocument()
  fireEvent.keyDown(window, { key: 'Enter', ctrlKey: true })
  expect(screen.getByRole('dialog')).toBeVisible()
  fireEvent.keyDown(window, { key: 'Escape' })
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  fireEvent.click(screen.getByText('整卷交卷'))
  expect(send).not.toHaveBeenCalled()
  await act(async () => {
    fireEvent.click(screen.getByText('确认交卷'))
  })
  expect(send).toHaveBeenCalledWith({
    action: 'finishExam',
    attempt: 'x',
    paper: { choices: [1], caseTexts: ['方案'], essay: '项目' },
  })
})

it('整卷未及时同步也能在同一标签恢复，服务器已有新版时沿用新版', () => {
  const show = (value: Exam) =>
    render(
      <MemoryRouter>
        <ExamPage
          data={sampleStudy({ exam: value, serverNow: 100 })}
          send={vi.fn()}
          busy={false}
        />
      </MemoryRouter>,
    )
  const original = { ...exam, id: 'reload' }
  const view = show(original)
  fireEvent.click(screen.getByLabelText('乙'))
  fireEvent.click(screen.getByText('下一科'))
  fireEvent.change(screen.getByLabelText('案例问题'), {
    target: { value: '刚输入的文本' },
  })
  view.unmount()
  const restored = show(original)
  expect(screen.getByLabelText('乙')).toBeChecked()
  fireEvent.click(screen.getByText('下一科'))
  expect(screen.getByLabelText('案例问题')).toHaveValue('刚输入的文本')
  restored.unmount()
  show({ ...original, choices: [0] })
  expect(screen.getByLabelText('甲')).toBeChecked()
  fireEvent.click(screen.getByText('下一科'))
  expect(screen.getByLabelText('案例问题')).toHaveValue('')
})
