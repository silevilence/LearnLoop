import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy } from '../../test/studyFixtures'
import { ExamPage } from './ExamPage'
import type { ExamRules } from '../../types/simulation'

export const rules: ExamRules = {
  version: 'v1',
  batch: '湖南',
  joint: 240,
  earliest: 120,
  lock: 150,
  caseSubmit: 180,
  essay: 120,
  max: 75,
  line: 45,
  timingSource: 'https://gxt.hunan.gov.cn/',
  policySource: 'https://rsj.beijing.gov.cn/',
  scoreSource: 'https://gxt.hunan.gov.cn/',
  format: {
    status: '练习预设',
    source: 'https://www.educity.cn/',
    questions: 75,
    perChoice: 1,
    order: '综合、案例、论文',
    cases: 5,
    requiredCase: 1,
    choose: 2,
    perCase: 25,
    essays: 4,
    wordsMin: 2000,
    wordsMax: 3000,
  },
}
it('批次与练习预设分开展示且可切换短练', () => {
  const send = vi.fn()
  const data = sampleStudy({
    simulation: { batches: [rules], mode: 'strict', rules, shortSeen: true },
  })
  render(
    <MemoryRouter>
      <ExamPage data={data} busy={false} send={send} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/建议预留.*240.*120/)).toBeVisible()
  expect(screen.getByText(/练习预设/)).toBeVisible()
  expect(screen.getByRole('link', { name: '计时通知' })).toHaveAttribute(
    'href',
    rules.timingSource,
  )
  fireEvent.click(screen.getByRole('button', { name: /短练/ }))
  expect(send).toHaveBeenCalledWith({
    action: 'mockRules',
    kind: 'short',
    version: 'v1',
  })
})

it('显示同源重做提示与未接触试卷', () => {
  const data = sampleStudy({
    simulation: {
      mode: 'strict',
      batches: [rules],
      rules,
      shortSeen: false,
      papers: [
        { code: 'B', name: '乙卷', version: '1', seen: false, ready: true },
        {
          code: 'A',
          name: '甲卷',
          version: '1',
          seen: true,
          reason: '接触过同源材料',
          ready: true,
        },
      ],
    },
  })
  render(
    <MemoryRouter>
      <ExamPage data={data} busy={false} send={vi.fn()} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/优先推荐.*未见过/)).toBeVisible()
  expect(screen.getByText(/重做.*同源材料/)).toBeVisible()
})
