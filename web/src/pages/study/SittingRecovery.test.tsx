import { act, render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { sampleCases, sampleSitting } from '../../test/mockSitting'
import { SittingPage } from './SittingPage'

beforeEach(() => {
  sessionStorage.clear()
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})
it('断网后继续计时，同一标签页保留本地未同步稿，恢复网络后重试一次', async () => {
  const props = sampleCases()
  const send = vi.fn().mockResolvedValue(undefined)
  const mount = () =>
    render(
      <MemoryRouter>
        <SittingPage {...props} send={send} />
      </MemoryRouter>,
    )
  const first = mount()
  fireEvent(window, new Event('offline'))
  expect(screen.getByText(/离线.*计时继续/)).toBeVisible()
  fireEvent.change(screen.getAllByRole('textbox')[0], {
    target: { value: '草稿未传' },
  })
  await act(() => vi.advanceTimersByTimeAsync(1500))
  expect(screen.getByRole('timer')).toHaveTextContent('149 分')
  expect(screen.getByText(/未同步，请手动保存/)).toBeVisible()
  first.unmount()
  mount()
  expect(screen.getByDisplayValue('草稿未传')).toBeVisible()
  await act(() => vi.advanceTimersByTimeAsync(1000))
  const before = send.mock.calls.length
  await act(async () => {
    fireEvent(window, new Event('online'))
  })
  expect(send).toHaveBeenCalledTimes(before + 1)
  expect(send).toHaveBeenLastCalledWith(
    expect.objectContaining({ action: 'saveMock' }),
  )
})
it('展示服务端保存位置，旧窗口草稿不能覆盖更新', () => {
  const props = sampleSitting({ savedAt: 1000 })
  const draft = props.active.draft!
  sessionStorage.setItem(
    'study-draft-answer-mock-a-knowledge',
    JSON.stringify({
      base: JSON.stringify({ ...draft, cursor: 1 }),
      value: { ...draft, cursor: 1 },
    }),
  )
  draft.cursor = 2
  render(
    <MemoryRouter>
      <SittingPage {...props} send={vi.fn()} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/服务端已保存到第 2 题/)).toBeVisible()
  expect(screen.getByText('英文材料')).toBeVisible()
})
it('损坏的本机副本不妨碍恢复答题卡', () => {
  sessionStorage.setItem('study-draft-answer-mock-a-knowledge', '{')
  render(
    <MemoryRouter>
      <SittingPage {...sampleSitting()} send={vi.fn()} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/首题/)).toBeVisible()
})
it('时间到后禁用编辑并允许重复查询交卷结果', async () => {
  const send = vi.fn()
  render(
    <MemoryRouter>
      <SittingPage {...sampleSitting({ deadline: 2000 })} send={send} />
    </MemoryRouter>,
  )
  await act(() => vi.advanceTimersByTimeAsync(1200))
  expect(screen.queryByRole('radio')).toBeNull()
  expect(send).toHaveBeenCalledWith({ action: 'collect' })
  fireEvent.click(screen.getByRole('button', { name: /时间已到/ }))
  expect(send).toHaveBeenCalledTimes(2)
})
