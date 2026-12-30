import type { Answer } from '../../api/study'

function nextDate(day: string) {
  const date = new Date(day + 'T00:00:00Z')
  date.setUTCDate(date.getUTCDate() + 1)
  return date.toISOString().slice(0, 10)
}

// Each group contributes at most once. History arrives newest first.
export function retention(history: Answer[], today: string) {
  const groups = new Map<string, Answer[]>()
  for (const answer of history.slice().reverse()) {
    const group = groups.get(answer.lesson) ?? []
    group.push(answer)
    groups.set(answer.lesson, group)
  }
  let sample = 0,
    passed = 0,
    incomplete = 0,
    late = 0,
    repeated = 0
  const rows = Array.from(groups.values()).flatMap((attempts) => {
    const first = attempts.find((a) => a.mode === 'first' && !a.hinted)
    if (!first || first.correct) return []
    const due = nextDate(first.date)
    const correction = attempts
      .slice()
      .reverse()
      .find(
        (a) =>
          a.mode === 'correction' &&
          a.date === first.date &&
          (!a.originalId || a.originalId === first.id),
      )
    const review = attempts.find(
      (a) => a.mode === 'review' && !a.hinted && a.date >= due,
    )
    let label = '未到期'
    if (review) {
      if (review.date > due) {
        late++
        label = '逾期补交'
      } else if (review.repeat || review.question.id === first.question.id) {
        repeated++
        label = '旧题重练'
      } else {
        sample++
        if (review.correct) passed++
        label = '隔日变式'
      }
    } else if (today >= due) {
      incomplete++
      label = '待独立提交'
    }
    return [
      {
        first,
        correction,
        review,
        label,
        relapse:
          !!correction?.correct &&
          label === '隔日变式' &&
          review?.correct === false,
      },
    ]
  })
  return { rows, sample, passed, incomplete, late, repeated }
}
