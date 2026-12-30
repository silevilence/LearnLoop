import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import type { Writing, WritingKind } from '../../types/study'
import type { StudyActions } from './useStudy'

export function TopicList({
  data,
  busy,
  send,
  kind,
  minutes,
}: StudyActions & { kind: WritingKind; minutes?: number }) {
  const [, setParams] = useSearchParams()
  const topics = data.topics?.filter(
    (t) => t.kind === (kind === 'case' ? 'case' : 'essay'),
  )
  if (!topics?.length) return null
  async function open(id: string) {
    const draft = data.writings?.find(
      (w) =>
        !w.part &&
        w.materialId === id &&
        w.kind === kind &&
        !w.submitted &&
        !w.focus,
    )
    const w =
      draft ??
      (
        await send({
          action: 'startTopic',
          lesson: id,
          kind,
          ...(kind === 'essay' ? { minutes } : {}),
        })
      )?.writings?.[0]
    if (w) setParams({ writing: w.id })
  }
  return (
    <section className="c-panel p-study__stack">
      <h2>{kind === 'case' ? '案例专项' : '论文选题'}</h2>
      <p>
        先跟着问题分步练习，再换一个情境独立作答。交卷后可逐项核对，单练遗漏的部分。
      </p>
      {Array.from(new Set(topics.map((t) => t.area))).map((area) => (
        <div key={area} className="p-study__coverage">
          <strong>
            {area} · {data.scope?.areas.find((a) => a.id === area)?.name}
          </strong>
          {topics
            .filter((t) => t.area === area)
            .map((t) => {
              const draft = data.writings?.some(
                (w) =>
                  !w.part &&
                  w.materialId === t.id &&
                  w.kind === kind &&
                  !w.submitted &&
                  !w.focus,
              )
              const label = draft ? '继续' : '练习'
              return (
                <div key={t.id} className="p-study__row">
                  <div>
                    <small>{t.guided ? '分步练习' : '换场景独立练习'}</small>
                    <span>{t.title}</span>
                  </div>
                  <Button
                    disabled={
                      busy ||
                      (!draft &&
                        kind === 'essay' &&
                        (!minutes ||
                          !Number.isInteger(minutes) ||
                          minutes < 1 ||
                          minutes > 240))
                    }
                    aria-label={label + ' ' + t.title}
                    onClick={() => void open(t.id)}
                  >
                    {label}
                  </Button>
                </div>
              )
            })}
        </div>
      ))}
    </section>
  )
}

export function EventTrace({
  trace,
  loop = false,
}: {
  loop?: boolean
  trace: NonNullable<Writing['trace']>
}) {
  const [index, setIndex] = useState(0)
  const event = trace[index]
  if (!event) return null
  return (
    <div className="p-study__stack">
      <div
        role="group"
        aria-label={loop ? '反馈环仿真' : '事件顺序'}
        className={loop ? 'p-study__loop' : 'p-study__actions'}
      >
        {trace.map((e, i) => (
          <Button
            key={i}
            aria-pressed={index === i}
            variant={index === i ? 'primary' : 'secondary'}
            onClick={() => setIndex(i)}
          >
            {loop ? (
              <span>
                {e.label}
                <br />
                {e.actor}
              </span>
            ) : (
              e.label + ' · ' + e.actor
            )}
          </Button>
        ))}
        {loop && (
          <Button onClick={() => setIndex((index + 1) % trace.length)}>
            {index === trace.length - 1 ? '回到测量' : '下一步'}
          </Button>
        )}
      </div>
      <p aria-live="polite" className="p-study__insight">
        {event.fact}
      </p>
      <details>
        <summary>对照全部记录</summary>
        <ol>
          {trace.map((e, i) => (
            <li key={i}>
              {e.label} · {e.actor} · {e.fact}
            </li>
          ))}
        </ol>
      </details>
    </div>
  )
}
