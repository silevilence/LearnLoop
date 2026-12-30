import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import type { BankRow, LibraryEntry } from '../../types/study'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import type { StudyActions } from './useStudy'

const names = { choice: '单选', case: '案例', essay: '论文' }

export function BankContent({ row }: { row: BankRow }) {
  return (
    <>
      <small>
        本任务练习 · {names[row.kind ?? 'choice']}
        {row.family && ' · 同源组 ' + row.family}
      </small>
      {row.replaces && (
        <p>
          修订 {row.replaces} · {row.change}
        </p>
      )}
      {row.material && <p>{row.material}</p>}
      {row.figure && <pre>{row.figure}</pre>}
      {row.kind === 'case' || row.kind === 'essay' ? (
        <>
          <strong>评分依据 · 共 {row.max ?? 0} 分</strong>
          {row.items?.map((q, i) => (
            <div key={i}>
              <p>
                {i + 1}. {q.prompt}
              </p>
              {q.points?.map((p, j) => (
                <p key={j}>
                  {p.name} · {p.score} 分 · {p.reference}
                </p>
              ))}
            </div>
          ))}
        </>
      ) : (
        <>
          <p>{row.options?.join(' / ')}</p>
          <p>
            正确答案 ·{' '}
            {(row.answer != null && row.options?.[row.answer]) || '无效答案'}
          </p>
          <p>提示 · {row.hint}</p>
          <p>解析 · {row.explanation}</p>
        </>
      )}
    </>
  )
}

export function PrivateLibrary(actions: StudyActions) {
  const all = actions.data.library
  if (!all?.length) return null
  return (
    <section className="c-panel p-study__stack">
      <h2>个人题库 · {all.filter((e) => !e.retired).length} 道可用</h2>
      {all.map((entry) => (
        <PrivateItem {...actions} entry={entry} key={entry.id} />
      ))}
    </section>
  )
}

function PrivateItem({
  entry: e,
  data,
  send,
  busy,
}: StudyActions & { entry: LibraryEntry }) {
  const [, setParams] = useSearchParams()
  const [reason, setReason] = useState('')
  const [confirm, setConfirm] = useState(false)
  async function begin() {
    const next = await send({ action: 'startPrivate', attempt: e.id })
    const id = next?.writings?.[0]?.id
    if (id) setParams({ writing: id })
  }
  async function withdraw() {
    if (
      await send(
        { action: 'withdrawBank', attempt: e.id, note: reason },
        '已停用，保留既有记录',
      )
    )
      setConfirm(false)
  }
  return (
    <details>
      <summary>
        {names[e.kind]} · {e.title}
        {e.retired && ' · 已停用'}
      </summary>
      <div className="p-study__stack">
        <small>
          {e.lesson} · {e.source} · 编号 {e.id}
          {e.family && ' · ' + e.family}
        </small>
        {e.retired ? (
          <p>已停用 · {e.retired}</p>
        ) : (
          <>
            {e.kind !== 'choice' && (
              <Button disabled={busy} onClick={() => void begin()}>
                开始{names[e.kind]}练习
              </Button>
            )}
            <label>
              调整原因
              <input
                value={reason}
                maxLength={400}
                onChange={(ev) => setReason(ev.target.value)}
              />
            </label>
            <Button
              disabled={!reason.trim() || busy}
              onClick={() => setConfirm(true)}
            >
              停用原题
            </Button>
          </>
        )}
        {data.history
          .filter((a) => a.question.id === e.id)
          .map((a) => (
            <Link key={a.id} to={'?answer=' + a.id}>
              {a.date} · 原答与判分
            </Link>
          ))}
        {data.writings
          ?.filter((w) => w.materialId === e.id)
          .map((w) => (
            <Link key={w.id} to={'?writing=' + w.id}>
              {w.submitted || '草稿'} · 查看答卷
            </Link>
          ))}
      </div>
      {confirm && (
        <ConfirmDialog
          title="停用这道题？"
          description="将停止发新题，已打开的题和旧记录保留。"
          actionLabel="确认停用"
          loading={busy}
          onCancel={() => setConfirm(false)}
          onConfirm={() => void withdraw()}
        />
      )}
    </details>
  )
}
