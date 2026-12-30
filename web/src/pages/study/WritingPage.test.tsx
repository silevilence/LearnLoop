import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { WritingPage } from './WritingPage'
import { sampleStudy } from '../../test/studyFixtures'
import type { Writing } from '../../types/study'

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

it('可以对照两稿文字和自评', () => {
  const v1: Writing = {
    ...draft,
    id: 'old',
    kind: 'outline',
    submitted: '2026-12-29',
    items: [
      {
        prompt: '效果',
        text: '效果很好',
        points: [
          { id: 'proof', name: '验证', reference: '依据', mark: 'missed' },
        ],
      },
    ],
  }
  const v2: Writing = {
    ...v1,
    id: 'new',
    parent: 'old',
    version: 2,
    items: [
      {
        prompt: '效果',
        text: '日志支持',
        points: [{ id: 'proof', name: '验证', reference: '依据', mark: 'met' }],
      },
    ],
  }
  render(
    <MemoryRouter>
      <WritingPage
        id="new"
        busy={false}
        send={vi.fn()}
        data={sampleStudy({ writings: [v2, v1] })}
      />
    </MemoryRouter>,
  )
  expect(screen.getByText('效果很好')).toBeVisible()
  expect(screen.getByText('验证 · 遗漏')).toBeVisible()
  expect(screen.getByText('验证 · 已满足')).toBeVisible()
})

it('论文未保存的输入可在原标签页恢复，不能自动顶替别处保存的新内容', () => {
  function show(text: string) {
    const w: Writing = {
      ...draft,
      id: 'restore',
      kind: 'essay',
      items: [{ prompt: '正文', text }],
    }
    return render(
      <MemoryRouter>
        <WritingPage
          data={sampleStudy({ writings: [w] })}
          busy={false}
          send={vi.fn()}
          id={w.id}
        />
      </MemoryRouter>,
    )
  }
  const a = show('初稿')
  fireEvent.change(screen.getByRole('textbox'), { target: { value: '修改中' } })
  a.unmount()
  const restored = show('初稿')
  expect(screen.getByRole('textbox')).toHaveValue('修改中')
  restored.unmount()
  show('已在另一设备修改')
  expect(screen.getByRole('textbox')).toHaveValue('已在另一设备修改')
})
