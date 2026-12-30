import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleStudy } from '../../test/studyFixtures'
import { WritingList, WritingPage } from './WritingPage'
import type { Writing } from '../../types/study'

it('区分案例示范和迁移题，按事件查看时序', async () => {
  const data = sampleStudy({
    topics: [
      {
        id: 'C1-a',
        kind: 'case',
        area: 'C1',
        title: '订单超卖',
        guided: true,
        needs: ['flow'],
      },
      {
        id: 'C1-b',
        kind: 'case',
        area: 'C1',
        title: '限额预约',
        guided: false,
        needs: ['flow'],
      },
    ],
  })
  const send = vi.fn().mockResolvedValue(undefined)
  const { unmount } = render(
    <MemoryRouter>
      <WritingList data={data} busy={false} send={send} />
    </MemoryRouter>,
  )
  expect(screen.getByText('限额预约')).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: '练习 订单超卖' }))
  expect(send).toHaveBeenCalledWith({
    action: 'startTopic',
    kind: 'case',
    lesson: 'C1-a',
  })
  unmount()
  const w: Writing = {
    id: 'a',
    kind: 'case',
    version: 1,
    title: '订单超卖',
    brief: '库存 1',
    items: [{ prompt: '指出问题', text: '' }],
    trace: [
      { label: 'T1', actor: '甲', fact: '读库存' },
      { label: 'T2', actor: '乙', fact: '再读取' },
    ],
  }
  render(
    <MemoryRouter>
      <WritingPage
        id="a"
        data={{ ...data, writings: [w] }}
        send={send}
        busy={false}
      />
    </MemoryRouter>,
  )
  fireEvent.click(screen.getByRole('button', { name: /T2.*乙/ }))
  expect(screen.getByText('再读取')).toBeVisible()
  expect(screen.queryByText('评分点')).toBeNull()
})
