import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { Coverage } from './Coverage'
import {
  sampleStudy,
  sampleLesson,
  sampleAnswer,
} from '../../test/studyFixtures'
it('区分未收录主题、已学待练、待复测，能查版本和来源', () => {
  const lesson = {
    ...sampleLesson,
    title: '事务',
    id: 'db',
    kind: 'text',
    chapter: '数据库',
    source: '手工编写',
    version: 2,
  }
  const data = sampleStudy({
    lessons: [lesson, { ...lesson, id: 'design', title: '模块' }],
    history: [{ ...sampleAnswer, lesson: 'design', mode: 'first' }],
    progress: { db: { read: true, step: 'intro' } },
    reviews: {
      design: { due: '2027-01-01', last: 'A', streak: 0, needsVariant: false },
    },
  })
  render(
    <MemoryRouter>
      <Coverage data={data} />
    </MemoryRouter>,
  )
  fireEvent.click(screen.getByText(/考点覆盖表/))
  expect(screen.getByText(/已学 · 待练/)).toBeVisible()
  expect(screen.getByText(/待复测/)).toBeVisible()
  expect(screen.getAllByText(/未收录/).length).toBeGreaterThan(10)
  expect(screen.getAllByText(/手工编写 · 第 2 版/).length).toBe(2)
})
