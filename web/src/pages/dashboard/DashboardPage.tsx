import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { learningApi, StudyTask } from '../../api/learning'
import { EmptyState } from '../../components/ui/EmptyState'
import { ErrorBanner } from '../../components/ui/ErrorBanner'

export function DashboardPage() {
  const [tasks, setTasks] = useState<StudyTask[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string>()
  async function load() {
    try {
      setLoading(true)
      setError(undefined)
      setTasks(await learningApi.listTasks())
    } catch (caught) {
      setError(messageOf(caught))
    } finally {
      setLoading(false)
    }
  }
  useEffect(() => {
    void load()
  }, [])
  const activeTasks = tasks.filter((task) => task.status === 'in_progress')
  const checkedIn = tasks.filter((task) => task.checkedInToday).length
  return (
    <div className="p-dashboard">
      <header className="p-dashboard__heading">
        <div>
          <p className="p-eyebrow">LEARNLOOP · 今日学习桌</p>
          <h1>学习，不该淹没在管理里。</h1>
        </div>
        <time>
          {new Intl.DateTimeFormat('zh-CN', { dateStyle: 'full' }).format(
            new Date(),
          )}
        </time>
      </header>
      {error && (
        <ErrorBanner
          message={error}
          onDismiss={() => setError(undefined)}
          onRetry={() => void load()}
        />
      )}
      {loading ? (
        <DashboardSkeleton />
      ) : (
        <div className="p-dashboard__grid">
          <section className="p-dashboard__primary">
            <div className="p-section-heading">
              <div>
                <p className="p-eyebrow">今天的节奏</p>
                <h2>待办与进行中的任务</h2>
              </div>
              <Link className="c-button c-button--primary" to="/tasks">
                管理任务
              </Link>
            </div>
            {activeTasks.length ? (
              <div className="p-dashboard__task-list">
                {activeTasks.map((task) => (
                  <Link
                    className="p-dashboard__task"
                    key={task.id}
                    to={`/tasks/${task.id}`}
                  >
                    <span className={task.checkedInToday ? 'is-complete' : ''}>
                      {task.checkedInToday ? '✓' : '→'}
                    </span>
                    <div>
                      <strong>{task.title}</strong>
                      <small>
                        {task.checkedInToday
                          ? '今天已打卡，继续保持。'
                          : task.description ||
                            '还没有目标说明，进来写下这一阶段的方向。'}
                      </small>
                    </div>
                  </Link>
                ))}
              </div>
            ) : (
              <EmptyState
                action={
                  <Link className="c-button c-button--primary" to="/tasks">
                    创建第一个任务
                  </Link>
                }
                message="先写下一个清晰的学习目标，再慢慢把它完成。"
                title="今天还没有进行中的任务"
              />
            )}
          </section>
          <aside className="p-dashboard__aside">
            <section>
              <p className="p-eyebrow">学习概览</p>
              <div className="p-stat-grid">
                <Stat label="进行中" value={activeTasks.length} />
                <Stat label="今日打卡" value={`${checkedIn}/${tasks.length}`} />
                <Stat
                  label="已完成"
                  value={tasks.length - activeTasks.length}
                />
              </div>
            </section>
            <section className="p-dashboard__note">
              <p className="p-eyebrow">小提示</p>
              <p>
                任务、教材和笔记都在同一个学习工作区。完成一篇笔记，也会为对应任务留下今天的打卡。
              </p>
            </section>
          </aside>
        </div>
      )}
    </div>
  )
}
function Stat({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="c-stat-card">
      <strong>{value}</strong>
      <span>{label}</span>
    </div>
  )
}
function DashboardSkeleton() {
  return (
    <div className="p-dashboard__grid" aria-label="正在加载看板">
      <section className="c-skeleton c-skeleton--large" />
      <aside className="c-skeleton c-skeleton--side" />
    </div>
  )
}
function messageOf(error: unknown) {
  return error instanceof Error
    ? error.message
    : '暂时无法加载内容，请稍后重试。'
}
