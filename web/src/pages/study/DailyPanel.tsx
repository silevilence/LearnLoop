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
  async function begin(id: string, action: 'open' | 'dailyRepeat' = 'open') {
    const q = (await send({ action, lesson: id }))?.open
    if (q) setParams({ answer: q.id })
  }
  return (
    <section className="c-panel p-study__stack">
      <div className="p-study__row">
        <h2>每日练习</h2>
        <Link className="p-study__link" to={'?report=' + daily.day}>
          {daily.day} · 练习报告
        </Link>
      </div>
      {daily.session && (
        <DailySessionPanel
          session={daily.session}
          data={data}
          send={send}
          busy={busy}
        />
      )}
      {!daily.session &&
      !daily.eligible.length &&
      !daily.subjects.length &&
      !daily.proposed?.length ? (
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
            (!daily.session || daily.session.day === daily.day) && (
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
                {daily.session?.items.some((i) => !i.attempt) && (
                  <div>
                    <Button
                      disabled={busy}
                      onClick={() =>
                        void send({
                          action: 'dailyRefresh',
                          attempt: daily.session?.id ?? '',
                        })
                      }
                    >
                      重新生成未开始部分
                    </Button>
                  </div>
                )}
                {!daily.proposed.length && !daily.session && (
                  <p>当前没有适合安排的新题。可继续学习，或查看剩余时间。</p>
                )}
              </>
            )}
        </>
      )}
      {daily.gaps?.length ? (
        <div className="p-study__stack">
          <strong>{daily.gaps.length} 个考点暂缺新题</strong>
          {daily.gaps.map((g) => (
            <div key={g.target} className="p-study__row">
              <div>
                {g.title} · 为复习保留 {g.reserved} 道
                {g.oldPrompt && <small>可选旧题 · {g.oldPrompt}</small>}
              </div>
              {g.canRepeat && (
                <Button
                  disabled={busy || !!data.open}
                  onClick={() => void begin(g.target, 'dailyRepeat')}
                >
                  重做旧题
                </Button>
              )}
            </div>
          ))}
          <div className="p-study__actions">
            {next && (
              <Link className="p-study__link" to={'?lesson=' + next.id}>
                继续学习
              </Link>
            )}
            <Link className="p-study__link" to="?bank=1">
              补充题目
            </Link>
          </div>
        </div>
      ) : null}
    </section>
  )
}
