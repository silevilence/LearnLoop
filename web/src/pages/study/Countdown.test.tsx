import {
  act,
  fireEvent,
  render,
  screen,
  renderHook,
} from '@testing-library/react'
import { Countdown } from './Countdown'
import { sampleStudy } from '../../test/studyFixtures'
import { useTimedSave } from '../../hooks/useTimedSave'

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})
it('按服务端剩余时间到期，交卷失败能手动重试', async () => {
  const send = vi.fn()
  render(
    <Countdown
      data={sampleStudy({ serverNow: 10000 })}
      deadline={12000}
      busy={false}
      send={send}
    />,
  )
  expect(screen.getByRole('timer')).toHaveTextContent('02 秒')
  await act(() => vi.advanceTimersByTimeAsync(3000))
  expect(send).toHaveBeenCalledTimes(1)
  fireEvent.click(screen.getByText(/时间已到/))
  expect(send).toHaveBeenCalledWith({ action: 'collect' })
  expect(send).toHaveBeenCalledTimes(2)
})
it('同步失败停下并提示，不丢弃编辑文本', async () => {
  const save = vi.fn().mockResolvedValue(undefined)
  const { result } = renderHook(() => useTimedSave(true, false, 'hello', save))
  await act(() => vi.advanceTimersByTimeAsync(8000))
  expect(result.current).toContain('未同步')
  expect(save).toHaveBeenCalledTimes(1)
})
