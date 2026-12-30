import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy, sampleAnswer } from '../../test/studyFixtures'
import { DailyReport } from './DailyReport'
const day = sampleAnswer.date
it('分开首次错误、订正、提示和待评，忽略同一答卷重复行', () => {
  const send = vi.fn().mockResolvedValue(undefined)
  const wrong = { ...sampleAnswer, correct: false, choice: 1 }
  const data = sampleStudy({
    reviews: {
      flow: { due: '2026-12-31', last: 'q', streak: 0, needsVariant: false },
    },
    history: [
      { ...sampleAnswer, id: 'c', originalId: 'a', mode: 'correction' },
      { ...sampleAnswer, id: 'h', hinted: true },
      wrong,
      wrong,
      { ...sampleAnswer, id: 'z', date: '2026-12-29' },
    ],
    writings: [
      {
        kind: 'essay',
        title: '论证',
        id: 'w',
        version: 1,
        brief: '情境',
        submitted: day,
        items: [
          {
            prompt: '论',
            text: '稿',
            points: [{ id: 'p', name: '验证', reference: 'a' }],
          },
        ],
      },
    ],
  })
  render(
    <MemoryRouter>
      <DailyReport day={day} data={data} send={send} busy={false} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/独立新题答对 0 \/ 1/)).toBeVisible()
  expect(screen.getByRole('link', { name: /首答错误/ })).toHaveAttribute(
    'href',
    '/?answer=a',
  )
  expect(screen.getByRole('link', { name: /订正答对/ })).toHaveAttribute(
    'href',
    '/?answer=c',
  )
  expect(screen.getByText(/提示后答对/)).toBeVisible()
  expect(screen.getByRole('link', { name: /待自评/ })).toHaveAttribute(
    'href',
    '/?writing=w',
  )
  expect(screen.getByRole('link', { name: /2026-12-31/ })).toHaveAttribute(
    'href',
    '/?review=flow',
  )
  fireEvent.click(screen.getByText('再订正'))
  expect(send).toHaveBeenCalledWith({ action: 'correct', attempt: 'a' })
})
it('没有当日样本时保留空态', () => {
  render(
    <MemoryRouter>
      <DailyReport day={day} data={sampleStudy()} busy={false} send={vi.fn()} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/这天没有已交/)).toBeVisible()
})
