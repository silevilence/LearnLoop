import { PointBoard } from './PointBoard'
import { RecallBoard } from './RecallBoard'
import { Link, useSearchParams } from 'react-router-dom'
import { answerMode, answerOutcome } from '../../utils/answerLabels'
import { Button } from '../../components/ui/Button'
import type { StudyActions } from './useStudy'

export function ReviewPanel({ data, busy, send }: StudyActions) {
  const [params, setParams] = useSearchParams()
  if (data.recall) return <RecallBoard data={data} busy={busy} send={send} />
  const answers = data.history ?? []
  const first = answers.filter((a) => a.mode === 'first' && !a.hinted)
  const reviews = Object.entries(data.reviews ?? {}).filter(([, r]) => r.due)
  const due = reviews
    .filter(
      ([id, r]) =>
        !r.needsVariant && r.due <= data.today && data.open?.lesson !== id,
    )
    .sort(
      ([a], [b]) =>
        Number(params.get('review') === b) - Number(params.get('review') === a),
    )
  async function start(lesson: string) {
    const q = (await send({ action: 'review', lesson }))?.open
    if (q) setParams({ answer: q.id })
  }
  return (
    <section className="c-panel p-study__stack">
      <h2>掌握情况</h2>
      <div className="p-study__actions">
        <span>
          独立首答答对 {first.filter((a) => a.correct).length} / {first.length}
        </span>
        <span>到期 {due.length} 组</span>
        <span>
          待练{' '}
          {
            data.lessons.filter((l) => !first.some((a) => a.lesson === l.id))
              .length
          }{' '}
          节
        </span>
      </div>
      {due.map(([id, r]) => (
        <div className="p-study__row" key={id}>
          <div>
            <small>
              {r.due} 到期 · 第 {r.streak + 1} 次
            </small>
            <strong>{data.lessons.find((l) => l.id === id)?.title}</strong>
          </div>
          {!data.open && (
            <Button
              variant="primary"
              disabled={busy}
              onClick={() => void start(id)}
            >
              开始复测
            </Button>
          )}
        </div>
      ))}
      {reviews.map(([id, r]) => (
        <details key={id}>
          <summary>
            {data.lessons.find((l) => l.id === id)?.title} · 仍需练习 ·{' '}
            {r.needsVariant ? '缺少变式，请补题' : r.due + ' 复测'}
          </summary>
          {answers
            .filter((a) => a.lesson === id)
            .map((a) => (
              <p key={a.id}>
                <Link className="p-study__link" to={'?answer=' + a.id}>
                  {a.date} · {answerMode(a)} · {answerOutcome(a)} ·{' '}
                  {a.question.prompt}
                </Link>
              </p>
            ))}
        </details>
      ))}
      <PointBoard data={data} busy={busy} send={send} />
    </section>
  )
}
