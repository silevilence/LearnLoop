import { fireEvent, render, screen } from '@testing-library/react'
import { FlowLab } from './FlowLab'
it('在共用出口与两条支路之间切换瓶颈并复位', () => {
  const save = vi.fn()
  render(<FlowLab params={[6, 4, 3, 5, 9]} onSave={save} />)
  const slider = screen.getByRole('slider')
  expect(screen.getByText('两条支路受限')).toBeVisible()
  for (const [cap, answer, label] of [
    [6, 6, '共用出口受限'],
    [7, 7, '支路与出口同时受限'],
    [9, 7, '两条支路受限'],
  ] as const) {
    fireEvent.change(slider, { target: { value: String(cap) } })
    expect(screen.getByText(label)).toBeVisible()
    expect(screen.getByText('每分钟最多 ' + answer + ' 箱')).toBeVisible()
  }
  fireEvent.click(screen.getByText('文字模式'))
  expect(screen.getByText(/S → A → M/)).toBeVisible()
  fireEvent.change(slider, { target: { value: '1' } })
  fireEvent.click(screen.getByText('复位'))
  expect(slider).toHaveValue('9')
  fireEvent.click(screen.getByText('保存实验位置'))
  expect(save).toHaveBeenCalledWith([6, 4, 3, 5, 9])
})
