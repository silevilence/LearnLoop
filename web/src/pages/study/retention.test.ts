import type { Answer } from '../../types/study'
import { retention } from '../../utils/retention'

function attempt(
  lesson: string,
  mode: string,
  date: string,
  correct: boolean,
  hinted = false,
  repeat = false,
): Answer {
  return {
    id: lesson + mode,
    lesson,
    kind: 'text',
    version: 1,
    mode,
    date,
    correct,
    hinted,
    repeat,
    choice: 0,
    question: {
      id: mode,
      prompt: mode,
      options: ['对', '错'],
      feedback: ['是', '否'],
      focus: ['段落', '段落'],
      hint: '查看',
      explanation: '解答',
      answer: 1,
    },
  }
}
it('仅统计首错后独立提交的首次到期变式，待交、逾期、旧题、提示另列', () => {
  const first = ['a', 'b', 'c', 'd', 'e', 'f'].map((id) =>
    attempt(id, 'first', '2026-12-31', false),
  )
  const history = [
    ...first,
    attempt('a', 'correction', '2026-12-31', true),
    attempt('a', 'review', '2027-01-01', false),
    attempt('a', 'review', '2027-01-02', true),
    attempt('b', 'review', '2027-01-01', true),
    attempt('c', 'review', '2027-01-01', true, true),
    attempt('d', 'review', '2027-01-02', true),
    attempt('e', 'review', '2027-01-01', true, false, true),
    attempt('g', 'first', '2027-01-02', true),
    attempt('h', 'first', '2027-01-02', false),
  ]
  const report = retention(history.reverse(), '2027-01-02')
  expect(report).toMatchObject({
    sample: 2,
    passed: 1,
    incomplete: 2,
    late: 1,
    repeated: 1,
  })
  expect(
    report.rows.filter((r) => r.relapse).map((r) => r.first.lesson),
  ).toEqual(['a'])
  expect(retention(first, '2026-12-31')).toMatchObject({
    sample: 0,
    incomplete: 0,
  })
})
