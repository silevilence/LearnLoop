import { fireEvent, render, screen } from '@testing-library/react'
import { WeightedLab } from './WeightedLab'
it('调整路段后最短路线变化，等长方案并列，复位恢复', () => {
  render(<WeightedLab kind="route" params={[2, 7, 6, 3, 2, 1]} />)
  expect(screen.getByText('最短 8 公里')).toBeVisible()
  fireEvent.change(screen.getByLabelText('调整路段'), {
    target: { value: '5' },
  })
  fireEvent.change(screen.getByRole('slider'), { target: { value: '4' } })
  expect(screen.getByText('最短 11 公里')).toBeVisible()
  expect(screen.getByText('3 条路线并列最短')).toBeVisible()
  fireEvent.click(screen.getByText('复位'))
  expect(screen.getByText('最短 8 公里')).toBeVisible()
})

it('比较所有连通方案，调低联络线成本后更新最优解', () => {
  render(<WeightedLab kind="tree" params={[1, 2, 3, 5, 4, 6]} />)
  expect(screen.getByText('最低 10 万元')).toBeVisible()
  fireEvent.change(screen.getByRole('slider'), { target: { value: '1' } })
  expect(screen.getByText('最低 8 万元')).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: /SA、AM、SB、MT/ }))
  expect(screen.getByText(/多花 2 万元/)).toBeVisible()
})
