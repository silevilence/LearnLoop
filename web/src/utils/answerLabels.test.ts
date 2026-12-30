import { sampleAnswer } from '../test/studyFixtures'
import { answerMode, answerOutcome } from './answerLabels'

it.each([
  ['first', '独立首答'],
  ['extra', '加练'],
  ['correction', '订正练习'],
  ['review', '跨天复测'],
  ['exam', '模拟卷'],
  ['model', '图论混合练习'],
])('区分作答方式 %s 和提示记录', (mode, expected) => {
  expect(answerMode({ ...sampleAnswer, mode })).toBe(expected)
  expect(answerMode({ ...sampleAnswer, mode, hinted: true })).toBe('看过提示')
})

it('区分正确、错误与空白答卷', () => {
  expect(answerOutcome(sampleAnswer)).toBe('答对')
  expect(answerOutcome({ ...sampleAnswer, correct: false })).toBe('答错')
  expect(answerOutcome({ ...sampleAnswer, choice: -1, correct: false })).toBe(
    '未作答',
  )
})
