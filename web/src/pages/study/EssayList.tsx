import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import type { WritingKind } from '../../types/study'
import { Button } from '../../components/ui/Button'
import { TopicList } from './TopicList'
import { WritingHistory } from './WritingPage'
import type { StudyActions } from './useStudy'

export function EssayList({ data, busy, send }: StudyActions) {
  const [, setParams] = useSearchParams()
  const [minutes, setMinutes] = useState(60)
  const [format, setFormat] = useState<WritingKind>('outline')
  const [duration, setDuration] = useState(120)
  const all = (data.writings ?? []).filter((w) => w.kind !== 'case')
  async function start(kind: WritingKind) {
    const draft = all.find(
      (w) => w.kind === kind && !w.submitted && !w.focus && !w.materialId,
    )
    const result =
      draft ??
      (
        await send({
          action: 'startWriting',
          kind,
          minutes: kind === 'essay' ? minutes : undefined,
        })
      )?.writings?.[0]
    if (result) setParams({ writing: result.id })
  }
  return (
    <>
      <section className="c-panel p-study__intro">
        <small>论文训练 · 项目经历</small>
        <h1>从项目笔记写到全文</h1>
        <p>
          先梳理背景、职责和限制，再说明选择与验证。按自己的项目如实填写，提交后逐项自评。
        </p>
      </section>
      {data.topics?.some((t) => t.kind === 'essay') && (
        <>
          <section className="c-panel p-study__row">
            <label>
              专项写作方式{' '}
              <select
                value={format}
                onChange={(e) => setFormat(e.target.value as WritingKind)}
              >
                <option value="outline">项目提纲</option>
                <option value="paragraph">论证段落</option>
                <option value="essay">限时全文</option>
              </select>
            </label>
            {format === 'essay' && (
              <>
                <label>
                  专项限时（分钟）{' '}
                  <input
                    type="number"
                    className="p-study__number"
                    value={duration || ''}
                    min={1}
                    max={240}
                    onChange={(e) => setDuration(Number(e.target.value))}
                  />
                </label>
                <small>
                  可选 1 到 240 分钟。开始后持续计时，到时收取已保存的内容。
                </small>
              </>
            )}
          </section>
          <TopicList
            kind={format}
            minutes={duration}
            data={data}
            send={send}
            busy={busy}
          />
        </>
      )}
      {(
        [
          ['outline', '项目提纲', '按五个问题整理笔记。'],
          ['paragraph', '论证段落', '练习讲清一次方案取舍。'],
          ['essay', '限时全文', '开始后持续计时，到时自动收取已保存内容。'],
        ] as const
      ).map(([kind, label, desc]) => {
        const draft = all.find(
          (w) => w.kind === kind && !w.submitted && !w.focus && !w.materialId,
        )
        const timed = kind === 'essay' && !draft
        return (
          <section key={kind} className="c-panel p-study__row">
            <div>
              <h2>{label}</h2>
              <p>{desc}</p>
            </div>
            {timed && (
              <label>
                练习时长{' '}
                <input
                  className="p-study__number"
                  type="number"
                  min={1}
                  max={240}
                  value={minutes || ''}
                  onChange={(e) => setMinutes(Number(e.target.value))}
                />{' '}
                分钟
              </label>
            )}
            <Button
              disabled={
                busy ||
                (timed &&
                  (!Number.isInteger(minutes) || minutes < 1 || minutes > 240))
              }
              onClick={() => void start(kind)}
            >
              {draft ? '继续' + draft.title : '开始' + label}
            </Button>
          </section>
        )
      })}
      <WritingHistory all={all} />
    </>
  )
}
