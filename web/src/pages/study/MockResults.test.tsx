import {
  render,
  screen,
  fireEvent,
  within,
  waitFor,
} from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy, sampleQuestion } from '../../test/studyFixtures'
import { rules } from '../../test/mockSitting'
import type { MockReport } from '../../types/mockReport'
import { ExamPage } from './ExamPage'

function report(): MockReport {
  return {
    id: 'run',
    name: '乙卷',
    code: 'B',
    date: '2026-12-30',
    edition: '1',
    mode: 'strict',
    seen: false,
    rules,
    line: 45,
    applied: false,
    outcome: 'below',
    scores: [
      {
        kind: 'knowledge',
        score: 75,
        seconds: 7500,
        status: 'auto',
        timeout: false,
        missing: 0,
        pending: 0,
        vacant: 0,
      },
      {
        kind: 'case',
        score: 44,
        seconds: 6300,
        status: 'self',
        timeout: true,
        missing: 1,
        pending: 0,
        vacant: 0,
      },
      {
        kind: 'essay',
        score: 75,
        seconds: 7200,
        status: 'self',
        timeout: true,
        missing: 0,
        pending: 0,
        vacant: 0,
      },
    ],
    ratings: { p: { point: 'p', score: 3 } },
    works: [
      {
        number: 1,
        flag: false,
        work: {
          id: '',
          kind: 'case',
          title: '边界',
          brief: '业务资料',
          version: 1,
          items: [
            {
              prompt: '说明约束',
              text: '原文',
              points: [
                { id: 'p', name: '一致性', reference: '核对数据', score: 4 },
              ],
            },
          ],
        },
      },
    ],
    unselected: [2, 4],
    losses: [
      {
        kind: 'case',
        number: 1,
        name: '一致性',
        target: 'c1',
        point: 'p',
        reason: '证据不够',
        lost: 1,
      },
    ],
    choices: [
      {
        number: 1,
        target: 'flow',
        name: '流',
        flag: false,
        choice: 1,
        question: sampleQuestion,
      },
    ],
  }
}
function show(r = report(), load = false) {
  const data = sampleStudy({
    simulation: {
      mode: 'strict',
      rules,
      batches: [rules],
      shortSeen: false,
      runs: [r],
      report: load ? undefined : r,
    },
  })
  const send = vi.fn().mockResolvedValue(load ? undefined : data)
  render(
    <MemoryRouter initialEntries={['/?exam=run']}>
      <ExamPage data={data} busy={false} send={send} />
    </MemoryRouter>,
  )
  return send
}
it('44 分单独显示，原答与前卷弱项可查，导入需确认', async () => {
  const r = report()
  r.previous = {
    ...report(),
    code: 'A',
    name: '甲卷',
    id: 'previous',
    weak: ['边界遗漏'],
  }
  const send = show(r)
  expect(screen.getByText(/案例分析.*44.*低于.*45/)).toBeVisible()
  expect(screen.getByText(/边界遗漏/)).toBeInTheDocument()
  expect(screen.getByText(/证据不够/)).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: '加入剩余计划' }))
  expect(send).not.toHaveBeenCalled()
  fireEvent.click(
    within(screen.getByRole('dialog')).getByRole('button', {
      name: '确认安排',
    }),
  )
  expect(send).toHaveBeenCalledWith({
    action: 'planMock',
    attempt: 'run',
    confirmed: true,
  })
  await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
})
it('未评不算达线，逐点保存自评和失分原因', async () => {
  const r = report()
  r.outcome = 'pending'
  r.scores[1].pending = 1
  r.scores[1].status = 'pending'
  r.ratings = undefined
  const send = show(r)
  expect(screen.getByText(/还有评分点未评/)).toBeVisible()
  expect(screen.queryByRole('button', { name: '加入剩余计划' })).toBeNull()
  fireEvent.change(screen.getByLabelText('一致性得分'), {
    target: { value: '2' },
  })
  fireEvent.change(screen.getByLabelText('一致性自评说明'), {
    target: { value: '漏了写回' },
  })
  fireEvent.click(screen.getByRole('button', { name: '保存本场自评' }))
  expect(send).toHaveBeenCalledWith({
    action: 'gradeMock',
    attempt: 'run',
    ratings: [{ point: 'p', score: 2, note: '漏了写回' }],
  })
  await waitFor(() =>
    expect(screen.getByRole('button', { name: '保存本场自评' })).toBeDisabled(),
  )
})
it('历史加载失败后可重试', async () => {
  const send = show(report(), true)
  const retry = await screen.findByRole('button', { name: '重新读取报告' })
  expect(send).toHaveBeenCalledWith({ action: 'mockReport', attempt: 'run' })
  fireEvent.click(retry)
  await waitFor(() => expect(send).toHaveBeenCalledTimes(2))
})
it('缺考不显示通过，已安排的补弱项不重复导入', () => {
  const r = report()
  r.applied = true
  r.outcome = 'absent'
  r.scores[1].status = 'absent'
  r.losses![0].day = '2027-01-05'
  r.losses![0].parent = 'retry'
  show(r)
  expect(screen.getByText(/案例分析.*缺考/)).toBeVisible()
  expect(screen.getByText(/2027-01-05/)).toBeVisible()
  expect(screen.queryByRole('button', { name: '加入剩余计划' })).toBeNull()
})

it('综合知识可按标记或错题过滤，保留回课程入口', () => {
  const r = report()
  r.choices[0].question = { ...sampleQuestion, material: '参考材料' }
  show(r)
  fireEvent.click(screen.getByRole('button', { name: '标记回看' }))
  expect(screen.getByText('没有符合条件的题目。')).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: '错题与未答' }))
  fireEvent.click(screen.getByText(/第 1 题 · 答错/))
  expect(screen.getByText('参考材料')).toBeVisible()
  expect(screen.getByText(/正确答案/)).toBeVisible()
  expect(screen.getByRole('link', { name: /回看课程/ })).toHaveAttribute(
    'href',
    '/?lesson=flow&fromExam=run',
  )
})
