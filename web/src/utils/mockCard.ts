import type { ExamRules, MockDraft } from '../types/simulation'
export function blanks(d: MockDraft) {
  if (d.choices)
    return d.choices.flatMap((v, i) => (v < 0 ? [String(i + 1)] : []))
  return (d.texts ?? []).flatMap((row, i) =>
    d.picks?.includes(i + 1)
      ? row.flatMap((v, j) => (v.trim() ? [] : [String(i + 1) + '.' + (j + 1)]))
      : [],
  )
}

export function selectionWarning(d: MockDraft, f: ExamRules['format']) {
  if (d.phase !== 'case') return ''
  const p = d.picks ?? []
  if (!p.includes(f.requiredCase))
    return '请勾选必答的第 ' + f.requiredCase + ' 题'
  const opt = p.filter((n) => n !== f.requiredCase)
  if (opt.length < f.choose) {
    const others = d.flags.flatMap((_, i) => (p.includes(i + 1) ? [] : [i + 1]))
    return (
      '请从第 ' +
      others.join('、') +
      ' 题中再选 ' +
      (f.choose - opt.length) +
      ' 题'
    )
  }
  return ''
}
