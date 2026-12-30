import type { Answer } from '../types/study'

export function answerOutcome(a: Answer) {
  if (a.choice < 0) return '未作答'
  return a.correct ? '答对' : '答错'
}

export function answerMode(a: Answer) {
  if (a.hinted) return '看过提示'
  switch (a.mode) {
    case 'exam':
      return '模拟卷'
    case 'model':
      return '图论混合练习'
    case 'review':
      return '跨天复测'
    case 'correction':
      return '订正练习'
    case 'first':
      return '独立首答'
    default:
      return '加练'
  }
}
