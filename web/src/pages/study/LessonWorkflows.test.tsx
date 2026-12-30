import { act, fireEvent, screen, within } from '@testing-library/react'
import { renderStudyPage } from '../../test/renderStudyPage'
import {
  sampleStudy,
  sampleAnswer,
  sampleLesson,
  sampleQuestion,
} from '../../test/studyFixtures'
import type { Study } from '../../types/study'

afterEach(() => {
  vi.restoreAllMocks()
  sessionStorage.clear()
})
const open = {
  id: 'a',
  mode: 'first',
  lesson: 'flow',
  kind: 'text',
  options: ['甲', '乙'],
  prompt: '选择哪条路？',
}
const due = { due: '2026-12-31', last: 'q', streak: 0, needsVariant: false }
async function submit(option: string) {
  fireEvent.click(screen.getByLabelText(option))
  fireEvent.click(screen.getByText('提交答案'))
  await act(async () => {
    fireEvent.click(screen.getByText('确认提交'))
  })
}
it('个人课程插图需主动加载，加载错误可重试，热身选择与正式作答分离', async () => {
  const lesson = {
    ...sampleLesson,
    link: 'https://example.org/reference',
    image: 'https://example.org/image.png',
    alt: '示例路线',
  }
  const data = sampleStudy({
    course: 'personal',
    lessons: [lesson],
    current: 'flow',
    nextLesson: 'flow',
  })
  const { save } = renderStudyPage(data)
  fireEvent.click(
    await screen.findByRole('button', { name: '继续学习 · 起步' }),
  )
  expect(save).not.toHaveBeenCalled()
  expect(screen.getByText('打开参考资料 ↗')).toHaveAttribute(
    'href',
    lesson.link,
  )
  expect(screen.queryByRole('img')).not.toBeInTheDocument()
  fireEvent.click(screen.getByText('显示外部插图'))
  const img = screen.getByRole('img', { name: lesson.alt })
  expect(img).toHaveAttribute('referrerpolicy', 'no-referrer')
  fireEvent.error(img)
  fireEvent.click(screen.getByText('加载失败，重试'))
  expect(screen.getByRole('img')).toHaveAttribute('src', lesson.image)
  fireEvent.click(screen.getByText('甲'))
  expect(screen.getByText('对 比较')).toBeVisible()
  fireEvent.click(screen.getByText('乙'))
  expect(screen.getByText('错 比较')).toBeVisible()
  expect(save).not.toHaveBeenCalled()
  await act(async () => {
    fireEvent.click(screen.getByText('保存学习位置'))
  })
  expect(save).toHaveBeenCalledWith(data, {
    action: 'position',
    step: 'lab',
    params: [],
    lesson: 'flow',
  })
  fireEvent.click(screen.getByText('回到目录'))
  expect(screen.queryByText('三科模拟卷')).not.toBeInTheDocument()
  save.mockResolvedValueOnce({ ...data, open })
  fireEvent.click(screen.getByText('直接练习'))
  expect(await screen.findByText(open.prompt)).toBeVisible()
  expect(screen.queryByText('比较')).not.toBeInTheDocument()
  save.mockResolvedValueOnce({ ...data, open: { ...open, hint: '先想一想' } })
  fireEvent.click(screen.getByText(/看提示（/))
  expect(await screen.findByText(/辅助练习 · 单选/)).toBeVisible()
  save.mockResolvedValueOnce({
    ...data,
    history: [
      {
        ...sampleAnswer,
        hinted: true,
        question: { ...sampleQuestion, source: '本人编写', location: 'image' },
      },
    ],
  })
  await submit('甲')
  expect(screen.getByText('答对了')).toBeVisible()
  fireEvent.click(screen.getByText(/回看插图/))
  expect(screen.getByText('显示外部插图')).toBeVisible()
  expect(screen.queryByText('做一道订正题')).not.toBeInTheDocument()
})
it.each(['route', 'tree', 'dfd', 'flow'])(
  '从预测进入 %s 实验并保留实验位置',
  async (kind) => {
    const weights = kind === 'flow' ? [5, 3, 2, 4, 8] : [2, 7, 6, 3, 2, 1]
    const warmup = {
      ...sampleQuestion,
      params: kind === 'dfd' ? undefined : weights,
      dfd:
        kind === 'dfd'
          ? {
              from: '用户',
              process: '审核',
              to: '仓库',
              input: '甲',
              output: '乙',
              blank: 'in' as const,
            }
          : undefined,
    }
    const data = sampleStudy({ lessons: [{ ...sampleLesson, kind, warmup }] })
    const { save } = renderStudyPage(data, '?lesson=flow')
    fireEvent.click(await screen.findByText('甲'))
    if (kind === 'dfd') {
      fireEvent.click(screen.getByText('检查输出'))
      expect(screen.getByText('审核向仓库发出乙。')).toBeVisible()
      fireEvent.click(screen.getByText('甲'))
      expect(screen.getByText('这条数据流与需求一致。')).toBeVisible()
      fireEvent.click(screen.getByText('复位'))
      expect(screen.getByText('输入 · ？')).toBeVisible()
    } else {
      const slider = screen.getByRole('slider')
      fireEvent.change(slider, { target: { value: '7' } })
      expect(slider).toHaveValue('7')
      fireEvent.click(screen.getByText('文字模式'))
      expect(screen.getByText(/上路 S|双向线路，/)).toBeVisible()
    }
    await act(async () => {
      fireEvent.click(screen.getByText('保存实验位置'))
    })
    expect(save).toHaveBeenCalledWith(data, {
      action: 'position',
      lesson: 'flow',
      step: 'lab',
      params: kind === 'dfd' ? [] : [...weights.slice(0, -1), 7],
    })
  },
)
it('保存错因并做订正题，首答和筛选保持不变', async () => {
  const a = {
    ...sampleAnswer,
    correct: false,
    choice: 1,
    question: { ...sampleQuestion, location: 'body', source: '题库' },
  }
  const data = sampleStudy({ history: [a], reviews: { flow: due } })
  const { save } = renderStudyPage(data, '?answer=a&mistakes=flow')
  expect(await screen.findByText(/当前复测日 2026-12-31/)).toBeVisible()
  fireEvent.click(screen.getByText(/回看正文/))
  expect(screen.getByText(sampleLesson.body)).toBeVisible()
  fireEvent.click(screen.getByText('查看提示与各选项解析'))
  expect(screen.getByText('甲 · 对（正确）')).toBeVisible()
  const noted = { ...data, notes: { a: '忽略了支路' } }
  save.mockResolvedValueOnce(noted)
  fireEvent.change(screen.getByLabelText('我的错因'), {
    target: { value: '忽略了支路' },
  })
  await act(async () => {
    fireEvent.click(screen.getByText('保存错因'))
  })
  expect(save).toHaveBeenLastCalledWith(data, {
    action: 'note',
    attempt: 'a',
    note: '忽略了支路',
  })
  save.mockResolvedValueOnce({
    ...noted,
    open: { ...open, id: 'b', mode: 'correction' },
  })
  fireEvent.click(screen.getByText('做一道订正题'))
  expect(await screen.findByText(/订正练习 · 单选/)).toBeVisible()
  save.mockResolvedValueOnce({
    ...noted,
    history: [
      { ...sampleAnswer, id: 'b', mode: 'correction', originalId: 'a' },
      a,
    ],
  })
  await submit('甲')
  expect(screen.getByText(/本次订正不覆盖原答/)).toBeVisible()
  fireEvent.click(screen.getByText('返回错题本'))
  expect(screen.getByLabelText(/选择考点/)).toHaveValue('flow')
  expect(screen.getByText('我的备注 · 忽略了支路')).toBeVisible()
  expect(screen.getByText(/错过 1 次/)).toBeVisible()
})
it('短测通过后可跳过讲解，已读数仍为零', async () => {
  const data = sampleStudy({ open: { ...open, diagnostic: true } })
  const { save } = renderStudyPage(data, '?answer=a')
  expect(await screen.findByText(/课前短测/)).toBeVisible()
  const passed = sampleStudy({
    history: [{ ...sampleAnswer, diagnostic: true }],
  })
  save.mockResolvedValueOnce(passed)
  await submit('甲')
  const skipped = {
    ...passed,
    progress: { flow: { step: 'intro', read: false, skipped: true } },
  }
  save.mockResolvedValueOnce(skipped)
  fireEvent.click(screen.getByText('跳过本节讲解'))
  expect(await screen.findByText(/已跳过讲解/)).toBeVisible()
  fireEvent.click(screen.getByText('学习路线'))
  expect(screen.getByText(/已学 0 \/ 1 节/)).toBeVisible()
  expect(screen.getByText(/短测跳过/)).toBeVisible()
})
it('混合训练先选模型，交卷后才链接具体课程', async () => {
  const data = sampleStudy({
    lessons: [{ ...sampleLesson, id: 'tree', title: '生成树' }],
  })
  const { save } = renderStudyPage(data)
  save.mockResolvedValueOnce({
    ...data,
    open: { ...open, kind: 'model', mode: 'model', lesson: '' },
  })
  fireEvent.click(await screen.findByText(/图论混合练习/))
  expect(await screen.findByText(open.prompt)).toBeVisible()
  expect(screen.queryByText('生成树')).not.toBeInTheDocument()
  const result: Study = {
    ...data,
    history: [
      { ...sampleAnswer, kind: 'model', mode: 'model', lesson: 'tree' },
    ],
  }
  save.mockResolvedValueOnce(result)
  await submit('甲')
  expect(screen.getByText('回到课程 · 生成树')).toHaveAttribute(
    'href',
    expect.stringContaining('lesson=tree'),
  )
  fireEvent.click(screen.getByText('学习路线'))
  fireEvent.click(screen.getByText(/作答历史/))
  const history = screen.getByText(/作答历史/).parentElement!
  expect(within(history).getByRole('link')).toHaveAttribute(
    'href',
    expect.stringContaining('answer=a'),
  )
  expect(screen.getByText('独立首答答对 0 / 0')).toBeVisible()
})
it('失效答卷能返回目录，没有错题时给出说明', async () => {
  renderStudyPage(sampleStudy(), '?answer=missing')
  expect(await screen.findByText('未找到这次答题')).toBeVisible()
  fireEvent.click(screen.getByText('学习路线'))
  fireEvent.click(screen.getByText('错题本'))
  expect(screen.getByText('这里还没有错题')).toBeVisible()
})
