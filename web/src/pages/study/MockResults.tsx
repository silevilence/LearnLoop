import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import type {
  MockScore,
  MockSummary,
  MockReport,
  MockRating,
} from '../../types/mockReport'
import type { StudyActions } from './useStudy'
import { ChoiceReview, LossPlan } from './MockReview'
import { RulesSummary } from './MockSetup'

const subject = { knowledge: '综合知识', case: '案例分析', essay: '论文' }
const statuses = {
  auto: '自动判分',
  self: '自评',
  pending: '未评完',
  blank: '未作答',
  absent: '缺考',
}
const outcomes = {
  below: '有科目低于参考线',
  met: '本场三科均达到参考线',
  pending: '尚未评完，暂不判断是否达线',
  absent: '有科目缺考',
}
function duration(sec: number) {
  return Math.floor(sec / 60) + ' 分 ' + (sec % 60) + ' 秒'
}
function scoreLabel(m: MockScore, line: number) {
  const prefix = subject[m.kind] + ' · ' + statuses[m.status]
  if (m.status === 'absent') return prefix
  if (m.status === 'pending') return prefix + ' · 剩 ' + m.pending + ' 个评分点'
  return (
    prefix +
    ' · ' +
    m.score +
    ' 分 · ' +
    (m.score >= line ? '达到' : '低于') +
    '参考线 ' +
    line +
    ' 分'
  )
}
export function MockHistory({ data }: Pick<StudyActions, 'data'>) {
  const runs = data.simulation?.runs
  if (!runs?.length) return null
  return (
    <section className="c-panel p-study__stack">
      <h2>整卷记录</h2>
      {runs.map((r, i) => (
        <Link className="p-study__link" key={r.id} to={'?exam=' + r.id}>
          {r.date} · 第 {runs.length - i} 场 · {r.name}
          {r.seen ? '（重做）' : ''} · {outcomes[r.outcome]} · 查看报告
        </Link>
      ))}
    </section>
  )
}
function Comparison({
  current: r,
  previous: old,
}: {
  current: MockSummary
  previous: MockSummary
}) {
  return (
    <details>
      <summary>
        对照上一套不同试卷 · {old.name} · {old.date}
      </summary>
      <p>
        按{old.name}到{r.name}的顺序比较，试题不同，分数只看各自当场。
        {old.seen || r.seen ? '其中包含重做。' : ''}
      </p>
      {old.scores.map((o, i) => {
        const n = r.scores[i]
        const score = (x: MockScore) =>
          x.status === 'pending' || x.status === 'absent'
            ? statuses[x.status]
            : x.score + ' 分'
        return (
          <p key={o.kind}>
            {subject[o.kind]} · {score(o)} → {score(n)} · 用时{' '}
            {duration(o.seconds)} → {duration(n.seconds)}
          </p>
        )
      })}
      <p>
        {old.name}已确认的失分项 · {old.weak?.join('、') || '暂无'}
      </p>
      <p>
        {r.name}已确认的失分项 · {r.weak?.join('、') || '暂无'}
      </p>
    </details>
  )
}
export function MockResults({ id, ...actions }: StudyActions & { id: string }) {
  const r = actions.data.simulation?.report
  const started = useRef(false)
  const [failed, setFailed] = useState(false)
  const { busy, send } = actions
  useEffect(() => {
    if (started.current || busy || r?.id === id || failed) return
    started.current = true
    void send({ action: 'mockReport', attempt: id }).then((next) => {
      if (!next?.simulation?.report) setFailed(true)
    })
  }, [busy, failed, id, r, send])
  if (!r || r.id !== id)
    return failed ? (
      <Button
        disabled={busy}
        onClick={() => {
          started.current = false
          setFailed(false)
        }}
      >
        重新读取报告
      </Button>
    ) : (
      <p role="status">正在读取本场答卷…</p>
    )
  return <ResultBody {...actions} report={r} />
}

function ResultBody({
  report: r,
  ...actions
}: StudyActions & { report: MockReport }) {
  const [changes, change] = useState<Record<string, MockRating>>({})
  const [current, select] = useState(0)
  const { busy, send } = actions
  const dirty = Object.keys(changes).length > 0
  const work = r.works?.[current]
  async function save() {
    if (
      await send({
        action: 'gradeMock',
        attempt: r.id,
        ratings: Object.values(changes),
      })
    )
      change({})
  }
  return (
    <>
      <section className="c-panel p-study__stack">
        <Link className="p-study__link" to="?exam=home">
          ← 返回整卷记录
        </Link>
        <small>
          {r.date} · {r.mode === 'strict' ? '严格模考' : '整卷练习'} ·{' '}
          {r.edition}
          {r.seen ? ' · 重做' : ''}
        </small>
        <h1>{r.name} · 分科报告</h1>
        <p>
          {outcomes[r.outcome]}。每科满分 {r.rules.max} 分，仅用于备考自测。
        </p>
        <div className="p-study__scores">
          {r.scores.map((m) => (
            <div className="p-study__figure p-study__stack" key={m.kind}>
              <strong>{scoreLabel(m, r.line)}</strong>
              <small>
                用时 {duration(m.seconds)}
                {m.timeout ? ' · 到时收卷' : ''}
              </small>
              <small>
                全国参考线 {r.line} 分
                {m.missing ? ' · 未答 ' + m.missing + ' 项' : ''}
                {m.vacant ? ' · 空缺 ' + m.vacant + ' 题' : ''}
              </small>
            </div>
          ))}
        </div>
        {r.unselected?.length ? (
          <p>案例未选题 {r.unselected.join('、')}，不计为错题。</p>
        ) : null}
        {r.previous && <Comparison current={r} previous={r.previous} />}
        <details>
          <summary>本场规则与来源</summary>
          <RulesSummary rules={r.rules} />
        </details>
      </section>
      {work && (
        <section className="c-panel p-study__stack">
          <h2>案例与论文 · 逐点自评</h2>
          <p>
            对照原文和评分依据给分，可给部分分。空白小问计 0 分。
            {dirty ? '当前有未保存的自评，报告仍按上次保存计算。' : ''}
          </p>
          <div className="p-study__actions">
            {r.works?.map((it, i) => (
              <Button
                key={it.work.materialId || i}
                variant={current === i ? 'primary' : 'secondary'}
                aria-pressed={current === i}
                onClick={() => select(i)}
              >
                {it.work.kind === 'case' ? '案例' : '论文'} {it.number}
                {it.flag ? ' · 回看' : ''}
              </Button>
            ))}
          </div>
          <h3>{work.work.title}</h3>
          <p>{work.work.brief}</p>
          {work.work.trace?.map((row) => (
            <p key={row.label}>
              {row.label} · {row.actor} · {row.fact}
            </p>
          ))}
          {work.example && <p className="p-study__insight">{work.example}</p>}
          {work.work.items.map((part, i) => (
            <div key={i} className="p-study__stack">
              <p>{part.prompt}</p>
              <p className="p-study__figure">{part.text || '未答'}</p>
              {part.points?.map((pt) => {
                const rating = changes[pt.id] ??
                  r.ratings?.[pt.id] ?? { point: pt.id, score: -1 }
                const set = (patch: Partial<MockRating>) =>
                  change({ ...changes, [pt.id]: { ...rating, ...patch } })
                return (
                  <div key={pt.id} className="p-study__stack">
                    <strong>
                      {pt.name} · {pt.score} 分
                    </strong>
                    <p>{pt.reference}</p>
                    {!part.text.trim() ? (
                      <small>未答 · 0 分</small>
                    ) : r.applied ? (
                      <small>
                        自评 {rating.score} 分 · {rating.note}
                      </small>
                    ) : (
                      <div className="p-study__actions">
                        <label>
                          {pt.name}得分
                          <select
                            disabled={busy}
                            value={rating.score}
                            onChange={(e) =>
                              set({ score: Number(e.target.value) })
                            }
                          >
                            <option value={-1}>未评</option>
                            {Array.from(
                              { length: (pt.score ?? 0) + 1 },
                              (_, n) => (
                                <option key={n} value={n}>
                                  {n} 分
                                </option>
                              ),
                            )}
                          </select>
                        </label>
                        <label>
                          {pt.name}自评说明
                          <input
                            disabled={busy || rating.score < 0}
                            maxLength={500}
                            value={rating.note ?? ''}
                            onChange={(e) => set({ note: e.target.value })}
                            placeholder="例如漏写验证依据"
                          />
                        </label>
                      </div>
                    )}
                  </div>
                )
              })}
            </div>
          ))}
          {!r.applied && (
            <Button
              variant="primary"
              loading={busy}
              disabled={!dirty}
              onClick={() => void save()}
            >
              保存本场自评
            </Button>
          )}
        </section>
      )}
      <LossPlan report={r} {...actions} dirty={dirty} />
      <ChoiceReview report={r} />
    </>
  )
}
