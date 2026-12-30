import { useState } from 'react'
import { Link } from 'react-router-dom'
import type { Answer, Study } from '../../types/study'
import { reviewStats } from '../../utils/reviewStats'
import { answerMode } from '../../utils/answerLabels'

const countRight = (items: Answer[]) => items.filter((a) => a.correct).length
export function ReviewHistory({ data }: { data: Study }) {
  const [area, setArea] = useState('')
  const [filter, setFilter] = useState('all')
  const s = reviewStats(data, area)
  const passed = countRight(s.fresh)
  const included = (id: string) =>
    filter === 'all' ||
    (filter === 'frequent' && s.frequent.includes(id)) ||
    (filter === 'relapse' && s.relapses.includes(id)) ||
    (filter === 'due' && s.incomplete.includes(id))
  const groups = Array.from(s.groups).filter(([id]) => included(id))
  const title = (id: string) =>
    data.lessons.find((l) => l.id === id)?.title ?? id
  const mode = (a: Answer) =>
    s.fresh.includes(a)
      ? '独立复测'
      : s.corrections.includes(a)
        ? '当天订正'
        : s.repeats.includes(a)
          ? '旧题复测'
          : answerMode(a)
  return (
    <details className="c-panel">
      <summary>
        复习效果 ·{' '}
        {s.fresh.length
          ? '独立新题通过 ' + passed + ' / ' + s.fresh.length
          : '暂无到期独立样本'}
      </summary>
      <div className="p-study__stack">
        <div className="p-study__actions">
          <label>
            筛选复习领域{' '}
            <select value={area} onChange={(e) => setArea(e.target.value)}>
              <option value="">全部领域</option>
              {data.scope?.areas
                .filter((a) => a.subject === 'knowledge')
                .map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.name}
                  </option>
                ))}
            </select>
          </label>
          <label>
            查看记录{' '}
            <select value={filter} onChange={(e) => setFilter(e.target.value)}>
              <option value="all">全部考点</option>
              <option value="frequent">反复出错</option>
              <option value="relapse">订正后又错</option>
              <option value="due">到期未完成</option>
            </select>
          </label>
        </div>
        <p>
          独立首答正确 {countRight(s.first)} / {s.first.length} · 当天订正正确{' '}
          {countRight(s.corrections)} / {s.corrections.length} · 旧题复测{' '}
          {s.repeats.length} 次
        </p>
        <p>
          反复出错 {s.frequent.length} 个考点 · 到期未完成 {s.incomplete.length}{' '}
          个考点
        </p>
        <small>
          独立新题仅统计跨日到期后未看提示的复测，重做单列。点答卷可回到原题和课堂。
        </small>
        {groups.map(([id, attempts]) => (
          <div className="p-study__stack" key={id}>
            <strong>
              {title(id)}
              {s.relapses.includes(id) ? ' · 当天改对，次日仍错' : ''}
              {s.incomplete.includes(id) ? ' · 到期待做' : ''}
            </strong>
            <div className="p-study__actions">
              {attempts.map((a) => (
                <Link
                  className="p-study__link"
                  key={a.id}
                  to={'?answer=' + a.id}
                >
                  {a.date} · {mode(a)} · {a.correct ? '正确' : '错误'}
                </Link>
              ))}
            </div>
          </div>
        ))}
        {!groups.length && <p>没有符合条件的答卷。</p>}
      </div>
    </details>
  )
}
