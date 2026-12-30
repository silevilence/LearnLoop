import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import type { Goal, Step } from '../../types/study'
import type { StudyActions } from './useStudy'

const days = ['日', '一', '二', '三', '四', '五', '六']
const kinds = {
  topic: '项目练习',
  learn: '学习',
  review: '复测',
  practice: '练习',
  case: '案例',
  rewrite: '复练',
}
const defaults: Goal = {
  minutes: 20,
  examDate: '',
  priority: '',
  weekdays: [1, 2, 3, 4, 5, 6, 0],
}
export function GoalPanel({ data, busy, send }: StudyActions) {
  const [, setParams] = useSearchParams()
  const [goal, setGoal] = useState(data.goal ?? defaults)
  const [lesson, setLesson] = useState(data.lessons[0].id)
  const agenda = data.agenda
  const distance = data.goal?.examDate
    ? Math.round(
        (Date.parse(data.goal.examDate) - Date.parse(data.today)) / 86400000,
      )
    : null
  async function open(action: 'diagnose' | 'open' | 'review', id: string) {
    const q = (await send({ action, lesson: id }))?.open
    if (q) setParams({ answer: q.id })
  }
  function item(step: Step) {
    const text =
      kinds[step.kind] + ' · ' + step.name + ' · ' + step.minutes + ' 分钟'
    if (step.kind === 'review' || step.kind === 'practice')
      return (
        <Button
          disabled={busy || !!data.open}
          onClick={() =>
            void open(step.kind === 'review' ? 'review' : 'open', step.lesson!)
          }
        >
          {text}
        </Button>
      )
    const query = step.attempt
      ? '?writing=' + step.attempt
      : step.kind === 'topic'
        ? '?topic=' + step.lesson
        : step.kind === 'case'
          ? '?train=case'
          : '?lesson=' + step.lesson
    return (
      <Link className="c-button" to={query}>
        {text}
      </Link>
    )
  }
  return (
    <section className="c-panel p-study__stack">
      {agenda && (
        <>
          <div className="p-study__row">
            <h2>今日安排</h2>
            {distance !== null && (
              <small>
                {distance < 0
                  ? '考试日已过，可调整日期'
                  : distance === 0
                    ? '考试就在今天'
                    : '距考试 ' + distance + ' 天'}
              </small>
            )}
          </div>
          <p>
            {agenda.rest
              ? '今天是休息日，可以自行加练。'
              : '预算 ' +
                data.goal?.minutes +
                ' 分钟 · 已用约 ' +
                agenda.spent +
                ' 分钟 · 接下来 ' +
                agenda.planned +
                ' 分钟'}
          </p>
          {agenda.steps.length > 0 && (
            <div className="p-study__actions">
              {agenda.steps.map((step, i) => (
                <div key={i}>{item(step)}</div>
              ))}
            </div>
          )}
          {agenda.deferred > 0 ? (
            <small>
              另有 {agenda.deferred} 项约 {agenda.extraMinutes}{' '}
              分钟，顺延到后续学习日。可调整优先项。
            </small>
          ) : (
            !agenda.steps.length && <p>今天的安排已完成。</p>
          )}
        </>
      )}
      <details>
        <summary>
          {agenda ? '调整计划与优先项' : '设置备考计划'} · 课前短测
        </summary>
        <div className="p-study__stack">
          <div className="p-study__actions">
            <label>
              考试日（可选）{' '}
              <input
                type="date"
                value={goal.examDate}
                onChange={(e) => setGoal({ ...goal, examDate: e.target.value })}
              />
            </label>
            <label>
              每日预算（分钟）{' '}
              <input
                type="number"
                min={5}
                max={1440}
                className="p-study__number"
                value={goal.minutes || ''}
                onChange={(e) =>
                  setGoal({ ...goal, minutes: Number(e.target.value) })
                }
              />
            </label>
          </div>
          <div className="p-study__actions">
            {defaults.weekdays.map((d) => (
              <label key={d}>
                <input
                  type="checkbox"
                  checked={goal.weekdays.includes(d)}
                  onChange={(e) =>
                    setGoal({
                      ...goal,
                      weekdays: e.target.checked
                        ? [...goal.weekdays, d]
                        : goal.weekdays.filter((x) => x !== d),
                    })
                  }
                />{' '}
                周{days[d]}
              </label>
            ))}
          </div>
          <label>
            优先项{' '}
            <select
              value={goal.priority}
              onChange={(e) => setGoal({ ...goal, priority: e.target.value })}
            >
              <option value="">按课程顺序</option>
              {data.course === 'analyst' && (
                <option value="case">案例分析</option>
              )}
              {data.lessons.map((l) => (
                <option key={l.id} value={l.id}>
                  {l.title}
                </option>
              ))}
            </select>
          </label>
          <small>
            先复测，后学新课。按每题约 5 分钟、每课讲解约 10 分钟、完整案例约 15
            分钟估算。至少选一天并预留 5 分钟。考试日期仅作倒计时。
          </small>
          <div className="p-study__actions">
            <Button
              variant="primary"
              loading={busy}
              disabled={
                goal.weekdays.length === 0 ||
                !Number.isInteger(goal.minutes) ||
                goal.minutes < 5 ||
                goal.minutes > 1440
              }
              onClick={() =>
                void send({ action: 'setGoal', goal }, '学习计划已更新')
              }
            >
              保存计划
            </Button>
            {agenda && (
              <Button
                disabled={busy}
                onClick={() =>
                  void send(
                    { action: 'setGoal', goal: null },
                    '已停止按时长安排',
                  )
                }
              >
                关闭计划
              </Button>
            )}
          </div>
          <div className="p-study__actions">
            <select
              aria-label="短测考点"
              value={lesson}
              onChange={(e) => setLesson(e.target.value)}
            >
              {data.lessons.map((l) => (
                <option key={l.id} value={l.id}>
                  {l.title}
                </option>
              ))}
            </select>
            <Button
              disabled={busy || !!data.open}
              onClick={() => void open('diagnose', lesson)}
            >
              开始短测
            </Button>
          </div>
          <p>每个考点独立做一道题。答对后可以跳过本节讲解，答错会安排复测。</p>
        </div>
      </details>
    </section>
  )
}
