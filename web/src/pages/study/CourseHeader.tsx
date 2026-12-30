import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { Icon } from '../../components/ui/Icon'
import type { Lesson } from '../../types/study'
import type { StudyActions } from './useStudy'
import { MixedButton } from './AnswerPage'
import { Diagram } from './Experiment'
import { NotePicker } from './NotePicker'

export function CourseHeader({
  data,
  busy,
  send,
  enter,
}: StudyActions & {
  enter: (lesson: Lesson) => Promise<void>
}) {
  const [, setParams] = useSearchParams()
  const read = data.lessons.filter((l) => data.progress[l.id]?.read).length
  const next = data.lessons.find((l) => l.id === data.nextLesson)
  const analyst = data.course === 'analyst'
  return (
    <section className="c-panel p-study__overview">
      <div className="p-study__lead">
        <div className="p-study__stack">
          <small>
            {analyst ? '系统分析师' : data.title} · 已学 {read} /{' '}
            {data.lessons.length} 节
          </small>
          <h1>学习路线</h1>
          {data.lessons.length > 0 && (
            <progress
              aria-label="已学小节"
              max={data.lessons.length}
              value={read}
            />
          )}
          {next && <p>{next.goal}</p>}
          <div className="p-study__actions">
            {data.open ? (
              <Button
                variant="primary"
                onClick={() => setParams({ answer: data.open!.id })}
              >
                <Icon name="play" size={15} />
                继续答题
              </Button>
            ) : (
              next && (
                <Button
                  variant="primary"
                  loading={busy}
                  onClick={() => void enter(next)}
                >
                  <Icon name="play" size={15} />
                  {data.current === next.id ? '继续学习' : '开始学习'} ·{' '}
                  {next.title}
                </Button>
              )
            )}
            <Link className="c-button" to="?mistakes=all">
              <Icon name="repeat" size={16} />
              错题本
            </Link>
          </div>
        </div>
        {next?.warmup?.params && (
          <Diagram kind={next.kind} question={next.warmup} />
        )}
      </div>
      {analyst && (
        <div className="p-study__actions p-study__training">
          {data.lessons.some((l) => l.id === 'tree') && !data.open && (
            <MixedButton data={data} busy={busy} send={send} />
          )}
          <Link className="c-button" to="?train=case">
            案例分析
          </Link>
          <Link className="c-button" to="?train=essay">
            论文训练
          </Link>
          <Link className="c-button" to="?exam=home">
            <Icon name="clock" size={16} />
            三科模拟卷
          </Link>
        </div>
      )}
      {!!data.available?.length && (
        <Button
          loading={busy}
          onClick={() =>
            void send({ action: 'upgrade' }, '新课程已加入，原有记录已保留')
          }
        >
          添加新课 · {data.available.join('、')}
        </Button>
      )}
    </section>
  )
}

export function CourseResources({ taskId }: { taskId: string }) {
  const [show, setShow] = useState(false)
  return (
    <div className="p-study__stack">
      <div className="p-study__row">
        <h2>课程目录</h2>
        <div className="p-study__actions">
          <Button
            variant="ghost"
            aria-expanded={show}
            onClick={() => setShow(!show)}
          >
            <Icon name="book" size={16} />
            教材与笔记
          </Button>
          <Link className="c-button" to="?bank=1">
            导入题库
          </Link>
          <Link className="c-button" to="?create=1">
            <Icon name="plus" size={16} />
            自建课程
          </Link>
        </div>
      </div>
      {show && (
        <section className="c-panel p-study__stack">
          <NotePicker taskId={taskId} />
          <Link className="p-study__link" to={'/tasks/' + taskId}>
            管理教材与笔记 →
          </Link>
        </section>
      )}
    </div>
  )
}
