import { MemoryRouter } from 'react-router-dom'
import { fireEvent, render, screen } from '@testing-library/react'
import { sampleStudy } from '../../test/studyFixtures'
import { LearningPath, PathTopic } from './LearningPath'

const data = sampleStudy({
  path: {
    next: 'flow',
    reason: '从基础开始',
    order: ['flow', 'E2-a'],
    items: [
      {
        id: 'flow',
        area: 'K1',
        name: '起步',
        phase: '基础课',
        kind: 'learn',
        done: false,
      },
      {
        id: 'E2-a',
        area: 'E2',
        name: '订单建模',
        phase: '基础课',
        kind: 'paragraph',
        missing: ['flow'],
        done: false,
      },
    ],
  },
})

it('可检索并手动选择课程，未学的前置项可追溯', () => {
  const enter = vi.fn()
  render(
    <MemoryRouter>
      <LearningPath data={data} busy={false} send={vi.fn()} enter={enter} />
    </MemoryRouter>,
  )
  fireEvent.change(screen.getByLabelText('查找课程或考纲编号'), {
    target: { value: 'K1' },
  })
  fireEvent.click(screen.getByRole('button', { name: '学习 起步' }))
  expect(enter).toHaveBeenCalledWith(data.lessons[0])
  fireEvent.change(screen.getByLabelText('查找课程或考纲编号'), {
    target: { value: '不存在' },
  })
  expect(screen.getByText(/未找到/)).toBeVisible()
})

it('显示缺少的前置课，仍可手动开始论文段落', () => {
  const send = vi.fn().mockResolvedValue(undefined)
  render(
    <MemoryRouter>
      <PathTopic data={data} busy={false} send={send} id="E2-a" />
    </MemoryRouter>,
  )
  expect(screen.getByRole('link', { name: '起步' })).toHaveAttribute(
    'href',
    '/?lesson=flow',
  )
  fireEvent.click(screen.getByRole('button', { name: '开始论证段落' }))
  expect(send).toHaveBeenCalledWith({
    action: 'startTopic',
    lesson: 'E2-a',
    kind: 'paragraph',
  })
})
