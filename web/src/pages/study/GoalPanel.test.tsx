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
