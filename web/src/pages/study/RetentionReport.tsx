import { ReviewHistory } from './ReviewHistory'
import { Link } from 'react-router-dom'
import type { Answer, Study } from '../../types/study'
import { retention } from '../../utils/retention'

function RecordLink({ label, answer }: { label: string; answer?: Answer }) {
  if (!answer) return <span>{label}</span>
  return (
    <Link className="p-study__link" to={'?answer=' + answer.id}>
      {label} · {answer.correct ? '对' : '错'}
      {answer.hinted ? '（看过提示）' : ''}
    </Link>
  )
}

export function RetentionReport({ data }: { data: Study }) {
  if (data.scope) return <ReviewHistory data={data} />
  const { rows, sample, passed, incomplete, late, repeated } = retention(
    data.history ?? [],
    data.today,
  )
  if (!rows.length) return null
  return (
    <details className="c-panel">
      <summary>
        隔日复盘 ·{' '}
        {sample
          ? '通过率 ' + Math.round((100 * passed) / sample) + '%'
          : '暂无有效样本'}{' '}
        · 已交 {sample} 组 · 未完成 {incomplete} 组
      </summary>
      <p>
        每个考点只看首答错误后的第一次复测。仅统计隔日无提示提交的新题，通过{' '}
        {passed} / {sample} 组。逾期补交 {late} 组，旧题重练 {repeated}{' '}
        组，另列不计入通过率。
      </p>
      {rows.map(({ first, correction, review, label, relapse }) => (
        <div className="p-study__stack" key={first.id}>
          <strong>
            {data.lessons.find((l) => l.id === first.lesson)?.title} ·{' '}
            {first.date}
            {relapse ? ' · 当天改对，隔日仍错' : ''}
          </strong>
          <div className="p-study__actions">
            <RecordLink label="独立首答" answer={first} />
            <RecordLink
              label={correction ? '当天订正' : '当天未订正'}
              answer={correction}
            />
            <RecordLink label={label} answer={review} />
          </div>
        </div>
      ))}
    </details>
  )
}
