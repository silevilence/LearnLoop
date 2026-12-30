import { useEffect } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import type { RecallItem } from '../../types/study'
import type { StudyActions } from './useStudy'
import { PointBoard } from './PointBoard'

export function RecallBoard({ data, busy, send }: StudyActions) {
  const [params, setParams] = useSearchParams()
  const selected = params.get('review')
  const b = data.recall
  useEffect(() => {
    if (selected)
      document
        .getElementById('review-' + selected)
        ?.scrollIntoView?.({ block: 'center' })
  }, [selected])
  if (!b) return null
  async function open(it: RecallItem) {
    const q = (await send({ action: 'review', lesson: it.target }))?.open
    if (q) setParams({ answer: q.id })
  }
  function button(n: RecallItem) {
    if (n.blocked)
      return (
        <Link className="c-button" to="?bank=1">
          补题
        </Link>
      )
    if (n.parent)
      return (
        <Link
          className="p-study__link"
          to={
            n.attempt
              ? '?writing=' + n.attempt
              : '?writing=' + n.parent + '&point=' + n.point
          }
        >
          {n.attempt ? '继续改写' : '原文与复练'}
        </Link>
      )
    if (n.attempt)
      return (
        <Link className="c-button" to={'?answer=' + n.attempt}>
          继续复测
        </Link>
      )
    return (
      <Button disabled={busy || !!data.open} onClick={() => void open(n)}>
        开始复测
      </Button>
    )
  }
  const untried = data.lessons.filter(
    (l) => data.progress[l.id]?.read && !data.progress[l.id].practiced,
  )
  return (
    <section className="c-panel p-study__stack">
      <h2>复习安排</h2>
      <p>
        到期 {b.due} 项 · 逾期 {b.overdue} 项 · 顺延 {b.deferred} 项
        {b.missing ? ' · 缺题 ' + b.missing + ' 项' : ''}
      </p>
      {data.goal?.paused && (
        <small>已暂停。保留原到期日，恢复后按实际通过日续排。</small>
      )}
      {untried.length > 0 && (
        <Link className="p-study__link" to={'?lesson=' + untried[0].id}>
          已读待首答 {untried.length} 节 · {untried[0].title}
        </Link>
      )}
      {b.ready.map((n) => (
        <div className="p-study__row" key={n.target} id={'review-' + n.target}>
          <div>
            <strong>{n.name}</strong>
            <small>
              {n.due} ·{' '}
              {n.parent ? '漏点复练' : n.strengthen ? '错题强化' : '间隔回忆'}
              {n.blocked ? ' · 缺少变式' : ''}
            </small>
          </div>
          {button(n)}
        </div>
      ))}
      {b.next ? (
        <small>下一次复习 · {b.next}</small>
      ) : (
        !b.due && <small>暂无到期复习，独立首答后会安排回忆。</small>
      )}
      <details>
        <summary>未来七天 · {b.week.length} 项</summary>
        {b.week.map((n) => (
          <p key={n.target} id={'review-' + n.target}>
            {n.due} · {n.name}
          </p>
        ))}
        <p>
          独立通过后按 1、3、7、14、30 天安排，之后每 30
          天一次。答错从次日重新开始，提示与订正不增加间隔。
        </p>
      </details>
      <PointBoard data={data} send={send} busy={busy} />
    </section>
  )
}
