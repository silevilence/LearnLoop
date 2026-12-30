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
