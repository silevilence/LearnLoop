import { useState } from 'react'
import type { ExamRules, MockDraft, MockPrompt } from '../../types/simulation'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'

type Props = {
  card: MockDraft
  items: MockPrompt[]
  rules: ExamRules
  edit: (patch: Partial<MockDraft>) => void
}
export function MockEssay({ card, items, rules, edit }: Props) {
  const [confirm, setConfirm] = useState(false)
  const { cursor } = card
  const picked = card.picks?.[0]
  const item = items[cursor - 1]
  const text = card.texts![cursor - 1][0]
  const chars = [...text.replace(/\s/gu, '')].length
  return (
    <>
      <label>
        浏览选题 · {items.length} 选 1
        <select
          value={cursor}
          onChange={(e) => edit({ cursor: Number(e.target.value) })}
        >
          {items.map((m, i) => (
            <option key={i} value={i + 1}>
              {i + 1}. {m.title}
            </option>
          ))}
        </select>
      </label>
      <div className="p-study__actions">
        <strong>
          {picked
            ? '交卷稿为第 ' + picked + ' 题'
            : '尚未选题，未确认的草稿不交卷'}
        </strong>
        {cursor !== picked && (
          <Button onClick={() => setConfirm(true)}>选第 {cursor} 题交卷</Button>
        )}
      </div>
      <h2 id="exam-question" tabIndex={-1}>
        第 {cursor} 题 · {item.title}
      </h2>
      <p>{item.material}</p>
      <p>{item.parts?.[0]}</p>
      <label>
        第 {cursor} 题草稿{picked === cursor ? '（交卷稿）' : ''}
        <textarea
          value={text}
          rows={18}
          maxLength={16000}
          onChange={(e) =>
            edit({
              texts: card.texts?.map((r, i) =>
                i === cursor - 1 ? [e.target.value] : r,
              ),
            })
          }
        />
      </label>
      <small>
        已写 {chars} 字（不含空白）· 练习建议 {rules.format.wordsMin} 至{' '}
        {rules.format.wordsMax} 字，仅作提醒
      </small>
      {confirm && (
        <ConfirmDialog
          actionLabel="确认选题"
          title={'将第 ' + cursor + ' 题作为交卷稿？'}
          description={
            '《' +
            item.title +
            '》。其他草稿会暂存到本场结束，最终只收选中题目。'
          }
          danger={false}
          onCancel={() => setConfirm(false)}
          onConfirm={() => {
            edit({ picks: [cursor] })
            setConfirm(false)
          }}
        />
      )}
    </>
  )
}
