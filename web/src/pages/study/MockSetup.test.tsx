import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy } from '../../test/studyFixtures'
import { ExamPage } from './ExamPage'
import { rules } from '../../test/mockSitting'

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

it('未确认前不开始计时，确认后发送所选卷和规则版本', () => {
  const data = sampleStudy({
    simulation: {
      mode: 'strict',
      batches: [rules],
      rules,
      shortSeen: false,
      papers: [
        { code: 'A', name: '甲卷', version: '1', seen: false, ready: true },
      ],
    },
  })
  const send = vi.fn().mockResolvedValue(data)
  render(
    <MemoryRouter>
      <ExamPage data={data} busy={false} send={send} />
    </MemoryRouter>,
  )
  fireEvent.click(screen.getByRole('button', { name: '开始甲卷' }))
  expect(send).not.toHaveBeenCalled()
  fireEvent.click(screen.getByRole('button', { name: '确认开考' }))
  expect(send).toHaveBeenCalledWith({
    action: 'beginMock',
    kind: 'strict',
    item: 'A',
    version: 'v1',
    confirmed: true,
  })
})
