import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import type { Lesson, Study } from '../../types/study'
import type { PathItem } from '../../types/analyst'
import type { StudyActions } from './useStudy'

const formats = { case: '案例', paragraph: '论证段落', learn: '学习' }
function route(n: PathItem) {
  if (n.attempt && !n.done) return '?writing=' + n.attempt
  return (n.kind === 'learn' ? '?lesson=' : '?topic=') + n.id
}
export function Prerequisites({ data, id }: { data: Study; id: string }) {
  const missed = data.path?.items.find((n) => n.id === id)?.missing
  if (!missed?.length) return null
  return (
    <div className="p-study__actions">
      <small>建议先学，仍可直接开始</small>
      {missed.map((key) => {
        const n = data.path?.items.find((a) => a.id === key)
        return n ? (
          <Link className="p-study__link" key={key} to={route(n)}>
            {n.name}
          </Link>
        ) : (
          <small key={key}>
            {data.scope?.targets.find((t) => t.id === key)?.goal ?? key} ·
            待补课
          </small>
        )
      })}
    </div>
  )
}

export function PathTopic({
  data,
  id,
  busy,
  send,
}: StudyActions & { id: string }) {
  const [params, setParams] = useSearchParams()
  const node = data.path?.items.find((n) => n.id === id)
  if (!node || node.kind === 'learn')
    return (
      <EmptyState
        title="未找到项目练习"
        message="请返回学习路线查看当前目录。"
      />
    )
  const key = params.get('step')
  if (key !== null) {
    const step = data.agenda?.steps.find(
      (s) => s.kind === 'topic' && s.lesson === id && s.item === key,
    )
    if (!step)
      return (
        <section className="c-panel p-study__intro">
          <h1>今日安排已更新</h1>
          <Link className="c-button" to="?agenda=1">
            查看最新安排
          </Link>
        </section>
      )
    async function runStep(item: string, draft?: string) {
      const attempt =
        draft ?? (await send({ action: 'openStep', item }))?.writings?.[0].id
      if (attempt) setParams({ writing: attempt })
    }
    return (
      <section className="c-panel p-study__intro">
        <small>今日安排 · {step.minutes} 分钟</small>
        <h1>{step.name}</h1>
        <p>
          {step.minutes >= 120
            ? '开始后连续计时，到时收取最后保存的稿件。'
            : '按今天安排的练习作答，交卷后逐项核对。'}
        </p>
        <Button
          variant="primary"
          loading={busy}
          onClick={() => void runStep(key, step.attempt)}
        >
          {step.attempt
            ? '继续草稿'
            : step.minutes >= 120
              ? '开始计时'
              : '开始练习'}
        </Button>
        <Link className="p-study__link" to="?agenda=1">
          返回今日安排
        </Link>
      </section>
    )
  }
  async function start(n: PathItem) {
    if (n.kind === 'learn') return
    const attempt =
      n.attempt ??
      (await send({ action: 'startTopic', lesson: n.id, kind: n.kind }))
        ?.writings?.[0].id
    if (attempt) setParams({ writing: attempt })
  }
  return (
    <section className="c-panel p-study__intro">
      <small>
        {node.area} · {formats[node.kind]} · {node.phase}
      </small>
      <h1>{node.name}</h1>
      <p>
        {node.kind === 'case'
          ? '结合场景逐项作答，再按证据核对遗漏。'
          : '沿用同一项目，写清约束、为什么这样选、如何验证。'}
      </p>
      <Prerequisites id={id} data={data} />
      <Button loading={busy} variant="primary" onClick={() => void start(node)}>
        {node.attempt ? '继续草稿' : '开始' + formats[node.kind]}
      </Button>
      <Link
        className="p-study__link"
        to={node.kind === 'case' ? '?train=case' : '?train=essay'}
      >
        查看同科练习与答卷
      </Link>
    </section>
  )
}

export function LearningPath({
  data,
  enter,
  busy,
}: StudyActions & { enter: (lesson: Lesson) => Promise<void> }) {
  const [query, setQuery] = useState('')
  const path = data.path
  if (!path) return null
  const term = query.trim().toLowerCase()
  const targets = new Map(data.scope?.targets.map((t) => [t.id, t]))
  const lessons = new Map(data.lessons.map((l) => [l.id, l]))
  const items = path.items.filter((n) => {
    const t = targets.get(n.id)
    return [
      n.id,
      n.name,
      n.area,
      n.phase,
      t?.ref,
      t?.goal,
      lessons.get(n.id)?.goal,
      data.scope?.areas.find((a) => a.id === n.area)?.name,
    ]
      .join(' ')
      .toLowerCase()
      .includes(term)
  })
  const phases = Array.from(new Set(items.map((n) => n.phase)))
  return (
    <>
      <section className="c-panel p-study__stack">
        <h2>跟做一个订单项目</h2>
        <p>
          从业务数据流到订单关系，解决超卖后再写一段项目论证。可从任意一步进入。
        </p>
        <div className="p-study__actions">
          {path.order.map((id, i) => {
            const n = path.items.find((a) => a.id === id)
            return (
              n && (
                <Link key={id} className="p-study__link" to={route(n)}>
                  {i + 1}. {n.name}
                  {n.done ? ' ✓' : ''}
                </Link>
              )
            )
          })}
        </div>
      </section>
      <section className="c-panel p-study__stack">
        <div className="p-study__row">
          <h2>按阶段学习</h2>
          <label>
            查找课程或考纲编号{' '}
            <input
              type="search"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="如 9.4、数据库"
            />
          </label>
        </div>
        {!items.length && <p>未找到匹配内容，试试其他考点或编号。</p>}
        {phases.map((phase, i) => {
          const rows = items.filter((n) => n.phase === phase)
          return (
            <details
              key={phase}
              open={!!term || rows.some((n) => n.id === path.next)}
            >
              <summary>
                {i + 1}. {phase} · {rows.filter((n) => n.done).length} /{' '}
                {rows.length}
              </summary>
              <div className="p-study__stack">
                {rows.map((n) => {
                  const l = lessons.get(n.id)
                  const state = n.done
                    ? data.progress[n.id]?.skipped
                      ? '短测跳过'
                      : l
                        ? '已学'
                        : '已作答'
                    : n.attempt
                      ? '有草稿'
                      : n.id === path.next
                        ? '推荐下一步'
                        : '待学'
                  return (
                    <div key={n.id} className="p-study__coverage">
                      <div className="p-study__row">
                        <div>
                          <small>
                            {n.area} ·{' '}
                            {targets.get(n.id)?.ref ?? formats[n.kind]} ·{' '}
                            {state}
                          </small>
                          <strong>{n.name}</strong>
                          {l && <p>{l.goal}</p>}
                        </div>
                        {l ? (
                          <Button
                            disabled={busy}
                            aria-label={'学习 ' + n.name}
                            onClick={() => void enter(l)}
                          >
                            {data.current === n.id ? '继续学习' : '学习'}
                          </Button>
                        ) : (
                          <Link className="c-button" to={route(n)}>
                            {formats[n.kind]}
                          </Link>
                        )}
                      </div>
                      <Prerequisites data={data} id={n.id} />
                    </div>
                  )
                })}
              </div>
            </details>
          )
        })}
      </section>
    </>
  )
}
