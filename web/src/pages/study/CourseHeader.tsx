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
  const project = data.path?.items.find(
    (n) => n.id === data.path?.next && n.kind !== 'learn',
  )
  const showSuggestion =
    !data.open &&
    !data.agenda &&
    !Object.values(data.reviews ?? {}).some((r) => r.due && r.due <= data.today)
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
          {data.path && showSuggestion && <small>{data.path.reason}</small>}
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
            {project && showSuggestion && (
              <Link
                className="c-button c-button--primary"
                to={'?topic=' + project.id}
              >
                项目练习 · {project.name}
              </Link>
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
          {!data.scope && (
            <Button
              disabled={busy}
              onClick={() =>
                void send({ action: 'prepare' }, '已加入三科备考，旧记录已保留')
              }
            >
              升级到三科备考
            </Button>
          )}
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
      {data.scope && (
        <details>
          <summary>公开考纲 · {data.scope.version} · 三科目录与版本</summary>
          <div className="p-study__stack">
            <p>依据公开资料整理。正式版细目页码待核对，课程与试卷为训练用。</p>
            {(['knowledge', 'case', 'essay'] as const).map((key, i) => (
              <p key={key}>
                <strong>{['综合知识', '案例分析', '论文'][i]}</strong> ·{' '}
                {data.scope?.areas
                  .filter((a) => a.subject === key)
                  .map((a) => a.name)
                  .join('、')}
              </p>
            ))}
            {!!data.unmapped?.length && (
              <p>
                尚待核对的旧记录 · {data.unmapped.join('、')}。不计为已掌握。
              </p>
            )}
            {Object.entries(data.scope.sources).map(([name, url]) => (
              <a
                className="p-study__link"
                key={url}
                href={url}
                target="_blank"
                rel="noreferrer"
              >
                {name}
              </a>
            ))}
            <Button
              disabled={busy}
              onClick={() =>
                void send(
                  { action: 'leaveProgram' },
                  '已切回基础路线，进度与答卷保留',
                )
              }
            >
              切回基础路线并保留记录
            </Button>
          </div>
        </details>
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
