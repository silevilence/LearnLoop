import { selectionWarning } from '../../utils/mockCard'
import { useState } from 'react'
import { Button } from '../../components/ui/Button'
import type { ExamRules, MockDraft, MockPrompt } from '../../types/simulation'

type Edit = (patch: Partial<MockDraft>) => void
type CardProps = { card: MockDraft; edit: Edit }
export function CasePicks({
  card,
  edit,
  format: f,
}: CardProps & { format: ExamRules['format'] }) {
  const [error, setError] = useState('')
  const p = card.picks ?? []
  const problem = selectionWarning(card, f)
  function toggle(n: number) {
    const next = p.includes(n)
      ? p.filter((i) => i !== n)
      : [...p, n].sort((a, b) => a - b)
    const opt = next.filter((i) => i !== f.requiredCase)
    if (opt.length > f.choose) {
      setError(
        '第 ' +
          opt.join('、') +
          ' 题中只能选 ' +
          f.choose +
          ' 题，请先取消一题。',
      )
      return
    }
    setError('')
    edit({ picks: next.length ? next : undefined })
  }
  return (
    <fieldset className="p-study__options">
      <legend>
        计分题目 · 第 {f.requiredCase} 题必答，其余选 {f.choose}{' '}
        题。切换保留草稿。
      </legend>
      {card.flags.map((_, i) => (
        <label key={i}>
          <input
            type="checkbox"
            checked={p.includes(i + 1)}
            onChange={() => toggle(i + 1)}
          />
          第 {i + 1} 题{i + 1 === f.requiredCase ? '（必答）' : ''}
        </label>
      ))}
      {error && <p role="alert">{error}</p>}
      {problem && <p role="status">{problem}</p>}
    </fieldset>
  )
}
export function MockQuestion({
  item,
  card,
  edit,
}: CardProps & { item: MockPrompt }) {
  const i = card.cursor - 1
  return (
    <>
      <h2 tabIndex={-1} id="exam-question">
        第 {card.cursor} 题 · {item.title || item.prompt}
      </h2>
      {item.material && (
        <div className="p-study__figure p-study__stack">
          <p>{item.material}</p>
          {item.trace?.map((row, j) => (
            <p key={j}>
              {row.label} · {row.actor} · {row.fact}
            </p>
          ))}
        </div>
      )}
      {item.options && (
        <fieldset className="p-study__options p-study__mock-options">
          <legend>选择一个答案</legend>
          {item.options.map((opt, j) => (
            <label key={j}>
              <input
                type="radio"
                name={'choice-' + i}
                checked={card.choices?.[i] === j}
                onChange={() =>
                  edit({
                    choices: card.choices?.map((n, k) => (k === i ? j : n)),
                  })
                }
              />
              {String.fromCharCode(65 + j)}. {opt}
            </label>
          ))}
        </fieldset>
      )}
      {item.parts?.map((part, j) => (
        <label className="p-study__stack" key={j}>
          <p>
            小问 {j + 1} · {part}
          </p>
          <textarea
            rows={4}
            maxLength={16000}
            value={card.texts?.[i][j] ?? ''}
            onChange={(e) =>
              edit({
                texts: card.texts?.map((row, k) =>
                  k === i
                    ? row.map((v, a) => (a === j ? e.target.value : v))
                    : row,
                ),
              })
            }
          />
        </label>
      ))}
    </>
  )
}
export function NavigationCard({ card, edit }: CardProps) {
  const { flags, cursor } = card
  function jump(n: number) {
    edit({ cursor: n })
    document.getElementById('exam-question')?.focus()
  }
  return (
    <>
      <div className="p-study__actions">
        <Button disabled={cursor <= 1} onClick={() => jump(cursor - 1)}>
          上一题
        </Button>
        <Button
          aria-pressed={flags[cursor - 1]}
          onClick={() =>
            edit({ flags: flags.map((v, j) => (j === cursor - 1 ? !v : v)) })
          }
        >
          {flags[cursor - 1] ? '取消标记' : '标记回看'}
        </Button>
        <Button
          disabled={cursor >= flags.length}
          onClick={() => jump(cursor + 1)}
        >
          下一题
        </Button>
      </div>
      <div className="p-study__stack">
        <strong>
          答题卡 · {cursor} / {flags.length}
        </strong>
        <small>✓ 已答 · ★ 回看 · {card.texts ? '○ 未选题' : ''}</small>
        <div role="group" aria-label="答题卡" className="p-study__mock-grid">
          {flags.map((flag, i) => {
            const done = card.choices
              ? card.choices[i] >= 0
              : card.texts?.[i].every((x) => x.trim())
            const off = card.texts && !card.picks?.includes(i + 1)
            const label =
              '第 ' +
              (i + 1) +
              ' 题 · ' +
              (off ? '未选题' : done ? '已答' : '未答') +
              (flag ? ' · 回看' : '')
            return (
              <button
                key={i}
                type="button"
                aria-label={label}
                aria-current={cursor === i + 1 ? 'step' : undefined}
                className={done && !off ? 'is-done' : undefined}
                onClick={() => jump(i + 1)}
              >
                {i + 1}
                {off ? '○' : done ? '✓' : ''}
                {flag ? '★' : ''}
              </button>
            )
          })}
        </div>
      </div>
    </>
  )
}
