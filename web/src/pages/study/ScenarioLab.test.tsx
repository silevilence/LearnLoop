import { render, screen, fireEvent } from '@testing-library/react'
import type { Lab } from '../../types/analyst'
import { ScenarioLab } from './ScenarioLab'
const lab: Lab = {
  mode: 'map',
  instruction: '切换检测点',
  columns: ['输入', '输出'],
  frames: [
    {
      label: '正常',
      cells: ['甲', '乙'],
      result: '数据齐全',
      note: '可交付',
      focus: 1,
    },
    {
      label: '故障',
      cells: ['甲', '空'],
      result: '缺输出',
      note: '定位到出口',
      focus: 2,
    },
  ],
}
it('切换图文保持相同结果，并复位、保存、续做', () => {
  const save = vi.fn()
  const { unmount } = render(<ScenarioLab lab={lab} busy={false} save={save} />)
  fireEvent.click(screen.getByRole('button', { name: '故障' }))
  expect(screen.getByText('缺输出')).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: '文字模式' }))
  expect(screen.getByText('缺输出')).toBeVisible()
  expect(screen.getByText(/输出.*空/, { selector: 'li' })).toBeVisible()
  fireEvent.click(screen.getByText('保存实验位置'))
  expect(save).toHaveBeenCalledWith([2])
  fireEvent.click(screen.getByText('复位'))
  expect(screen.getByText('数据齐全')).toBeVisible()
  unmount()
  render(<ScenarioLab lab={lab} busy={false} saved={[2]} save={save} />)
  expect(screen.getByText('缺输出')).toBeVisible()
})
it('用键盘可操作的按钮调换流程次序并核对', () => {
  const save = vi.fn()
  render(
    <ScenarioLab lab={{ ...lab, mode: 'order' }} busy={false} save={save} />,
  )
  fireEvent.click(screen.getByText('检查顺序'))
  expect(screen.getByText(/第 1 步/)).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: '上移 输入' }))
  fireEvent.click(screen.getByText('检查顺序'))
  expect(screen.getByText(/顺序正确/)).toBeVisible()
  fireEvent.click(screen.getByText('保存实验位置'))
  expect(save).toHaveBeenCalledWith([1, 1, 2])
})
