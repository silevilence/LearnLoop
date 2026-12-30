import { screen, render, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy } from '../../test/studyFixtures'
import { Coverage } from './Coverage'

it('公开范围、已供课程、学习记录和待评分别计算', async () => {
  const targets = Array.from({ length: 10 }, (_, i) => ({
    id: i === 0 ? 'flow' : 't' + i,
    area: 'K1',
    ref: String(i + 1),
    goal: '目标 ' + (i + 1),
    textbook: '1',
  }))
  const data = sampleStudy({
    scope: {
      targets,
      areas: [{ id: 'K1', name: '计算机', subject: 'knowledge' }],
      sources: {},
      version: 'public',
      pending: {},
    },
    coverage: targets.map(({ id }, i) => ({
      id,
      aligned: true,
      verified: false,
      learnable: i < 6,
      practice: i < 5,
      studied: i < 4,
      passed: i < 3,
      pending: i === 0 ? 1 : 0,
      questions: ['A', 'B'],
    })),
  })
  render(
    <MemoryRouter>
      <Coverage data={data} />
    </MemoryRouter>,
  )
  expect(screen.getByText('可学 6 / 10')).toBeInTheDocument()
  expect(screen.getByText('已学 4 / 10')).toBeInTheDocument()
  expect(screen.getByText('正式核页 0 / 10')).toBeInTheDocument()
  fireEvent.click(screen.getByText('查看每个目标'))
  fireEvent.click(await screen.findByText(/1 · 目标 1$/))
  expect(await screen.findByRole('link', { name: '起步' })).toHaveAttribute(
    'href',
    '/?lesson=flow',
  )
  expect(screen.getByText(/题号 A、B/)).toBeVisible()
})
