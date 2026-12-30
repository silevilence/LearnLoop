import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy } from '../../test/studyFixtures'
import { GoalPanel } from './GoalPanel'

it('显示预算与顺延项，能将案例提前并选择短测考点', () => {
  const send = vi.fn()
  render(
    <MemoryRouter>
      <GoalPanel
        data={sampleStudy({
          goal: {
            weekdays: [1],
            minutes: 20,
            priority: '',
            examDate: '2027-01-02',
          },
          agenda: {
            steps: [
              { kind: 'review', name: '流量', lesson: 'flow', minutes: 5 },
            ],
            planned: 5,
            spent: 15,
            deferred: 3,
            extraMinutes: 30,
            rest: false,
          },
        })}
        busy={false}
        send={send}
      />
    </MemoryRouter>,
  )
  expect(screen.getByText(/距考试 3 天/)).toBeVisible()
  expect(screen.getByText(/另有 3 项/)).toBeVisible()
  fireEvent.click(screen.getByText(/调整计划与优先项/))
  fireEvent.change(screen.getByLabelText(/优先项/), {
    target: { value: 'case' },
  })
  fireEvent.click(screen.getByText('保存计划'))
  expect(send).toHaveBeenCalledWith(
    { action: 'setGoal', goal: expect.objectContaining({ priority: 'case' }) },
    expect.any(String),
  )
  fireEvent.click(screen.getByText('开始短测'))
  expect(send).toHaveBeenCalledWith({ action: 'diagnose', lesson: 'flow' })
})

it('全文待安排并可指定长学习日', () => {
  const send = vi.fn()
  const data = sampleStudy({
    daily: { day: '2026-12-30', subjects: [], eligible: [] },
    goal: { weekdays: [1, 2], minutes: 20, priority: '', examDate: '' },
    agenda: {
      steps: [],
      planned: 0,
      spent: 20,
      rest: false,
      deferred: 1,
      extraMinutes: 120,
      long: [{ kind: 'topic', lesson: 'E2-a', name: '取舍', minutes: 120 }],
    },
  })
  render(
    <MemoryRouter>
      <GoalPanel data={data} send={send} busy={false} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/待安排.*连续 120 分钟/)).toBeVisible()
  fireEvent.click(screen.getByText(/调整计划与优先项/))
  fireEvent.change(screen.getByLabelText('长学习日'), {
    target: { value: '2' },
  })
  fireEvent.click(screen.getByText('保存计划'))
  expect(send).toHaveBeenCalledWith(
    {
      action: 'setGoal',
      goal: expect.objectContaining({
        longDay: 2,
        longMinutes: 120,
        minutes: 20,
      }),
    },
    expect.any(String),
  )
})

it('区分总时长缺口与连续时段不够，允许请假与暂停', () => {
  const send = vi.fn()
  const data = sampleStudy({
    daily: { day: '2026-12-30', subjects: [], eligible: [] },
    forecast: {
      reason: '考试日调整',
      days: 7,
      required: 720,
      available: 730,
      gap: 0,
      dated: true,
      mockMinutes: 720,
      blocked: 240,
      unplaced: [{ name: '甲卷 · 连考', minutes: 240 }],
    },
  })
  render(
    <MemoryRouter>
      <GoalPanel data={data} busy={false} send={send} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/还需安排 240 分钟/)).toBeVisible()
  fireEvent.click(screen.getByText(/设置备考计划/))
  fireEvent.change(screen.getByLabelText('请假日期'), {
    target: { value: '2026-12-31' },
  })
  fireEvent.click(screen.getByText('加入请假'))
  fireEvent.click(screen.getByLabelText(/暂停计划/))
  fireEvent.click(screen.getByText('保存计划'))
  expect(send).toHaveBeenCalledWith(
    {
      action: 'setGoal',
      goal: expect.objectContaining({ paused: true, leave: ['2026-12-31'] }),
    },
    expect.any(String),
  )
})
