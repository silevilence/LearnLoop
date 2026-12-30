import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy } from '../../test/studyFixtures'
import { DailyPanel } from './DailyPanel'
const day = '2026-12-30'
it('日练空进度只推荐课程，学完即可首答', () => {
  const send = vi.fn().mockResolvedValue(undefined)
  const data = sampleStudy({
    nextLesson: 'flow',
    daily: { day, eligible: [], subjects: [] },
  })
  const { unmount } = render(
    <MemoryRouter>
      <DailyPanel busy={false} send={send} data={data} />
    </MemoryRouter>,
  )
  expect(screen.getByRole('link', { name: '先学 起步' })).toHaveAttribute(
    'href',
    '/?lesson=flow',
  )
  expect(screen.queryByText(/练习已学内容/)).toBeNull()
  unmount()
  render(
    <MemoryRouter>
      <DailyPanel
        busy={false}
        send={send}
        data={{ ...data, daily: { day, eligible: ['flow'], subjects: [] } }}
      />
    </MemoryRouter>,
  )
  fireEvent.click(screen.getByRole('button', { name: '首答 起步' }))
  expect(send).toHaveBeenCalledWith({ action: 'open', lesson: 'flow' })
})
