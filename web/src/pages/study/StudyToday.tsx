import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { studyApi, type TodayStudy } from '../../api/study'
import { ErrorBanner } from '../../components/ui/ErrorBanner'

function itemLink(item: TodayStudy) {
  const query =
    item.mode === 'resume'
      ? { answer: item.attempt ?? '' }
      : item.mode === 'review'
        ? { review: item.lesson }
        : { lesson: item.lesson }
  return (
    '/tasks/' +
    encodeURIComponent(item.taskId) +
    '/study?' +
    new URLSearchParams(Object.entries(query))
  )
}
export function StudyToday() {
  const [items, setItems] = useState<TodayStudy[]>()
  const [error, setError] = useState(false)
  const [cycle, setCycle] = useState(0)
  useEffect(() => {
    let active = true
    setError(false)
    studyApi
      .today()
      .then((list) => {
        if (active) setItems(list)
      })
      .catch(() => {
        if (active) setError(true)
      })
    return () => {
      active = false
    }
  }, [cycle])
  if (error)
    return (
      <ErrorBanner
        message="互动课程暂时加载失败，其他待办仍可使用。"
        onRetry={() => setCycle((n) => n + 1)}
      />
    )
  if (!items)
    return <div className="c-skeleton" aria-label="正在加载复习安排" />
  if (!items.length) return null
  return (
    <section className="c-panel p-study__stack">
      <h2>互动学习</h2>
      {items.map((item) => (
        <div className="p-study__row" key={item.taskId}>
          <div>
            <small>
              {item.title}
              {item.count > 0 ? ' · 到期 ' + item.count + ' 组' : ''}
            </small>
            <strong>{item.name}</strong>
          </div>
          <Link className="c-button c-button--primary" to={itemLink(item)}>
            {item.mode === 'resume'
              ? '继续未交题'
              : item.mode === 'review'
                ? '去复测'
                : '进入课程'}
          </Link>
        </div>
      ))}
    </section>
  )
}
