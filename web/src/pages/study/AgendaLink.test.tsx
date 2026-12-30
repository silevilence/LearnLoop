import { MemoryRouter, Routes, Route } from 'react-router-dom'
import { fireEvent, render, screen } from '@testing-library/react'
import { sampleStudy } from '../../test/studyFixtures'
import { studyApi } from '../../api/study'
import { PathTopic } from './LearningPath'
import { StudyToday } from './StudyToday'

afterEach(() => {
  vi.restoreAllMocks()
})

it.each([
  {
    id: 'C1-a',
    item: 'case:C1-a:1',
    name: '订单边界 · 第 1 问',
    minutes: 5,
    kind: 'case' as const,
  },
  {
    id: 'E2-a',
    item: 'essay:E2-a:0',
    name: '订单建模 · 限时全文',
    minutes: 120,
    kind: 'paragraph' as const,
  },
])(
  '看板保留 $item 的练习阶段，确认后才开始',
  async ({ id, item, name, minutes, kind }) => {
    const send = vi.fn().mockResolvedValue(undefined)
    const step = { item, lesson: id, name, kind: 'topic' as const, minutes }
    vi.spyOn(studyApi, 'today').mockResolvedValue([
      { ...step, taskId: 't', title: '备考', mode: 'topic', count: 0 },
    ])
    const data = sampleStudy({
      path: {
        next: id,
        order: [id],
        reason: '跟做',
        items: [
          {
            id,
            name: '项目任务',
            area: '案例与论文',
            phase: '应用',
            done: false,
            kind,
          },
        ],
      },
      agenda: {
        steps: [step],
        rest: false,
        spent: 0,
        planned: minutes,
        deferred: 0,
        extraMinutes: 0,
      },
    })
    render(
      <MemoryRouter>
        <Routes>
          <Route path="/" element={<StudyToday />} />
          <Route
            path="/tasks/t/study"
            element={<PathTopic data={data} id={id} send={send} busy={false} />}
          />
        </Routes>
      </MemoryRouter>,
    )
    fireEvent.click(await screen.findByRole('link', { name: '项目练习' }))
    expect(send).not.toHaveBeenCalled()
    expect(screen.getByText(name)).toBeVisible()
    fireEvent.click(
      screen.getByRole('button', {
        name: minutes >= 120 ? '开始计时' : '开始练习',
      }),
    )
    expect(send).toHaveBeenCalledWith({ action: 'openStep', item })
  },
)

it('过期的计划不自动改为另一种练习', () => {
  const data = sampleStudy({
    path: {
      next: 'C1-a',
      order: ['C1-a'],
      reason: '跟做',
      items: [
        {
          id: 'C1-a',
          name: '订单',
          area: 'C1',
          phase: '应用',
          done: false,
          kind: 'case',
        },
      ],
    },
  })
  render(
    <MemoryRouter initialEntries={['/?topic=C1-a&step=case%3AC1-a%3A1']}>
      <PathTopic data={data} id="C1-a" send={vi.fn()} busy={false} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/今日安排已更新/)).toBeVisible()
  expect(screen.queryByRole('button', { name: '开始案例' })).toBeNull()
})
