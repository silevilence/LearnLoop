import { Link, useSearchParams } from 'react-router-dom'
import type { StudyActions } from './useStudy'
import { Button } from '../../components/ui/Button'

export function DailyPanel({ data, busy, send }: StudyActions) {
  const [, setParams] = useSearchParams()
  const daily = data.daily
  if (!daily) return null
  const next =
    data.lessons.find((l) => l.id === data.nextLesson) ??
    data.lessons.find((l) => l.id === data.path?.next) ??
    data.lessons[0]
  const first = daily.eligible.find((id) => !data.progress[id]?.practiced)
  const lesson = data.lessons.find((l) => l.id === first)
  async function begin(id: string) {
    const q = (await send({ action: 'open', lesson: id }))?.open
    if (q) setParams({ answer: q.id })
  }
  return (
    <section className="c-panel p-study__stack">
      <div className="p-study__row">
        <h2>每日练习</h2>
        <small>{daily.day}</small>
      </div>
      {!daily.eligible.length && !daily.subjects.length ? (
        <div className="p-study__row">
          <p>学完一课或独立通过短测后，就能练对应内容。</p>
          {next && (
            <Link className="c-button" to={'?lesson=' + next.id}>
              先学 {next.title}
            </Link>
          )}
        </div>
      ) : (
        <>
          <div className="p-study__row">
            <p>
              练习已学内容 · {daily.eligible.length} 个考点 ·{' '}
              {daily.subjects.length} 项案例与写作
            </p>
            {lesson && !data.open && (
              <Button disabled={busy} onClick={() => void begin(lesson.id)}>
                首答 {lesson.title}
              </Button>
            )}
          </div>
        </>
      )}
    </section>
  )
}
