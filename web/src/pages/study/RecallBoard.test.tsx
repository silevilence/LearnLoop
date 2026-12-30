import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy } from '../../test/studyFixtures'
import { ReviewPanel } from './ReviewPanel'
it('区分逾期、缺题、欠量和七天预告，复测续用已开的答卷', () => {
  const send = vi.fn().mockResolvedValue(undefined)
  const data = sampleStudy({
    recall: {
      due: 2,
      overdue: 1,
      deferred: 1,
      missing: 1,
      next: '2027-01-03',
      ready: [
        {
          target: 'flow',
          name: '流量',
          strengthen: true,
          due: '2026-12-25',
          attempt: 'continued',
        },
        {
          target: 'tree',
          name: '成本',
          strengthen: false,
          due: '2026-12-30',
          blocked: true,
        },
      ],
      week: [
        { target: 'db', name: '数据库', strengthen: false, due: '2027-01-03' },
      ],
    },
  })
  render(
    <MemoryRouter>
      <ReviewPanel data={data} busy={false} send={send} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/逾期 1 项/)).toBeVisible()
  expect(screen.getByText(/顺延 1 项/)).toBeVisible()
  expect(screen.getByRole('link', { name: '继续复测' })).toHaveAttribute(
    'href',
    '/?answer=continued',
  )
  expect(screen.getByRole('link', { name: '补题' })).toHaveAttribute(
    'href',
    '/?bank=1',
  )
  fireEvent.click(screen.getByText(/未来七天/))
  expect(screen.getByText(/数据库/)).toBeVisible()
})
