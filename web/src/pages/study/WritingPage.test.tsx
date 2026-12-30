import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { WritingPage } from './WritingPage'
import { sampleStudy } from './fixtures'
import type { Writing } from '../../api/study'

const draft: Writing = {
  id: 'w',
  kind: 'case',
  version: 1,
  title: '配送',
  brief: '题干',
  items: [{ prompt: '方案', text: '' }],
}
it('提交前不出现参考点，保存时携带所有文本', async () => {
  const send = vi.fn()
  render(
    <MemoryRouter>
      <WritingPage
        id="w"
        busy={false}
        send={send}
        data={sampleStudy({ writings: [draft] })}
      />
    </MemoryRouter>,
  )
  expect(screen.queryByText('待核对')).not.toBeInTheDocument()
  expect(screen.getByText('提交并核对')).toBeDisabled()
  fireEvent.change(screen.getByRole('textbox'), {
    target: { value: '扩宽一段' },
  })
  fireEvent.click(screen.getByText('保存草稿'))
  expect(send).toHaveBeenCalledWith(
    { action: 'saveWriting', attempt: 'w', texts: ['扩宽一段'] },
    expect.any(String),
  )
})
it('逐项自评后只针对漏点创建复练', () => {
  const w: Writing = {
    ...draft,
    submitted: '2026-12-30',
    items: [
      {
        prompt: '方案',
        text: '完成',
        points: [
          { id: 'p1', name: '计算', reference: '依据' },
          { id: 'p2', name: '另一种方案', reference: '换一段', mark: 'missed' },
        ],
      },
    ],
  }
  const send = vi.fn()
  render(
    <MemoryRouter>
      <WritingPage
        id="w"
        busy={false}
        send={send}
        data={sampleStudy({ writings: [w] })}
      />
    </MemoryRouter>,
  )
  expect(screen.getAllByText('待核对').length).toBeGreaterThan(0)
  fireEvent.click(screen.getByText('单独复练'))
  expect(send).toHaveBeenCalledWith(
    { action: 'rewrite', attempt: 'w', point: 'p2' },
    expect.any(String),
  )
})
