import { Link, useParams, useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { ErrorBanner } from '../../components/ui/ErrorBanner'
import { EmptyState } from '../../components/ui/EmptyState'
import { useStudy, type StudyActions } from './useStudy'
import type { Lesson } from '../../api/study'
import { LessonLab } from './LessonLab'

export function StudyPage() {
  const { taskId = '' } = useParams()
  return <Workspace key={taskId} taskId={taskId} />
}

function Workspace({ taskId }: { taskId: string }) {
  const { data, error, busy, send, retry } = useStudy(taskId)
  const [params] = useSearchParams()
  const lesson = data?.lessons.find((l) => l.id === params.get('lesson'))
  const actions = data && { data, busy, send }
  return (
    <div className="p-study">
      <nav aria-label="课程位置">
        <Link to={'/tasks/' + taskId}>← {data?.title || '返回任务'}</Link>
        {lesson && <Link to={'/tasks/' + taskId + '/study'}>学习路线</Link>}
      </nav>
      {error ? (
        <ErrorBanner message={error} onRetry={retry} />
      ) : !actions ? (
        <div
          className="c-skeleton c-skeleton--large"
          aria-label="正在加载课程"
        />
      ) : !actions.data.course ? (
        <section className="c-panel p-study__intro">
          <small>互动学习 · 系统分析师</small>
          <h1>从一张图，学会找瓶颈</h1>
          <p>
            动手改变条件，看看结果为什么会变。做错的题可以回到原图，隔天再换题练习。
          </p>
          <Button
            loading={busy}
            variant="primary"
            onClick={() =>
              void send(
                { action: 'enroll', course: 'analyst' },
                '已加入学习路线',
              )
            }
          >
            选用系统分析师课程
          </Button>
        </section>
      ) : lesson ? (
        <LessonView key={lesson.id} {...actions} lesson={lesson} />
      ) : (
        <CourseList {...actions} />
      )}
    </div>
  )
}

function CourseList({ data, busy, send }: StudyActions) {
  const [, setParams] = useSearchParams()
  const read = data.lessons.filter((l) => data.progress[l.id]?.read).length
  return (
    <>
      <section className="c-panel p-study__intro">
        <small>
          系统分析师 · 已学 {read} / {data.lessons.length} 节
        </small>
        <h1>学习路线</h1>
        <p>按已收录的小节统计，学完后可以继续做题。</p>
      </section>
      {!data.lessons.length && (
        <EmptyState title="还没有课程" message="添加第一课后就可以开始学习。" />
      )}
      {data.lessons.map((l) => (
        <section className="c-panel p-study__row" key={l.id}>
          <div>
            <small>
              {l.chapter} · {data.progress[l.id]?.read ? '已学' : '待学'}
            </small>
            <h2>
              <button
                type="button"
                disabled={busy}
                onClick={() => void enter(l)}
              >
                {l.title}
              </button>
            </h2>
            <p>{l.goal}</p>
          </div>
          <Button
            variant={data.current === l.id ? 'primary' : 'secondary'}
            disabled={busy}
            onClick={() => void enter(l)}
          >
            {data.current === l.id ? '继续学习' : '开始学习'}
          </Button>
        </section>
      ))}
      <Link className="p-study__link" to={'/tasks/' + data.taskId}>
        查看任务的教材与笔记 →
      </Link>
    </>
  )
  async function enter(l: Lesson) {
    const p = data.progress[l.id]
    if (
      data.current === l.id ||
      (await send({
        action: 'position',
        lesson: l.id,
        step: p?.step || 'intro',
        params: p?.params,
      }))
    )
      setParams({ lesson: l.id })
  }
}

function LessonView({
  lesson,
  data,
  busy,
  send,
}: StudyActions & { lesson: Lesson }) {
  const p = data.progress[lesson.id]
  const [, setParams] = useSearchParams()
  return (
    <>
      <section className="c-panel p-study__intro">
        <small>{lesson.chapter}</small>
        <h1>{lesson.title}</h1>
        <p>{lesson.goal}</p>
      </section>
      <section className="c-panel p-study__stack">
        <h2>先想一想</h2>
        <p>{lesson.body}</p>
        <LessonLab lesson={lesson} data={data} send={send} busy={busy} />
        <small>
          {lesson.source} · 第 {lesson.version} 版
        </small>
        <div className="p-study__actions">
          <Button onClick={() => setParams({})}>回到目录</Button>
          {p?.read ? (
            <span className="c-tag">已学 · 待练</span>
          ) : (
            <Button
              variant="primary"
              loading={busy}
              onClick={() =>
                void send(
                  { action: 'read', lesson: lesson.id },
                  '已记下学习进度',
                )
              }
            >
              标记学完
            </Button>
          )}
        </div>
      </section>
    </>
  )
}
