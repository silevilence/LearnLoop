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

it('在反馈环逐步查看记录，末端返回测量', () => {
  const w: Writing = {
    id: 's',
    kind: 'case',
    title: '反馈',
    target: 'C6',
    version: 1,
    brief: '查看',
    items: [],
    trace: ['测量', '通信', '决策', '执行', '反馈'].map((actor, i) => ({
      label: i + ' ms',
      actor,
      fact: '事件' + i,
    })),
  }
  render(
    <MemoryRouter>
      <WritingPage
        id="s"
        data={sampleStudy({ writings: [w] })}
        busy={false}
        send={vi.fn()}
      />
    </MemoryRouter>,
  )
  expect(screen.getByRole('group', { name: '反馈环仿真' })).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: /4 ms.*反馈/ }))
  fireEvent.click(screen.getByRole('button', { name: '回到测量' }))
  expect(screen.getByRole('button', { name: /0 ms.*测量/ })).toHaveAttribute(
    'aria-pressed',
    'true',
  )
})

it('选择论文方向并开始限时全文', async () => {
  const { EssayList } = await import('./EssayList')
  const data = sampleStudy({
    topics: [
      {
        id: 'E1-a',
        kind: 'essay',
        area: 'E1',
        title: '需求变化下的范围决策',
        guided: true,
        needs: [],
      },
    ],
  })
  const send = vi.fn().mockResolvedValue(undefined)
  render(
    <MemoryRouter>
      <EssayList data={data} busy={false} send={send} />
    </MemoryRouter>,
  )
  fireEvent.change(screen.getByLabelText('专项写作方式'), {
    target: { value: 'essay' },
  })
  fireEvent.change(screen.getByLabelText('专项限时（分钟）'), {
    target: { value: '80' },
  })
  fireEvent.click(
    screen.getByRole('button', { name: '练习 需求变化下的范围决策' }),
  )
  expect(send).toHaveBeenCalledWith({
    action: 'startTopic',
    kind: 'essay',
    lesson: 'E1-a',
    minutes: 80,
  })
})
