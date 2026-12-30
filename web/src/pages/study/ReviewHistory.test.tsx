import { render, fireEvent, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import {
  sampleStudy,
  sampleAnswer,
  sampleLesson,
} from '../../test/studyFixtures'
import { reviewStats } from '../../utils/reviewStats'
import { RetentionReport } from './RetentionReport'
const first = { ...sampleAnswer, correct: false, choice: 1 }
const review = {
  ...first,
  mode: 'review',
  id: 'r',
  date: '2026-12-31',
  question: { ...first.question, id: 'C' },
}
const data = sampleStudy({
  today: '2027-01-01',
  lessons: [sampleLesson, { ...sampleLesson, id: 'db', title: '事务' }],
  scope: {
    areas: [
      { id: 'K17', subject: 'knowledge', name: '运筹' },
      { id: 'K3', subject: 'knowledge', name: '数据库' },
    ],
    targets: [
      { id: 'flow', area: 'K17', ref: '17', goal: '流量', textbook: '1' },
      { id: 'db', area: 'K3', ref: '3', goal: '事务', textbook: '2' },
    ],
    version: 'test',
    sources: {},
    pending: {},
  },
  history: [
    { ...review, id: 'extra', repeat: true, correct: true, date: '2027-01-01' },
    review,
    review,
    {
      ...review,
      id: 'h',
      hinted: true,
      correct: true,
      question: { ...review.question, id: 'D' },
    },
    { ...sampleAnswer, id: 'c', mode: 'correction', originalId: 'a' },
    first,
    { ...sampleAnswer, id: 'd', lesson: 'db' },
  ],
  reviews: {
    db: { due: '2026-12-31', last: 'A', streak: 0, needsVariant: false },
  },
})
it('分组按唯一答卷统计，提示与旧题分列', () => {
  const s = reviewStats(data)
  expect(s.first).toHaveLength(2)
  expect(s.fresh).toHaveLength(1)
  expect(s.repeats).toHaveLength(1)
  expect(s.corrections).toHaveLength(1)
  expect(s.relapses).toHaveLength(1)
  expect(s.incomplete).toHaveLength(1)
  expect(reviewStats(data, 'K3').fresh).toHaveLength(0)
})
it('按领域查看原答卷，有效样本为空时不展示百分比', () => {
  render(
    <MemoryRouter>
      <RetentionReport data={data} />
    </MemoryRouter>,
  )
  fireEvent.click(screen.getByText(/复习效果/))
  expect(screen.getByText(/当天改对，次日仍错/)).toBeVisible()
  expect(screen.getByRole('link', { name: /独立复测.*错误/ })).toHaveAttribute(
    'href',
    '/?answer=r',
  )
  fireEvent.change(screen.getByLabelText('筛选复习领域'), {
    target: { value: 'K3' },
  })
  expect(screen.getByText(/暂无到期独立样本/)).toBeVisible()
  expect(screen.queryByText(/100%/)).toBeNull()
  expect(screen.queryByText(/次日仍错/)).toBeNull()
})

it('同题看提示后重答不能当作新题', () => {
  const s = reviewStats({
    ...data,
    history: [review, { ...review, id: 'h', hinted: true }, first],
  })
  expect(s.fresh).toHaveLength(0)
  expect(s.repeats).toHaveLength(1)
})
