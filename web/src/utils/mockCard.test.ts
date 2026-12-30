import { sampleCases, sampleSitting, rules } from '../test/mockSitting'
import { blanks, selectionWarning } from './mockCard'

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
