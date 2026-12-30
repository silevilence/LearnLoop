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

export function fitsCard(v: MockDraft, base: MockDraft) {
  const n = base.flags.length
  if (
    v.phase !== base.phase ||
    !Number.isInteger(v.cursor) ||
    v.cursor < 1 ||
    v.cursor > n ||
    !Array.isArray(v.flags) ||
    v.flags.length !== n ||
    v.flags.some((x) => typeof x !== 'boolean')
  )
    return false
  if (base.choices)
    return (
      Array.isArray(v.choices) &&
      v.choices.length === n &&
      v.choices.every((x) => Number.isInteger(x) && x >= -1 && x < 4)
    )
  return (
    Array.isArray(v.texts) &&
    v.texts.length === n &&
    v.texts.every(
      (row, i) =>
        Array.isArray(row) &&
        row.length === base.texts?.[i].length &&
        row.every((x) => typeof x === 'string'),
    ) &&
    (v.picks === undefined ||
      (Array.isArray(v.picks) &&
        v.picks.every((x) => Number.isInteger(x) && x >= 1 && x <= n)))
  )
}
