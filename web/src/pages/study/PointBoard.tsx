import { Link, useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import type { PointReview } from '../../types/study'
import type { StudyActions } from './useStudy'

export function PointBoard({ data, busy, send }: StudyActions) {
  const [, setParams] = useSearchParams()
  const board = data.points
  if (!board || (!board.items?.length && !board.checked)) return null
  async function start(p: PointReview, action: 'rewrite' | 'transfer') {
    const w = (await send({ action, attempt: p.attempt, point: p.point }))
      ?.writings?.[0]
    if (w) setParams({ writing: w.id })
  }
  function row(p: PointReview) {
    const query = (id: string) =>
      '?' + new URLSearchParams({ writing: id, point: p.point }).toString()
    return (
      <div key={p.origin + '/' + p.point} className="p-study__stack">
        <div>
          <strong>{p.name}</strong>
          <small>
            {p.status === 'passed'
              ? '已通过'
              : p.status === 'pending'
                ? '待自评'
                : p.due + ' 到期'}
          </small>
        </div>
        <div className="p-study__actions">
          <Link className="p-study__link" to={query(p.origin)}>
            {p.title} · 第 {p.part} 问原文
          </Link>
          {p.attempt !== p.origin && (
            <Link className="p-study__link" to={query(p.attempt)}>
              查看最新稿
            </Link>
          )}
          {p.draft ? (
            <Link className="c-button" to={'?writing=' + p.draft}>
              继续改写
            </Link>
          ) : (
            p.status === 'missed' && (
              <>
                <Button
                  disabled={busy}
                  onClick={() => void start(p, 'rewrite')}
                >
                  重写这一点
                </Button>
                {p.transfer && (
                  <Button
                    disabled={busy}
                    onClick={() => void start(p, 'transfer')}
                  >
                    换材料作答
                  </Button>
                )}
              </>
            )
          )}
        </div>
      </div>
    )
  }
  const due = (board.items ?? []).filter((p) => p.due && p.due <= data.today)
  const later = (board.items ?? []).filter((p) => !p.due || p.due > data.today)
  return (
    <div className="p-study__stack">
      <h3>案例与论文 · 复练到期 {board.due} 项</h3>
      <small>
        已核对 {board.checked} 项 · 待自评 {board.pending} 项 · 复练通过{' '}
        {board.passed} 项
      </small>
      {due.map(row)}
      {later.length > 0 && (
        <details>
          <summary>其余评分点 · {later.length} 项</summary>
          {later.map(row)}
        </details>
      )}
    </div>
  )
}
