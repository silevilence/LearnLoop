import { render, screen, fireEvent } from '@testing-library/react'
import { DataFlow } from './DataFlow'
it('定位缺口与原句，填入错误的数据流后可以重选', () => {
  render(
    <DataFlow
      context={{
        from: '客户',
        process: '审单',
        to: '库房',
        input: '订单',
        output: '备货单',
        blank: 'out',
      }}
      options={['订单', '备货单']}
    />,
  )
  fireEvent.click(screen.getByRole('button', { name: '检查输出' }))
  expect(screen.getByText('审单向库房发出备货单。').tagName).toBe('MARK')
  fireEvent.click(screen.getByText('订单', { selector: 'button' }))
  expect(screen.getByText(/再核对/)).toBeVisible()
  fireEvent.click(screen.getByText('备货单', { selector: 'button' }))
  expect(screen.getByText(/与需求一致/)).toBeVisible()
})
