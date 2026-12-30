import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import type { DailyItem, DailySession } from '../../types/daily'
import type { StudyActions } from './useStudy'

const objective = (i: DailyItem) =>
  ['resume', 'first', 'extra', 'review'].includes(i.kind)
function Continue({
  busy,
  data,
  send,
  item,
  session,
}: { item: DailyItem; session: DailySession } & StudyActions) {
  const [, setParams] = useSearchParams()
  async function open() {
    let id = item.attempt
    if (!id)
      id = (
        await send({ action: 'dailyOpen', attempt: session.id, item: item.key })
      )?.daily?.session?.items.find((i) => i.key === item.key)?.attempt
    if (id) setParams(objective(item) ? { answer: id } : { writing: id })
  }
  const blocked = objective(item) && data.open && data.open.id !== item.attempt
  if (blocked)
    return (
      <Link className="c-button" to={'?answer=' + data.open?.id}>
        先完成未交题
      </Link>
    )
  return (
    <Button disabled={busy} variant="primary" onClick={() => void open()}>
      {item.kind === 'essay' && !item.attempt
        ? '开始 ' + item.minutes + ' 分钟计时 · '
        : '继续 '}
      {item.title}
    </Button>
  )
}

export function DailyNext({
  attempt,
  ...actions
}: { attempt: string } & StudyActions) {
  const session = actions.data.daily?.session
  const day =
    actions.data.history.find((a) => a.id === attempt)?.date ??
    actions.data.writings?.find((w) => w.id === attempt)?.submitted
  if (!actions.data.daily || !day) return null
  const report = (
    <Link className="p-study__link" to={'?report=' + day}>
      查看练习报告
    </Link>
  )
  if (!session?.items.some((i) => i.attempt === attempt && i.done))
    return report
  const item = session.items[session.position]
  return (
    <div className="p-study__row">
      <strong>
        日练 · 已交 {session.items.filter((i) => i.done).length} /{' '}
        {session.items.length} 项
      </strong>
      {report}
      {item ? (
        <Continue {...actions} session={session} item={item} />
      ) : (
        <Link
          className="c-button"
          to={'/tasks/' + actions.data.taskId + '/study'}
        >
          查看今日进度
        </Link>
      )}
    </div>
  )
}

export function DailySessionPanel({
  session,
  ...actions
}: { session: DailySession } & StudyActions) {
  const [confirm, setConfirm] = useState(false)
  const current = session.items[session.position]
  return (
    <div className="p-study__stack">
      <div className="p-study__row">
        <strong>
          {session.day} 的练习 · 已交{' '}
          {session.items.filter((i) => i.done).length} / {session.items.length}{' '}
          项
        </strong>
        {current && (
          <Button
            variant="ghost"
            disabled={actions.busy}
            onClick={() => setConfirm(true)}
          >
            结束这份练习
          </Button>
        )}
      </div>
      {current ? (
        <>
          <p>
            {current.reason} · 预计 {current.minutes} 分钟
            {current.repeat ? ' · 重做' : ''}
          </p>
          <div>
            <Continue session={session} item={current} {...actions} />
          </div>
        </>
      ) : (
        <p>这份练习已完成，答卷可随时回看。</p>
      )}
      <details>
        <summary>查看练习清单</summary>
        {session.items.map((i) => (
          <div key={i.key} className="p-study__row">
            <div>
              <strong>{i.title}</strong>
              <small>
                {i.reason} · {i.minutes} 分钟 · 第 {i.version ?? 1} 版
                {i.repeat ? ' · 重做' : ''}
              </small>
            </div>
            {i.attempt ? (
              <Link
                className="p-study__link"
                to={(objective(i) ? '?answer=' : '?writing=') + i.attempt}
              >
                {i.done ? '回看' : '继续'}
              </Link>
            ) : (
              <small>待做</small>
            )}
          </div>
        ))}
      </details>
      {confirm && (
        <ConfirmDialog
          title="结束这份日练？"
          description="未交的客观题会关闭，已交答卷和已保存的写作草稿保留。未交题不计分。"
          actionLabel="确认结束"
          loading={actions.busy}
          onCancel={() => setConfirm(false)}
          onConfirm={() =>
            void actions
              .send({
                action: 'dailyClose',
                attempt: session.id,
                confirmed: true,
              })
              .then((v) => {
                if (v) setConfirm(false)
              })
          }
        />
      )}
    </div>
  )
}
