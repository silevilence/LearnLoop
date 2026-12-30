import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy } from '../../test/studyFixtures'
import { PointBoard } from './PointBoard'

it('按漏点评阅并能定位原文，换材料或继续改稿', () => {
  const send = vi.fn().mockResolvedValue(undefined)
  const data = sampleStudy({
    points: {
      scheduled: 2,
      due: 1,
      checked: 3,
      pending: 1,
      pendingRetries: 1,
      passed: 1,
      items: [
        {
          origin: 'w',
          attempt: 'w',
          part: 2,
          point: 'p',
          name: '验证依据',
          due: '2026-12-29',
          title: '共享库存',
          status: 'missed',
          transfer: true,
        },
        {
          origin: 'w',
          attempt: 'w',
          part: 3,
          point: 'q',
          name: '取舍',
          due: '2026-12-31',
          title: '共享库存',
          status: 'missed',
          draft: 'draft',
        },
      ],
    },
  })
  render(
    <MemoryRouter>
      <PointBoard data={data} busy={false} send={send} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/复练到期 1 项/)).toBeVisible()
  expect(screen.getByRole('link', { name: /第 2 问/ })).toHaveAttribute(
    'href',
    '/?writing=w&point=p',
  )
  fireEvent.click(screen.getByRole('button', { name: '换材料作答' }))
  expect(send).toHaveBeenCalledWith({
    action: 'transfer',
    attempt: 'w',
    point: 'p',
  })
  fireEvent.click(screen.getByText(/其余评分点/))
  expect(screen.getByRole('link', { name: '继续改写' })).toHaveAttribute(
    'href',
    '/?writing=draft',
  )
})
