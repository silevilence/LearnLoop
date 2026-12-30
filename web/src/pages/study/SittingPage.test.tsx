import { render, screen, fireEvent, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleSitting, sampleCases } from '../../test/mockSitting'
import { SittingPage } from './SittingPage'

beforeEach(() => sessionStorage.clear())
function show(props = sampleSitting()) {
  const send = vi.fn().mockResolvedValue(props.data)
  render(
    <MemoryRouter>
      <SittingPage {...props} send={send} />
    </MemoryRouter>,
  )
  return send
}
const click = (name: string | RegExp) =>
  fireEvent.click(screen.getByRole('button', { name }))
it('答单选、标记、导航及交卷提示可用键盘操作', () => {
  const send = show()
  expect(
    screen.getByRole('button', { name: '保存答题卡' }).parentElement,
  ).toHaveClass('p-study__submit')
  fireEvent.click(screen.getByLabelText(/甲选项/))
  click('标记回看')
  click('下一题')
  expect(screen.getByText('英文材料')).toBeVisible()
  expect(
    screen.getByRole('button', { name: /第 1 题.*已答.*回看/ }),
  ).toBeInTheDocument()
  fireEvent.keyDown(window, { key: 'Enter', ctrlKey: true })
  const dialog = within(screen.getByRole('dialog'))
  expect(dialog.getByText(/未答.*2/)).toBeInTheDocument()
  fireEvent.click(dialog.getByRole('button', { name: '确认交卷' }))
  expect(send).toHaveBeenCalledWith(
    expect.objectContaining({
      action: 'handKnowledge',
      confirmed: true,
      card: expect.objectContaining({
        cursor: 2,
        flags: [true, false],
        choices: [0, -1],
      }),
    }),
  )
})
it('先确认是否放弃，继续案例后无法再放弃', () => {
  const send = show(
    sampleSitting({
      phase: 'case',
      items: undefined,
      draft: undefined,
      knowledgeTimeout: true,
    }),
  )
  click('放弃案例')
  expect(send).not.toHaveBeenCalled()
  click('确认缺考')
  expect(send).toHaveBeenCalledWith({
    action: 'skipCases',
    attempt: 'mock-a',
    confirmed: true,
  })
})
it('提示漏选、超选及小问未答，切换选答后保留草稿', () => {
  const send = show(sampleCases())
  expect(screen.getByText(/时点.*经理.*交付/)).toBeVisible()
  const pick = (n: number) =>
    fireEvent.click(
      screen.getByRole('checkbox', { name: new RegExp('第 ' + n + ' 题') }),
    )
  pick(1)
  expect(screen.getByText(/请勾选必答的第 1 题/)).toBeVisible()
  pick(1)
  pick(2)
  expect(screen.getByText(/3、4、5.*再选 1 题/)).toBeVisible()
  pick(3)
  pick(5)
  expect(screen.getByRole('alert')).toHaveTextContent(/2、3、5/)
  click('下一题')
  fireEvent.change(screen.getAllByRole('textbox')[0], {
    target: { value: '已填内容' },
  })
  pick(2)
  pick(5)
  click('下一题')
  click('上一题')
  expect(screen.getByDisplayValue('已填内容')).toBeVisible()
  click('交案例分析')
  const dialog = within(screen.getByRole('dialog'))
  expect(dialog.getByText(/未答.*1\.1.*5\.2/)).not.toHaveTextContent('2.2')
  fireEvent.click(dialog.getByRole('button', { name: '确认交卷' }))
  expect(send).toHaveBeenCalledWith(
    expect.objectContaining({
      action: 'handCases',
      card: expect.objectContaining({ picks: [1, 3, 5] }),
    }),
  )
})
it('到时展示未答和未选题', () => {
  show(
    sampleSitting({
      phase: 'break',
      draft: undefined,
      items: undefined,
      caseTimeout: true,
      missing: ['1.2'],
      unselected: [2, 3, 5],
      vacant: 1,
      deadline: 0,
    }),
  )
  expect(screen.getByText(/未选题.*2、3、5/)).toBeVisible()
  expect(screen.getByText(/未答小问.*1.2/)).toBeVisible()
})

it('连考后需确认单独开始论文', () => {
  const send = show(
    sampleSitting({
      phase: 'break',
      draft: undefined,
      items: undefined,
      caseAbsent: true,
      deadline: 0,
    }),
  )
  click('开始论文')
  expect(send).not.toHaveBeenCalled()
  click('确认开考')
  expect(send).toHaveBeenCalledWith({
    action: 'openEssay',
    attempt: 'mock-a',
    confirmed: true,
  })
})
it('切换论文时主动确认交卷稿并保留各题草稿', () => {
  const send = show(
    sampleSitting({
      phase: 'essay',
      items: [
        { title: '数据', material: '甲题', parts: ['要求一'] },
        { title: '网络', material: '乙题', parts: ['要求二'] },
      ],
      draft: {
        phase: 'essay',
        flags: [false, false],
        cursor: 1,
        texts: [[''], ['']],
      },
    }),
  )
  expect(screen.getByRole('button', { name: '交论文' })).toBeDisabled()
  fireEvent.change(screen.getByRole('textbox'), {
    target: { value: '测试 一' },
  })
  expect(screen.getByText(/已写 3 字/)).toBeVisible()
  click('选第 1 题交卷')
  click('确认选题')
  click('下一题')
  fireEvent.change(screen.getByRole('textbox'), { target: { value: '新稿' } })
  click('选第 2 题交卷')
  click('确认选题')
  click('上一题')
  expect(screen.getByDisplayValue('测试 一')).toBeVisible()
  click('交论文')
  expect(within(screen.getByRole('dialog')).getByText(/计分题 2/)).toBeVisible()
  click('确认交卷')
  expect(send).toHaveBeenCalledWith(
    expect.objectContaining({
      action: 'handEssay',
      card: expect.objectContaining({
        picks: [2],
        texts: [['测试 一'], ['新稿']],
      }),
    }),
  )
})
it('严格模式有保存按钮但论文不能提前结束', () => {
  const props = sampleSitting({
    phase: 'essay',
    earliest: 7201000,
    deadline: 7201000,
    items: [{ title: '数据', parts: ['要求'] }],
    draft: {
      phase: 'essay',
      flags: [false],
      cursor: 1,
      picks: [1],
      texts: [['正文']],
    },
  })
  props.data.simulation!.mode = 'strict'
  show(props)
  expect(screen.getByText(/到时自动收卷/)).toBeVisible()
  expect(screen.getByRole('button', { name: '交论文' })).toBeDisabled()
})
