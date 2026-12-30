import { sampleCases, sampleSitting, rules } from '../test/mockSitting'
import { blanks, selectionWarning, fitsCard } from './mockCard'

it('列出具体空白项，跳过未选题及已答题', () => {
  const obj = sampleSitting().active.draft!
  expect(blanks({ ...obj, choices: [3, -1] })).toEqual(['2'])
  expect(selectionWarning(obj, rules.format)).toBe('')
  const d = sampleCases().active.draft!
  expect(
    blanks({
      ...d,
      picks: [1, 3],
      texts: [
        ['填写', ' '],
        ['', ''],
        ['', '填写'],
      ],
    }),
  ).toEqual(['1.2', '3.1'])
  expect(selectionWarning(d, rules.format)).toContain('2、3、4、5')
  expect(selectionWarning({ ...d, picks: undefined }, rules.format)).toContain(
    '必答',
  )
  expect(selectionWarning({ ...d, picks: [1, 2, 3] }, rules.format)).toBe('')
})

it('恢复前检查本地草稿与题量、科目、题号和小问一致', () => {
  const q = sampleSitting().active.draft!
  const c = sampleCases().active.draft!
  expect(fitsCard(q, q)).toBe(true)
  expect(fitsCard(c, c)).toBe(true)
  expect(fitsCard(q, c)).toBe(false)
  for (const patch of [
    { cursor: 0 },
    { cursor: 3 },
    { cursor: 1.5 },
    { flags: [] },
    { choices: [-1, 4] },
    { choices: undefined },
  ])
    expect(fitsCard({ ...q, ...patch }, q)).toBe(false)
  expect(fitsCard({ ...c, texts: [] }, c)).toBe(false)
  expect(fitsCard({ ...c, picks: [6] }, c)).toBe(false)
})
