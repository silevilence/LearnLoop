import { render, screen, fireEvent, act } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { ImportPage } from './ImportPage'
import { sampleStudy } from '../../test/studyFixtures'

it('格式错误时不调用导入，编辑后必须重新预览', async () => {
  const first = {
    lesson: 'flow',
    title: '流量',
    options: ['甲', '乙'],
    prompt: '题目',
    answer: 0,
    hint: '提示',
    source: '本人',
    location: 'body',
    explanation: '说明',
  }
  const send = vi
    .fn()
    .mockResolvedValue({ preview: [first, { ...first, problem: '重复' }] })
  render(
    <MemoryRouter>
      <ImportPage data={sampleStudy()} send={send} busy={false} />
    </MemoryRouter>,
  )
  const box = screen.getByRole('textbox')
  fireEvent.change(box, { target: { value: 'bad' } })
  fireEvent.click(screen.getByText('检查并预览'))
  expect(screen.getByRole('alert')).toHaveTextContent(/JSON/)
  expect(send).not.toHaveBeenCalled()
  fireEvent.change(box, { target: { value: JSON.stringify([first, first]) } })
  fireEvent.click(screen.getByText('检查并预览'))
  expect(await screen.findByText('跳过 · 重复')).toBeVisible()
  expect(send).toHaveBeenCalledTimes(1)
  fireEvent.change(box, { target: { value: '[]' } })
  expect(screen.queryByText(/确认导入/)).not.toBeInTheDocument()
  fireEvent.change(box, { target: { value: JSON.stringify([first, first]) } })
  fireEvent.click(screen.getByText('检查并预览'))
  const confirm = await screen.findByText('确认导入 1 道合格题')
  await act(async () => {
    fireEvent.click(confirm)
  })
  expect(send).toHaveBeenLastCalledWith(
    { action: 'importBank', bank: [first, first] },
    expect.any(String),
  )
})
