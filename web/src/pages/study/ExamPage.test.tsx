import { render, screen, fireEvent, act } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { ExamPage } from './ExamPage'
import { renderStudyPage } from '../../test/renderStudyPage'
import { sampleAnswer, sampleStudy } from '../../test/studyFixtures'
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

afterEach(() => {
  vi.restoreAllMocks()
  sessionStorage.clear()
})
it('开考前校验时长，交卷后分科回顾和自评，历史答卷可返回', async () => {
  const data = sampleStudy()
  const { save } = renderStudyPage(data)
  fireEvent.click(await screen.findByRole('link', { name: '三科模拟卷' }))
  const duration = screen.getByLabelText(/总时长/)
  fireEvent.change(duration, { target: { value: '0' } })
  expect(screen.getByText('开始计时答卷')).toBeDisabled()
  fireEvent.change(duration, { target: { value: '3' } })
  const active = { ...data, exam, serverNow: 100 }
  save.mockResolvedValueOnce(active)
  fireEvent.click(screen.getByText('开始计时答卷'))
  expect(await screen.findByRole('timer')).toBeVisible()
  expect(save).toHaveBeenCalledWith(data, { action: 'startExam', minutes: 3 })
  fireEvent.click(screen.getByLabelText('甲'))
  save.mockResolvedValueOnce({ ...active, exam: { ...exam, choices: [0] } })
  await act(async () => {
    fireEvent.click(screen.getByText('保存进度'))
  })
  expect(save).toHaveBeenLastCalledWith(active, {
    action: 'saveExam',
    attempt: exam.id,
    paper: { choices: [0], caseTexts: [''], essay: '' },
  })
  fireEvent.click(screen.getByText('论文 0/1'))
  fireEvent.change(screen.getByLabelText('写一段'), {
    target: { value: '选择原因' },
  })
  fireEvent.click(screen.getByText('整卷交卷'))
  expect(screen.getByText(/还有 1 项未作答/)).toBeVisible()
  const result = {
    id: exam.id,
    date: data.today,
    timeout: false,
    objectives: ['a'],
    correct: 1,
    unanswered: 0,
    caseId: 'c',
    essayId: 'e',
  }
  const resultItem = {
    ...mock.items[0],
    points: [{ id: 'comparison', name: '两案对比', reference: '比较成本' }],
  }
  const reviewed = sampleStudy({
    exams: [result],
    history: [{ ...sampleAnswer, mode: 'exam' }],
    writings: [
      { ...mock, submitted: data.today, items: [resultItem] },
      { ...exam.essay, submitted: data.today },
    ],
  })
  save.mockResolvedValueOnce(reviewed)
  fireEvent.click(screen.getByText('确认交卷'))
  expect(await screen.findByText('三科回顾')).toBeVisible()
  expect(screen.getByText('综合知识 · 答对 1 / 1')).toBeVisible()
  expect(screen.getByText('核对论文')).toHaveAttribute(
    'href',
    expect.stringContaining('writing=e'),
  )
  fireEvent.click(screen.getByText('核对案例分析'))
  expect(screen.getByText('比较成本')).toBeVisible()
  fireEvent.click(screen.getByText('返回三科回顾'))
  fireEvent.click(screen.getByRole('link', { name: /1\. 答对/ }))
  expect(screen.getByText('答对了')).toBeVisible()
  fireEvent.click(screen.getByText('返回三科回顾'))
  fireEvent.click(screen.getByText('查看往次模拟'))
  fireEvent.click(screen.getByText(/第 1 次 · 单选答对/))
  expect(screen.getByText('三科回顾')).toBeVisible()
})
it('未交题阻止开新卷，可先回到原题', async () => {
  const open = { ...exam.items[0], mode: 'first' }
  const { save } = renderStudyPage(sampleStudy({ open }), '?exam=home')
  fireEvent.click(await screen.findByText('先完成未交题'))
  expect(screen.getByText('哪一个？')).toBeVisible()
  expect(save).not.toHaveBeenCalled()
})
it('模拟卷留空在考点记录和原卷里都显示未作答，不归为加练或答错', async () => {
  const blank = { ...sampleAnswer, mode: 'exam', choice: -1, correct: false }
  renderStudyPage(
    sampleStudy({
      history: [blank],
      reviews: {
        flow: { due: '2026-12-31', last: 'a', streak: 0, needsVariant: false },
      },
    }),
  )
  fireEvent.click(await screen.findByText(/起步 · 仍需练习/))
  fireEvent.click(
    screen.getByRole('link', { name: /模拟卷 · 未作答 · 哪个正确/ }),
  )
  expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('未作答')
  expect(screen.getByText(/模拟卷 · 第 1 版/)).toBeVisible()
  expect(
    screen.queryByText(/独立作答|再想一想|做一道订正题/),
  ).not.toBeInTheDocument()
  expect(screen.getByText(/你的答案 未作答 · 正确答案 甲/)).toBeVisible()
  expect(screen.getByText('直接练习')).toBeEnabled()
})
