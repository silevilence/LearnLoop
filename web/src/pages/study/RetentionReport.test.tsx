import { fireEvent, screen, within } from '@testing-library/react'
import { renderStudyPage } from '../../test/renderStudyPage'
import {
  sampleAnswer,
  sampleLesson,
  sampleStudy,
} from '../../test/studyFixtures'
import type { Answer } from '../../types/study'

afterEach(() => vi.restoreAllMocks())

it('隔日复盘可回看先错、当天改对、隔日又错的三份答卷，提示题不进入分母', async () => {
  const today = '2027-01-01'
  const first: Answer = {
    ...sampleAnswer,
    date: '2026-12-31',
    correct: false,
    choice: 1,
  }
  const correction = {
    ...sampleAnswer,
    id: 'b',
    mode: 'correction',
    originalId: first.id,
    date: first.date,
  }
  const review = {
    ...first,
    mode: 'review',
    id: 'c',
    date: today,
    question: { ...first.question, id: 'C', prompt: '隔日新题' },
  }
  const second = { ...first, id: 'd', lesson: 'route' }
  const third = { ...first, id: 'e', lesson: 'tree' }
  const lessons = [
    sampleLesson,
    { ...sampleLesson, id: 'route', title: '最短路径' },
    { ...sampleLesson, id: 'tree', title: '最小生成树' },
  ]
  renderStudyPage(
    sampleStudy({
      today,
      lessons,
      history: [
        {
          ...review,
          id: 'hinted',
          lesson: 'tree',
          hinted: true,
          correct: true,
          choice: 0,
        },
        { ...review, id: 'pass', lesson: 'route', correct: true, choice: 0 },
        review,
        correction,
        third,
        second,
        first,
      ],
    }),
  )
  fireEvent.click(
    await screen.findByText('隔日复盘 · 通过率 50% · 已交 2 组 · 未完成 1 组'),
  )
  expect(screen.getByText('待独立提交')).toBeVisible()
  const mark = screen.getByText(/当天改对，隔日仍错/)
  const row = within(mark.parentElement!)
  for (const [name, id] of [
    ['独立首答 · 错', 'a'],
    ['当天订正 · 对', 'b'],
    ['隔日变式 · 错', 'c'],
  ]) {
    expect(row.getByRole('link', { name })).toHaveAttribute(
      'href',
      '/tasks/t/study?answer=' + id,
    )
  }
  fireEvent.click(row.getByRole('link', { name: '隔日变式 · 错' }))
  expect(screen.getByRole('heading', { name: '隔日新题' })).toBeVisible()
})
