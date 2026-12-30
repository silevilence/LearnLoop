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

it('确认含评分点的主观题，展示已停用题目的原因', async () => {
  const row = {
    kind: 'case',
    lesson: 'db',
    title: '数据库',
    prompt: '流程诊断',
    max: 5,
    items: [
      {
        prompt: '指出保证',
        points: [{ name: '原子性', reference: '整体回滚', score: 5 }],
      },
    ],
  }
  const send = vi.fn().mockResolvedValue({ preview: [row] })
  const data = {
    ...sampleStudy(),
    library: [
      {
        id: 'one',
        lesson: 'db',
        kind: 'case' as const,
        title: '旧题',
        source: '自编',
        retired: '缺少图表',
      },
    ],
  }
  render(
    <MemoryRouter>
      <ImportPage data={data} send={send} busy={false} />
    </MemoryRouter>,
  )
  expect(screen.getByText(/已停用.*缺少图表/)).toBeInTheDocument()
  fireEvent.change(screen.getByLabelText('或粘贴题库 JSON'), {
    target: { value: JSON.stringify([row]) },
  })
  fireEvent.click(screen.getByText('检查并预览'))
  expect(await screen.findByText(/原子性.*5 分.*整体回滚/)).toBeInTheDocument()
  await act(async () => {
    fireEvent.click(screen.getByText('确认导入 1 道合格题'))
  })
  expect(send).toHaveBeenLastCalledWith(
    { action: 'importBank', bank: [row], confirmed: true },
    expect.any(String),
  )
})
