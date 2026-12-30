import type { Answer, Study } from '../types/study'

export function reviewStats(data: Study, area = '') {
  const areas = new Map(data.scope?.targets.map((t) => [t.id, t.area]))
  const matches = (id: string) => !area || areas.get(id) === area
  const groups = new Map<string, Answer[]>()
  const seen = new Set<string>()
  for (const a of [...data.history].reverse()) {
    if (
      seen.has(a.id) ||
      a.choice < 0 ||
      !matches(a.lesson) ||
      a.mode === 'exam'
    )
      continue
    seen.add(a.id)
    const rows = groups.get(a.lesson) ?? []
    rows.push(a)
    groups.set(a.lesson, rows)
  }
  const first: Answer[] = [],
    fresh: Answer[] = [],
    repeats: Answer[] = [],
    corrections: Answer[] = [],
    relapses: string[] = [],
    frequent: string[] = []
  for (const [id, rows] of groups) {
    let errors = 0,
      last = ''
    const wrong = new Map<string, Answer>(),
      fixed = new Set<string>()
    const used = new Set<string>()
    for (const a of rows) {
      if (a.mode === 'correction') {
        const source = wrong.get(a.originalId ?? '')
        if (source?.date === a.date) {
          corrections.push(a)
          if (a.correct && !a.hinted) fixed.add(a.date)
        }
        continue
      }
      const repeated = a.repeat || used.has(a.question.id)
      used.add(a.question.id)
      if (a.hinted) continue
      if (!a.correct) {
        errors++
        wrong.set(a.id, a)
      }
      if (a.mode === 'first' && !repeated) first.push(a)
      if (a.mode === 'review' && last && a.date > last) {
        if (repeated) repeats.push(a)
        else {
          fresh.push(a)
          if (
            !a.correct &&
            fixed.has(last) &&
            Date.parse(a.date) - Date.parse(last) === 86400000 &&
            !relapses.includes(id)
          )
            relapses.push(id)
        }
      }
      if (a.mode === 'review' || a.mode === 'first' || !a.correct) last = a.date
    }
    if (errors > 1) frequent.push(id)
  }
  const incomplete = Object.entries(data.reviews ?? {})
    .filter(([id, r]) => matches(id) && r.due && r.due <= data.today)
    .map(([id]) => id)
  return {
    groups,
    first,
    corrections,
    fresh,
    repeats,
    relapses,
    frequent,
    incomplete,
  }
}
