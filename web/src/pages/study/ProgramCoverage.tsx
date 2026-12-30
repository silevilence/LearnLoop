import { useState } from 'react'
import { Link } from 'react-router-dom'
import type { ProgressRow, Scope, Target } from '../../types/analyst'
import type { Study } from '../../types/study'

export function ProgramCoverage({
  data,
  scope,
  rows,
}: {
  data: Study
  scope: Scope
  rows: ProgressRow[]
}) {
  const [area, setArea] = useState('')
  const [filter, setFilter] = useState('all')
  const [opened, setOpened] = useState(false)
  const byId = new Map(rows.map((r) => [r.id, r]))
  function matches(t: Target) {
    const r = byId.get(t.id)
    if (area && area !== t.area) return false
    if (filter === 'gap') return !!r?.gaps?.length || !r
    if (filter === 'pending') return !!r?.pending
    if (filter === 'due') return !!r?.scheduled
    if (filter === 'learn') return !r?.studied
    return true
  }
  const visible = opened ? scope.targets.filter(matches) : []
  function count(name: string, key: keyof ProgressRow) {
    return (
      <span>
        {name} {rows.filter((r) => r[key]).length} / {scope.targets.length}
      </span>
    )
  }
  return (
    <section className="c-panel p-study__stack">
      <h2>考纲与进度</h2>
      <div className="p-study__actions">
        {count('公开对照', 'aligned')}
        {count('正式核页', 'verified')}
        {count('可学', 'learnable')}
        {count('可练', 'practice')}
      </div>
      <div className="p-study__actions">
        {count('已学', 'studied')}
        {count('独立答对', 'passed')}
        <span>待复习 {rows.filter((r) => r.scheduled).length} 项</span>
        <span>
          主观待评 {rows.reduce((n, r) => n + (r.pending ?? 0), 0)} 点
        </span>
      </div>
      <small>
        按公开目录拆分教学目标，正式版页码待核。已学按标记学完或主观作答后核对计。独立答对只统计无提示的客观题，不含订正。
      </small>
      <details onToggle={(e) => setOpened(e.currentTarget.open)}>
        <summary>查看每个目标</summary>
        {opened && (
          <div className="p-study__stack">
            <div className="p-study__actions">
              <select
                aria-label="选择考纲领域"
                value={area}
                onChange={(e) => setArea(e.target.value)}
              >
                <option value="">全部领域</option>
                {scope.areas.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.id} · {a.name}
                  </option>
                ))}
              </select>
              <select
                aria-label="筛选进度"
                value={filter}
                onChange={(e) => setFilter(e.target.value)}
              >
                <option value="all">全部状态</option>
                <option value="gap">缺少内容</option>
                <option value="learn">未学完</option>
                <option value="due">待复习</option>
                <option value="pending">主观待评</option>
              </select>
              <small>{visible.length} 项</small>
            </div>
            {!visible.length && <p>没有匹配的目标。</p>}
            {visible.map((t) => (
              <TargetDetails
                key={t.id}
                data={data}
                target={t}
                row={byId.get(t.id)}
              />
            ))}
          </div>
        )}
      </details>
    </section>
  )
}

function TargetDetails({
  data,
  target: t,
  row: r,
}: {
  data: Study
  target: Target
  row?: ProgressRow
}) {
  const [show, setShow] = useState(false)
  const l = data.lessons.find((a) => a.id === t.id)
  if (!r) return <p>{t.goal} · 待补</p>
  const links = r.bindings ?? []
  return (
    <details
      className="p-study__coverage"
      onToggle={(e) => setShow(e.currentTarget.open)}
    >
      <summary>
        <span>
          {t.area} · {t.ref} · {t.goal}
        </span>{' '}
        · {r.studied ? '已学' : '待学'}
        {r.passed ? ' · 独立答对' : ''}
        {r.gaps?.length ? ' · 有缺口' : ''}
      </summary>
      {show && (
        <div className="p-study__stack">
          <small>
            教程第 2 版 {t.textbook} ·{' '}
            {t.page ? '考纲第 ' + t.page + ' 页' : '考纲页码待核'}
            {r.scheduled ? ' · 复习 ' + r.scheduled : ''}
            {r.pending ? ' · 待评 ' + r.pending + ' 点' : ''}
          </small>
          {r.gaps?.length && <p>待补内容 · {r.gaps.join('、')}</p>}
          {l && (
            <div className="p-study__row">
              <Link className="p-study__link" to={'?lesson=' + t.id}>
                {l.title}
              </Link>
              <span>
                题号 {r.questions?.join('、') || '待补'} · 独立变式{' '}
                {r.variants ?? 0} 道
              </span>
            </div>
          )}
          {Array.from(new Set(links.map((a) => a.topic))).map((id) => {
            const topic = data.topics?.find((v) => v.id === id)
            const parts = links.filter((b) => b.topic === id)
            return (
              <Link key={id} className="p-study__link" to={'?topic=' + id}>
                {topic?.title ?? id} ·{' '}
                {topic?.kind === 'case'
                  ? '小问 ' + parts.map((b) => b.part).join('、')
                  : '评分点 ' + parts.map((b) => b.point).join('、')}
              </Link>
            )
          })}
          {data.history
            .filter((a) => a.lesson === t.id)
            .map((a) => (
              <Link className="p-study__link" key={a.id} to={'?answer=' + a.id}>
                {a.date} · {a.question.id} · {a.question.prompt}
              </Link>
            ))}
          {r.written?.map((id) => {
            const w = data.writings?.find((a) => a.id === id)
            return (
              w && (
                <Link className="p-study__link" key={id} to={'?writing=' + id}>
                  {w.submitted} · {w.title} ·{' '}
                  {w.items
                    .flatMap((i) => i.points ?? [])
                    .filter((p) => p.target === t.id)
                    .map((p) => p.name)
                    .join('、')}
                </Link>
              )
            )
          })}
        </div>
      )}
    </details>
  )
}
