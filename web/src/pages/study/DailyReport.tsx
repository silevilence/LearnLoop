import { Link, useSearchParams } from 'react-router-dom'
import type { Answer, Writing } from '../../types/study'
import type { StudyActions } from './useStudy'
import { Button } from '../../components/ui/Button'

function unique<T extends { id: string }>(items: T[]) {
  return Array.from(new Map(items.map((i) => [i.id, i])).values())
}
function label(a: Answer) {
  const result = a.correct ? '答对' : '错误'
  if (a.mode === 'correction') return '订正' + result
  if (a.hinted) return '提示后' + result
  if (a.repeat) return '重做' + result
  if (a.mode === 'first') return (a.diagnostic ? '短测' : '首答') + result
  return (
    (a.mode === 'review' ? '到期复测' : '加练') +
    (a.correct ? '独立通过' : '错误')
  )
}
function writtenLabel(w: Writing) {
  const pts = w.items.flatMap((i) => i.points ?? [])
  const pending = pts.filter((p) => !p.mark).length
  const missing = pts.filter((p) => p.mark === 'missed').length
  if (pending || !pts.length)
    return '待自评' + (pending ? ' · ' + pending + ' 点' : '')
  return missing ? '漏答 ' + missing + ' 点' : '自评通过'
}

export function DailyReport({
  day,
  data,
  busy,
  send,
}: StudyActions & { day: string }) {
  const [, setParams] = useSearchParams()
  const rows = unique(
    data.history.filter(
      (a) => a.date === day && a.choice >= 0 && a.mode !== 'exam',
    ),
  ).reverse()
  const written = unique(
    (data.writings ?? []).filter(
      (w) =>
        w.submitted === day &&
        !data.exams?.some((e) => w.id === e.caseId || w.id === e.essayId),
    ),
  )
  const groups = new Map<string, Answer[]>()
  for (const a of rows)
    groups.set(a.lesson, [...(groups.get(a.lesson) ?? []), a])
  const fresh = rows.filter(
    (a) => !a.hinted && !a.repeat && a.mode !== 'correction',
  )
  async function correct(id: string) {
    const open = (await send({ action: 'correct', attempt: id }))?.open
    if (open) setParams({ answer: open.id })
  }
  return (
    <>
      <section className="c-panel p-study__stack">
        <div className="p-study__row">
          <h1>练习报告</h1>
          <input
            type="date"
            aria-label="报告日期"
            value={day}
            max={data.today}
            onChange={(e) =>
              setParams({ report: e.target.value || data.today })
            }
          />
        </div>
        {!rows.length && !written.length ? (
          <p>这天没有已交的练习，可回到学习路线继续。</p>
        ) : (
          <>
            <strong>
              {fresh.length
                ? '独立新题答对 ' +
                  fresh.filter((a) => a.correct).length +
                  ' / ' +
                  fresh.length
                : '独立新题暂无数据'}{' '}
              · 主观题 {written.length} 份
            </strong>
            <small>
              首答、订正与复测分别保留。提示、重做、订正和主观题不计入独立新题。
            </small>
          </>
        )}
      </section>
      {Array.from(groups, ([id, answers]) => {
        const lesson = data.lessons.find((l) => l.id === id)
        const due = data.reviews?.[id]?.due
        return (
          <section key={id} className="c-panel p-study__stack">
            <h2>{lesson?.title ?? id}</h2>
            {answers.map((a) => (
              <div className="p-study__row" key={a.id}>
                <Link className="p-study__link" to={'?answer=' + a.id}>
                  {label(a)} · {a.question.prompt}
                </Link>
                {!a.correct && !a.hinted && a.mode !== 'correction' && (
                  <Button
                    disabled={busy || !!data.open}
                    onClick={() => void correct(a.id)}
                  >
                    {answers.some((r) => r.originalId === a.id)
                      ? '再订正'
                      : '订正'}
                  </Button>
                )}
              </div>
            ))}
            <div className="p-study__actions">
              {lesson && (
                <Link className="c-button" to={'?lesson=' + id}>
                  回到课堂
                </Link>
              )}
              {due && (
                <Link className="c-button" to={'?review=' + id}>
                  下次复习 · {due}
                </Link>
              )}
            </div>
          </section>
        )
      })}
      {!!written.length && (
        <section className="c-panel p-study__stack">
          <h2>案例与写作</h2>
          {written.map((w) => (
            <Link key={w.id} className="p-study__link" to={'?writing=' + w.id}>
              {writtenLabel(w)} · {w.title}
            </Link>
          ))}
        </section>
      )}
    </>
  )
}
