import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import type { StudyActions } from './useStudy'
import type { Answer } from '../../types/study'
import { Experiment } from './Experiment'

function mistake(a: Answer) {
  return a.choice >= 0 && !a.correct && !a.hinted && a.mode !== 'correction'
}

export function Mistakes({ data }: StudyActions) {
  const [params, setParams] = useSearchParams()
  const filter = params.get('mistakes') || 'all'
  const groups = new Map<string, Answer[]>()
  for (const a of data.history) {
    if (!mistake(a) || (filter !== 'all' && filter !== a.lesson)) continue
    const key = [a.lesson, a.version, a.question.id].join('/')
    const list = groups.get(key) || []
    list.push(a)
    groups.set(key, list)
  }
  return (
    <>
      <section className="c-panel p-study__intro">
        <h1>错题本</h1>
        <label>
          选择考点{' '}
          <select
            value={filter}
            onChange={(e) => setParams({ mistakes: e.target.value })}
          >
            <option value="all">全部考点</option>
            {data.lessons.map((l) => (
              <option key={l.id} value={l.id}>
                {l.title}
              </option>
            ))}
          </select>
        </label>
        <p>共 {groups.size} 道错题，订正后仍可查看原答。</p>
      </section>
      {!groups.size && (
        <EmptyState
          title="这里还没有错题"
          message="独立答错的题会保存在这里。"
        />
      )}
      {Array.from(groups, ([key, rows]) => {
        const a = rows[0]
        const link = (id: string) =>
          '?' + new URLSearchParams({ mistakes: filter, answer: id })
        return (
          <section key={key} className="c-panel p-study__stack">
            <small>
              {data.lessons.find((l) => l.id === a.lesson)?.title} · 错过{' '}
              {rows.length} 次
            </small>
            <h2>
              <Link className="p-study__link" to={link(a.id)}>
                {a.question.prompt}
              </Link>
            </h2>
            <p>{a.question.feedback[a.choice] ?? '未作答'}</p>
            {data.notes?.[a.id] && <p>我的备注 · {data.notes[a.id]}</p>}
            <div className="p-study__actions">
              {rows.map((r) => (
                <Link key={r.id} className="c-button" to={link(r.id)}>
                  {r.date} ·{' '}
                  {r.choice < 0
                    ? '未作答'
                    : '选了 ' + r.question.options[r.choice]}
                </Link>
              ))}
            </div>
          </section>
        )
      })}
    </>
  )
}
export function Revisit({
  answer: a,
  data,
  busy,
  send,
}: StudyActions & { answer: Answer }) {
  const [params, setParams] = useSearchParams()
  const [note, setNote] = useState(data.notes?.[a.id] || '')
  const [lab, setLab] = useState(false)
  const filter = params.get('mistakes') || 'all'
  const q = a.question
  if (!mistake(a))
    return a.mode === 'correction' ? (
      <p>
        本次订正不覆盖原答。
        <Link className="p-study__link" to={'?mistakes=' + filter}>
          返回错题本
        </Link>
      </p>
    ) : null
  async function correct() {
    const result = await send({ action: 'correct', attempt: a.id })
    if (result?.open) setParams({ answer: result.open.id, mistakes: filter })
  }
  return (
    <>
      <div className="p-study__actions">
        {(q.params || q.dfd) && (
          <Button onClick={() => setLab(!lab)}>
            {lab ? '收起实验' : '回到原图'}
          </Button>
        )}
        {!data.open && (
          <Button
            variant="primary"
            disabled={busy}
            onClick={() => void correct()}
          >
            做一道订正题
          </Button>
        )}
        <Link to={'?mistakes=' + filter} className="p-study__link">
          返回错题本
        </Link>
      </div>
      {lab && (q.params || q.dfd) && (
        <Experiment kind={a.kind} question={q} focus={q.focus[a.choice]} />
      )}
      <label>
        我的错因
        <textarea
          rows={2}
          maxLength={500}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          placeholder="哪一步想错了？"
        />
      </label>
      <div>
        <Button
          loading={busy}
          onClick={() =>
            void send({ action: 'note', attempt: a.id, note }, '已保存错因')
          }
        >
          保存错因
        </Button>
      </div>
    </>
  )
}
