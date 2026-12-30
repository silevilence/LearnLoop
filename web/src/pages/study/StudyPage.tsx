import { answerOutcome } from '../../utils/answerLabels'
import { useLayoutEffect } from 'react'
import { LearningPath, PathTopic, Prerequisites } from './LearningPath'
import { CourseHeader, CourseResources } from './CourseHeader'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { ErrorBanner } from '../../components/ui/ErrorBanner'
import { EmptyState } from '../../components/ui/EmptyState'
import { useStudy, type StudyActions } from './useStudy'
import type { Lesson } from '../../types/study'
import { LessonLab } from './LessonLab'
import { Mistakes } from './Mistakes'
import { ReviewPanel } from './ReviewPanel'
import { RetentionReport } from './RetentionReport'
import { Coverage } from './Coverage'
import { WritingPage, WritingList } from './WritingPage'
import { EssayList } from './EssayList'
import { DailyReport } from './DailyReport'
import { DailyPanel } from './DailyPanel'
import { GoalPanel } from './GoalPanel'
import { AuthorPage } from './AuthorPage'
import { ImportPage } from './ImportPage'
import { SittingPage } from './SittingPage'
import { ExamPage } from './ExamPage'
import { LessonImage } from './LessonImage'
import { AnswerPage, PracticeButton } from './AnswerPage'

export function StudyPage() {
  const { taskId = '' } = useParams()
  return <Workspace key={taskId} taskId={taskId} />
}

function Workspace({ taskId }: { taskId: string }) {
  const { data, error, busy, send, retry } = useStudy(taskId)
  const [params, setParams] = useSearchParams()
  const active = data?.simulation?.active?.id
  useLayoutEffect(() => {
    if (active && params.get('exam') !== active)
      setParams({ exam: active }, { replace: true })
  }, [active, params, setParams])
  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0
  }, [params])
  const lesson = data?.lessons.find((l) => l.id === params.get('lesson'))
  const actions = data && { data, busy, send }
  return (
    <div className="p-study">
      <nav aria-label="课程位置">
        <Link to={'/tasks/' + taskId}>← {data?.title || '返回任务'}</Link>
        {!data?.simulation?.active && params.has('fromExam') && (
          <Link to={'?exam=' + params.get('fromExam')}>返回三科回顾</Link>
        )}
        {params.size > 0 && !data?.exam && !data?.simulation?.active && (
          <Link to={'/tasks/' + taskId + '/study'}>学习路线</Link>
        )}
      </nav>
      {error ? (
        <ErrorBanner message={error} onRetry={retry} />
      ) : !actions ? (
        <div
          className="c-skeleton c-skeleton--large"
          aria-label="正在加载课程"
        />
      ) : data?.simulation?.active ? (
        <SittingPage
          {...actions}
          active={data.simulation.active}
          key={data.simulation.active.id + data.simulation.active.phase}
        />
      ) : data?.exam || (params.has('exam') && data?.course === 'analyst') ? (
        <ExamPage {...actions} />
      ) : params.has('create') ? (
        <AuthorPage {...actions} />
      ) : !actions.data.course ? (
        <section className="c-panel p-study__intro">
          <small>互动学习 · 系统分析师</small>
          <h1>选择学习路线</h1>
          <p>
            系统分析师三科备考使用公开考纲目录，保留学习记录和答卷，可随时切换回基础路线。
          </p>
          <Button
            loading={busy}
            variant="primary"
            onClick={() => void send({ action: 'prepare' }, '已加入三科备考')}
          >
            开始系统分析师三科备考
          </Button>
          <p>
            动手改变条件，看看结果为什么会变。做错的题可以回到原图，隔天再换题练习。
          </p>
          <Button
            loading={busy}
            variant="secondary"
            onClick={() =>
              void send(
                { action: 'enroll', course: 'analyst' },
                '已加入学习路线',
              )
            }
          >
            选用系统分析师课程
          </Button>
          <Link className="c-button" to="?create=1">
            自建课程
          </Link>
        </section>
      ) : params.has('report') && actions.data.daily ? (
        <DailyReport
          {...actions}
          day={params.get('report') || actions.data.today}
        />
      ) : params.has('bank') ? (
        <ImportPage {...actions} />
      ) : params.has('topic') ? (
        <PathTopic {...actions} id={params.get('topic')!} />
      ) : params.has('writing') ? (
        <WritingPage
          {...actions}
          id={params.get('writing')!}
          key={params.get('writing')}
        />
      ) : params.get('train') === 'essay' ? (
        <EssayList {...actions} />
      ) : params.has('train') ? (
        <WritingList {...actions} />
      ) : params.has('answer') ? (
        <AnswerPage
          {...actions}
          id={params.get('answer')!}
          key={params.get('answer')}
        />
      ) : params.has('mistakes') ? (
        <Mistakes {...actions} />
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
  return (
    <>
      <CourseHeader data={data} busy={busy} send={send} enter={enter} />
      <DailyPanel data={data} busy={busy} send={send} />
      {!!data.lessons.length && (
        <div className="p-study__plan">
          <ReviewPanel data={data} busy={busy} send={send} />
          <GoalPanel data={data} busy={busy} send={send} />
        </div>
      )}
      <RetentionReport data={data} />
      {data.scope && <Coverage data={data} />}
      <CourseResources taskId={data.taskId} />
      {!data.lessons.length && (
        <EmptyState title="还没有课程" message="添加第一课后就可以开始学习。" />
      )}
      {data.path ? (
        <LearningPath data={data} busy={busy} send={send} enter={enter} />
      ) : (
        data.lessons.map((l) => (
          <section className="c-panel p-study__row" key={l.id}>
            <div>
              <small>
                {l.chapter} ·{' '}
                {data.progress[l.id]?.read
                  ? '已学'
                  : data.progress[l.id]?.skipped
                    ? '短测跳过'
                    : '待学'}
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
            {!data.open && (
              <PracticeButton
                data={data}
                busy={busy}
                send={send}
                lesson={l.id}
              />
            )}
          </section>
        ))
      )}
      {data.history?.length > 0 && (
        <details className="c-panel">
          <summary>作答历史 · {data.history.length} 次</summary>
          {data.history.map((a) => (
            <p key={a.id}>
              <Link className="p-study__link" to={'?answer=' + a.id}>
                {a.date} · {answerOutcome(a)} · {a.question.prompt}
              </Link>
            </p>
          ))}
        </details>
      )}
      {!data.scope && data.course === 'analyst' && <Coverage data={data} />}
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
        <Prerequisites data={data} id={lesson.id} />
      </section>
      <section className="c-panel p-study__stack">
        <h2>{lesson.warmup?.id ? '先想一想' : '本节内容'}</h2>
        <p>{lesson.body}</p>
        {lesson.image && <LessonImage lesson={lesson} />}
        {lesson.link && (
          <a
            href={lesson.link}
            target="_blank"
            rel="noreferrer"
            className="p-study__link"
          >
            打开参考资料 ↗
          </a>
        )}
        <LessonLab lesson={lesson} data={data} send={send} busy={busy} />
        <small>
          {lesson.source} · 第 {lesson.version} 版
        </small>
        <div className="p-study__actions">
          <Button onClick={() => setParams({})}>回到目录</Button>
          {p?.read ? (
            <span className="c-tag">
              {data.history?.some(
                (a) =>
                  a.lesson === lesson.id && !a.hinted && a.mode === 'first',
              )
                ? '已学 · 已练'
                : '已学 · 待练'}
            </span>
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
          <PracticeButton
            data={data}
            busy={busy}
            send={send}
            lesson={lesson.id}
          />
        </div>
      </section>
    </>
  )
}
