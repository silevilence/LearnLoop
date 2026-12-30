import { act, fireEvent, screen, within } from '@testing-library/react'
import { learningApi } from '../../api/learning'
import { sampleStudy } from '../../test/studyFixtures'
import { renderStudyPage } from '../../test/renderStudyPage'
import type { Writing } from '../../types/study'

const outline: Writing = {
  id: 'outline',
  kind: 'outline',
  version: 1,
  title: '提纲训练',
  brief: '项目记录',
  items: [
    { prompt: '背景', text: '' },
    { prompt: '验证', text: '' },
  ],
}
const point = { id: 'proof', name: '补充验证依据', reference: '对比优化前后' }
const submitted: Writing = {
  ...outline,
  submitted: '2026-12-30',
  items: [
    { prompt: '背景', text: '改善配送' },
    { prompt: '验证', text: '快了一些', points: [point] },
  ],
}
const note = {
  id: 'note',
  materialId: 'book',
  title: '验收记录',
  content: '交付平均耗时 38 分钟',
  createdAt: '',
  updatedAt: '',
}
const book = {
  id: 'book',
  taskId: 't',
  type: 'book' as const,
  title: '配送项目',
  links: [],
}
afterEach(() => {
  vi.restoreAllMocks()
  sessionStorage.clear()
})
it('选择关联资料填入提纲指定位置，交卷前可取消，交卷后自评并复制原文', async () => {
  const notes = vi.spyOn(learningApi, 'listNotes').mockResolvedValue([note])
  vi.spyOn(learningApi, 'listMaterials')
    .mockRejectedValueOnce(new Error('资料暂不可用'))
    .mockResolvedValue([book])
  const data = sampleStudy()
  const { save } = renderStudyPage(data)
  fireEvent.click(await screen.findByText('论文训练'))
  expect(screen.getByText('还没有作答')).toBeVisible()
  save.mockResolvedValueOnce({ ...data, writings: [outline] })
  fireEvent.click(screen.getByText('开始项目提纲'))
  fireEvent.click(await screen.findByText('从项目笔记选材'))
  expect(await screen.findByText('资料暂不可用')).toBeVisible()
  fireEvent.click(screen.getByText('重试'))
  fireEvent.change(await screen.findByLabelText('选择教材'), {
    target: { value: 'book' },
  })
  fireEvent.change(screen.getByLabelText('填入提纲位置'), {
    target: { value: '1' },
  })
  fireEvent.click(await screen.findByText('验收记录'))
  fireEvent.click(screen.getByText('引用这条笔记'))
  expect(notes).toHaveBeenCalledWith('book')
  expect(screen.getByLabelText(/2\. 验证/)).toHaveValue(note.content)
  fireEvent.change(screen.getByLabelText(/1\. 背景/), {
    target: { value: '改善配送' },
  })
  fireEvent.click(screen.getByText('收起笔记'))
  expect(screen.queryByText(point.reference)).not.toBeInTheDocument()
  fireEvent.click(screen.getByText('提交并核对'))
  fireEvent.keyDown(window, { key: 'Escape' })
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  save.mockResolvedValueOnce({ ...data, writings: [submitted] })
  fireEvent.keyDown(window, { key: 'Enter', metaKey: true })
  fireEvent.click(screen.getByText('确认提交'))
  expect(await screen.findByText(point.reference)).toBeVisible()
  expect(save).toHaveBeenLastCalledWith(expect.anything(), {
    action: 'handIn',
    attempt: 'outline',
    texts: ['改善配送', note.content],
  })
  const reviewed: Writing = {
    ...submitted,
    items: [{ ...submitted.items[1], points: [{ ...point, mark: 'missed' }] }],
  }
  save.mockResolvedValueOnce({ ...data, writings: [reviewed] })
  fireEvent.change(screen.getByLabelText('补充验证依据 自评'), {
    target: { value: 'missed' },
  })
  expect(await screen.findByText('单独复练')).toBeVisible()
  expect(save).toHaveBeenLastCalledWith(expect.anything(), {
    action: 'rate',
    attempt: 'outline',
    point: 'proof',
    mark: 'missed',
  })
  const newDraft: Writing = {
    ...outline,
    version: 2,
    id: 'v2',
    parent: 'outline',
    items: [{ prompt: '验证', text: '快了一些' }],
  }
  save.mockResolvedValueOnce({ ...data, writings: [newDraft, reviewed] })
  fireEvent.click(screen.getByText('复制为新稿'))
  expect(await screen.findByRole('textbox')).toHaveValue('快了一些')
  fireEvent.click(screen.getByText('对照原答'))
  expect(await screen.findByText('查看下一稿')).toHaveAttribute(
    'href',
    expect.stringContaining('writing=v2'),
  )
})
it('复用进行中的案例，标记遗漏后单独复练一项，可从案例列表继续', async () => {
  const data = sampleStudy()
  const work: Writing = {
    ...outline,
    id: 'case',
    kind: 'case',
    title: '配送短题',
  }
  const { save } = renderStudyPage(data)
  fireEvent.click(await screen.findByRole('link', { name: '案例分析' }))
  save.mockResolvedValueOnce({ ...data, writings: [work] })
  fireEvent.click(screen.getByText('开始案例'))
  fireEvent.click(await screen.findByText('案例分析 · 作答与复练'))
  fireEvent.click(screen.getByText('继续案例'))
  expect(save).toHaveBeenCalledTimes(1)
  const reviewed: Writing = {
    ...work,
    submitted: '2026-12-30',
    items: [
      { prompt: '验证', text: '记录', points: [{ ...point, mark: 'missed' }] },
    ],
  }
  save.mockResolvedValueOnce({ ...data, writings: [reviewed] })
  screen
    .getAllByRole('textbox')
    .forEach((box) => fireEvent.change(box, { target: { value: '记录' } }))
  fireEvent.click(screen.getByText('提交并核对'))
  fireEvent.click(screen.getByText('确认提交'))
  const again: Writing = {
    ...work,
    id: 'child',
    parent: 'case',
    focus: 'proof',
    items: [{ prompt: '补充证据', text: '' }],
  }
  save.mockResolvedValueOnce({ ...data, writings: [again, reviewed] })
  fireEvent.click(await screen.findByText('单独复练'))
  expect(await screen.findByLabelText(/补充证据/)).toBeVisible()
  fireEvent.click(screen.getByText('对照原答'))
  expect(screen.getByText('继续复练')).toHaveAttribute(
    'href',
    expect.stringContaining('writing=child'),
  )
  fireEvent.click(screen.getByText('案例分析 · 作答与复练'))
  expect(screen.getByText('查看与核对')).toBeVisible()
  fireEvent.click(screen.getByText('继续作答'))
  expect(screen.getByRole('textbox')).toHaveValue('')
})
it('全文训练校验限时范围，回看提纲后续写草稿', async () => {
  const data = sampleStudy({ writings: [submitted], serverNow: 100 })
  const { save } = renderStudyPage(data, '?train=essay')
  const input = await screen.findByLabelText(/练习时长/)
  fireEvent.change(input, { target: { value: 241 } })
  expect(screen.getByText('开始限时全文')).toBeDisabled()
  fireEvent.change(input, { target: { value: '30' } })
  const essay: Writing = {
    ...outline,
    id: 'essay',
    kind: 'essay',
    title: '限时全文',
    items: [{ prompt: '正文', text: '' }],
    deadline: 1800100,
  }
  save.mockResolvedValueOnce({ ...data, writings: [essay, submitted] })
  fireEvent.click(screen.getByText('开始限时全文'))
  expect(await screen.findByRole('timer')).toHaveTextContent(/30 分/)
  expect(save).toHaveBeenCalledWith(data, {
    action: 'startWriting',
    kind: 'essay',
    minutes: 30,
  })
  fireEvent.click(screen.getByText('对照最近的提纲'))
  expect(screen.getByText(/改善配送/)).toBeVisible()
  fireEvent.change(screen.getByRole('textbox'), { target: { value: '论项目' } })
  fireEvent.click(screen.getByText('论文训练 · 作答与复练'))
  fireEvent.click(screen.getByText('继续限时全文'))
  expect(screen.getByRole('textbox')).toHaveValue('论项目')
  expect(save).toHaveBeenCalledTimes(1)
})
it('没有教材或教材没有笔记时仍能手写，作者可切换对照稿', async () => {
  const data = sampleStudy({ writings: [outline] })
  vi.spyOn(learningApi, 'listMaterials')
    .mockResolvedValueOnce([])
    .mockResolvedValueOnce([book])
  vi.spyOn(learningApi, 'listNotes').mockResolvedValue([])
  const { unmount } = renderStudyPage(data, '?writing=outline')
  fireEvent.click(await screen.findByText('从项目笔记选材'))
  expect(await screen.findByText(/这个任务还没有教材/)).toBeVisible()
  fireEvent.click(screen.getByText('收起笔记'))
  fireEvent.click(screen.getByText('从项目笔记选材'))
  fireEvent.change(await screen.findByLabelText('选择教材'), {
    target: { value: 'book' },
  })
  expect(await screen.findByText('此教材暂无笔记。')).toBeVisible()
  expect(screen.getAllByRole('textbox')[0]).toBeEnabled()
  unmount()
  const old: Writing = {
    ...submitted,
    id: 'old',
    items: [{ prompt: '验证', text: '还未测量' }],
  }
  const last: Writing = {
    ...submitted,
    id: 'final',
    items: [{ prompt: '验证', text: '最终版本' }],
  }
  renderStudyPage(
    sampleStudy({ writings: [last, submitted, old] }),
    '?writing=final',
  )
  const compare = await screen.findByLabelText(/对照稿/)
  expect(within(compare).getAllByRole('option')).toHaveLength(2)
  fireEvent.change(compare, { target: { value: 'old' } })
  expect(screen.getByText('还未测量')).toBeVisible()
})
it('失效答卷给出返回路线，避免对不存在的答卷发起保存', async () => {
  const { save } = renderStudyPage(sampleStudy(), '?writing=missing')
  expect(await screen.findByText('未找到答卷')).toBeVisible()
  await act(async () => {
    fireEvent.click(screen.getByText('学习路线'))
  })
  expect(save).not.toHaveBeenCalled()
})
