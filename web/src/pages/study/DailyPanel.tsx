import { DailySessionPanel } from './DailySession'
import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import type { StudyActions } from './useStudy'
import { Button } from '../../components/ui/Button'

export function DailyPanel({ data, busy, send }: StudyActions) {
  const [, setParams] = useSearchParams()
  const daily = data.daily
  const [limit, setLimit] = useState(daily?.limit ?? 5)
  if (!daily) return null
  const next =
    data.lessons.find((l) => l.id === data.nextLesson) ??
    data.lessons.find((l) => l.id === data.path?.next) ??
    data.lessons[0]
  const first = daily.proposed
    ? daily.proposed.find((i) => i.kind === 'first')?.target
    : daily.eligible.find((id) => !data.progress[id]?.practiced)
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
      {daily.session && (
        <DailySessionPanel
          session={daily.session}
          data={data}
          send={send}
          busy={busy}
        />
      )}
      {!daily.session && !daily.eligible.length && !daily.subjects.length ? (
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
            {lesson && !daily.session && !data.open && (
              <Button disabled={busy} onClick={() => void begin(lesson.id)}>
                首答 {lesson.title}
              </Button>
            )}
          </div>
          {daily.proposed &&
            (!daily.session ||
              (daily.session.day === daily.day &&
                daily.proposed.length > 0)) && (
              <>
                <div className="p-study__row">
                  <strong>
                    {daily.session ? '可追加' : '建议'} {daily.proposed.length}{' '}
                    项 · 约 {daily.minutes} 分钟
                  </strong>
                  <div className="p-study__actions">
                    <label>
                      每日题量上限{' '}
                      <input
                        type="number"
                        min={1}
                        max={30}
                        value={limit || ''}
                        className="p-study__number"
                        onChange={(e) => setLimit(Number(e.target.value))}
                      />
                    </label>
                    <Button
                      disabled={
                        busy ||
                        limit === daily.limit ||
                        !Number.isInteger(limit) ||
                        limit < 1 ||
                        limit > 30
                      }
                      onClick={() => void send({ action: 'dailyLimit', limit })}
                    >
                      调整题量
                    </Button>
                  </div>
                </div>
                {daily.proposed.map((i) => (
                  <div key={i.key} className="p-study__row">
                    <div>
                      <strong>{i.title}</strong>
                      <small>
                        {i.reason} · 约 {i.minutes} 分钟
                      </small>
                    </div>
                  </div>
                ))}
                {daily.proposed.length > 0 && (
                  <div>
                    <Button
                      loading={busy}
                      variant="primary"
                      onClick={() =>
                        void send(
                          daily.session
                            ? {
                                action: 'dailyAppend',
                                attempt: daily.session.id,
                              }
                            : { action: 'dailyStart' },
                        )
                      }
                    >
                      {daily.session ? '追加练习' : '生成今日练习'}
                    </Button>
                  </div>
                )}
                {!daily.proposed.length && (
                  <p>当前没有适合安排的新题。可继续学习，或查看剩余时间。</p>
                )}
              </>
            )}
        </>
      )}
    </section>
  )
}
