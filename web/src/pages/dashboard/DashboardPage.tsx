import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { learningApi, StudyTask } from '../../api/learning'
import { practiceApi, PracticeTodo } from '../../api/practice'
import { runLink, useTodos } from '../../components/practice/useTodos'
import { EmptyState } from '../../components/ui/EmptyState'
import { ErrorBanner } from '../../components/ui/ErrorBanner'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { Icon } from '../../components/ui/Icon'
import { useToast } from '../../components/ui/useToast'
import { StudyLandscape } from './StudyLandscape'
import { StudyToday } from '../study/StudyToday'

export function DashboardPage() {
  const pending = useTodos()
  const [tasks, setTasks] = useState<StudyTask[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string>()
  const [ignore, setIgnore] = useState<PracticeTodo>()
  const [busy, setBusy] = useState<string>()
  const { pushToast } = useToast()
  async function load() {
    try {
      setLoading(true)
      setError(undefined)
      setTasks(await learningApi.listTasks())
    } catch (e) {
      setError(messageOf(e))
    } finally {
      setLoading(false)
    }
  }
  useEffect(() => {
    void load()
  }, [])
  async function skip(todo: PracticeTodo) {
    try {
      setBusy(todo.instance.id)
      await practiceApi.ignore(todo.instance.id)
      setIgnore(undefined)
      pending.refresh()
      pushToast('已忽略本次练习', 'success')
    } catch (e) {
      pushToast(messageOf(e), 'error')
    } finally {
      setBusy(undefined)
    }
  }
  async function checkIn(id: string) {
    try {
      setBusy(id)
      await learningApi.checkIn([id])
      setTasks((items) =>
        items.map((t) => (t.id === id ? { ...t, checkedInToday: true } : t)),
      )
      pushToast('已完成今日打卡', 'success')
    } catch (e) {
      pushToast(messageOf(e), 'error')
    } finally {
      setBusy(undefined)
    }
  }
  const active = tasks.filter((t) => t.status === 'in_progress')
  const checked = active.filter((t) => t.checkedInToday).length
  const overdue = pending.todos.filter((t) => t.overdue)
  const today = pending.todos.filter((t) => !t.overdue)
  const first = !tasks.length && !pending.todos.length
  if (loading || (pending.loading && !pending.todos.length))
    return (
      <div className="p-dashboard__grid" aria-label="正在加载看板">
        <section className="c-skeleton c-skeleton--large" />
        <aside className="c-skeleton c-skeleton--side" />
      </div>
    )
  return (
    <div className="p-dashboard">
      {error && (
        <ErrorBanner
          message={error}
          onDismiss={() => setError(undefined)}
          onRetry={() => void load()}
        />
      )}
      <header className="p-dashboard__heading">
        <StudyLandscape />
        <div>
          <time>
            <Icon name="calendar" size={16} />
            {new Intl.DateTimeFormat('zh-CN', { dateStyle: 'full' }).format(
              new Date(),
            )}
          </time>
          <h1>今日学习</h1>
          <div className="p-dashboard__stats">
            <span>
              <strong>{pending.error ? '—' : pending.todos.length}</strong>
              待练习
            </span>
            <span>
              <strong>{active.length}</strong>进行中
            </span>
            <span>
              <strong>{tasks.length - active.length}</strong>已完成任务
            </span>
          </div>
        </div>
      </header>
      {active.some((t) => t.studyEnabled) && <StudyToday />}
      {first && !pending.error && !error ? (
        <section className="c-panel">
          <EmptyState
            title="今天还没有进行中的任务"
            message="先创建一个学习任务，再添加教材、记录笔记或安排练习。"
            action={
              <Link className="c-button c-button--primary" to="/tasks?new=1">
                <Icon name="plus" />
                创建第一个任务
              </Link>
            }
          />
        </section>
      ) : (
        <div className="p-dashboard__grid">
          <section className="c-panel">
            <div className="p-section-heading">
              <h2>
                <Icon name="tasks" size={22} />
                待办练习
              </h2>
              <Link className="c-inline" to="/tasks">
                管理练习
                <Icon name="next" size={15} />
              </Link>
            </div>
            {pending.error ? (
              <ErrorBanner message={pending.error} onRetry={pending.refresh} />
            ) : !pending.todos.length ? (
              <EmptyState
                icon={<Icon name="check" size={25} />}
                title="今天没有待办练习"
                message="可以去任务里安排下次复习，或继续写笔记。"
              />
            ) : (
              [overdue, today].map(
                (items, index) =>
                  items.length > 0 && (
                    <div key={index}>
                      {overdue.length > 0 && (
                        <h3 className={index ? '' : 'is-overdue'}>
                          {index ? '今天' : '逾期'} · {items.length}
                        </h3>
                      )}
                      {items.map((todo) => {
                        const { instance, practice } = todo
                        const table = practice.type === 'table'
                        return (
                          <article
                            key={instance.id}
                            className="p-dashboard__todo"
                          >
                            <span
                              className={
                                'p-todo-icon ' + (table ? '' : 'is-offline')
                              }
                            >
                              <Icon size={21} name={table ? 'table' : 'pen'} />
                            </span>
                            <Link
                              className="p-dashboard__name"
                              to={'/practices/' + practice.id}
                            >
                              <strong>{practice.title}</strong>
                              <small>
                                {todo.overdue && (
                                  <span className="is-overdue">
                                    {instance.scheduledDate} ·{' '}
                                  </span>
                                )}
                                {table ? '填表' : '线下'} ·{' '}
                                {tasks.find((t) => t.id === practice.taskId)
                                  ?.title ?? '学习任务'}
                              </small>
                            </Link>
                            <div className="p-dashboard__actions">
                              <Link
                                className="c-button c-button--start"
                                to={runLink(todo)}
                              >
                                <Icon name="play" size={13} />
                                {instance.timerStatus
                                  ? '继续'
                                  : todo.overdue
                                    ? '补做'
                                    : '开始'}
                              </Link>
                              <Button
                                disabled={!!busy || pending.loading}
                                onClick={() => setIgnore(todo)}
                                variant="ghost"
                              >
                                忽略
                              </Button>
                            </div>
                          </article>
                        )
                      })}
                    </div>
                  ),
              )
            )}
          </section>
          <aside className="c-panel">
            <div className="p-section-heading">
              <h2>
                <Icon name="check" size={21} />
                今日打卡
              </h2>
              <Link className="c-inline" to="/tasks?new=1">
                <Icon name="plus" size={16} />
                新建任务
              </Link>
            </div>
            {active.length ? (
              <>
                <div className="p-check-progress">
                  <span>进行中的任务</span>
                  <strong>
                    {checked} / {active.length}
                  </strong>
                  <progress
                    aria-label="今日打卡进度"
                    max={active.length}
                    value={checked}
                  />
                </div>
                {active.map((t) => (
                  <div className="p-dashboard__task" key={t.id}>
                    <Link to={'/tasks/' + t.id}>{t.title}</Link>
                    {t.checkedInToday ? (
                      <span className="c-inline">
                        <Icon name="check" size={16} />
                        已打卡
                      </span>
                    ) : (
                      <Button
                        loading={busy === t.id}
                        disabled={!!busy}
                        onClick={() => void checkIn(t.id)}
                      >
                        打卡
                      </Button>
                    )}
                  </div>
                ))}
              </>
            ) : (
              <EmptyState
                title="还没有进行中的任务"
                message="创建任务后，就能在这里打卡。"
              />
            )}
            <Link className="p-dashboard__more" to="/tasks">
              查看全部任务
              <Icon name="next" size={16} />
            </Link>
          </aside>
        </div>
      )}
      {ignore && (
        <ConfirmDialog
          loading={!!busy}
          title="忽略这次练习？"
          description={
            '「' +
            ignore.practice.title +
            '」将从待办移除，记录会保留，无法撤销。'
          }
          actionLabel="确认忽略"
          onCancel={() => setIgnore(undefined)}
          onConfirm={() => void skip(ignore)}
        />
      )}
    </div>
  )
}
function messageOf(error: unknown) {
  return error instanceof Error ? error.message : '操作失败，请稍后重试。'
}
