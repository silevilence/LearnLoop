import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import type { GradedChoice, MockLoss, MockReport } from '../../types/mockReport'
import type { StudyActions } from './useStudy'

const filters = { missed: '错题与未答', marked: '标记回看', all: '全部题目' }
export function ChoiceReview({ report: r }: { report: MockReport }) {
  const [filter, set] = useState<keyof typeof filters>(
    r.scores[0].score === r.rules.max ? 'all' : 'missed',
  )
  const rows = r.choices.filter(
    (x) =>
      filter === 'all' ||
      (filter === 'marked' ? x.flag : x.choice !== x.question.answer),
  )
  return (
    <section className="c-panel p-study__stack">
      <h2>综合知识 · 逐题解析</h2>
      <div className="p-study__actions">
        {(Object.keys(filters) as (keyof typeof filters)[]).map((k) => (
          <Button
            key={k}
            aria-pressed={filter === k}
            variant={filter === k ? 'primary' : 'secondary'}
            onClick={() => set(k)}
          >
            {filters[k]}
          </Button>
        ))}
      </div>
      {rows.length ? (
        rows.map((x) => <ChoiceDetail key={x.number} item={x} id={r.id} />)
      ) : (
        <p>没有符合条件的题目。</p>
      )}
    </section>
  )
}
function ChoiceDetail({ item: x, id }: { item: GradedChoice; id: string }) {
  const q = x.question
  return (
    <details>
      <summary>
        第 {x.number} 题 ·{' '}
        {x.choice < 0 ? '未答' : x.choice === q.answer ? '答对' : '答错'}
        {x.flag ? ' · 标记回看' : ''} · {x.name}
      </summary>
      <div className="p-study__stack">
        {q.material && <p className="p-study__figure">{q.material}</p>}
        <strong>{q.prompt}</strong>
        {q.options.map((opt, i) => (
          <div key={i}>
            <p>
              {String.fromCharCode(65 + i)}. {opt}
              {i === x.choice ? ' · 我的选择' : ''}
              {i === q.answer ? ' · 正确答案' : ''}
            </p>
            <small>{q.feedback[i]}</small>
          </div>
        ))}
        <small>{q.source}</small>
        <Link
          className="p-study__link"
          to={'?lesson=' + x.target + '&fromExam=' + id}
        >
          回看课程 · {x.name}
        </Link>
      </div>
    </details>
  )
}
const kinds = {
  review: '错题强化',
  learn: '待学课',
  case: '案例复练',
  essay: '论文改稿',
}
export function LossPlan({
  report: r,
  busy,
  send,
  dirty,
  data,
}: StudyActions & { report: MockReport; dirty: boolean }) {
  const [confirm, setConfirm] = useState(false)
  const pending = r.scores.some((x) => x.pending > 0)
  const losses = r.losses ?? []
  return (
    <section className="c-panel p-study__stack">
      <h2>补弱清单 · {losses.length} 处</h2>
      {pending ? (
        <p>还有评分点未评，请先完成本场自评。清单仅列已确认的失分。</p>
      ) : !losses.length ? (
        <p>当前没有需要补练的评分点。</p>
      ) : null}
      {(Object.keys(kinds) as MockLoss['kind'][]).map((kind) => {
        const items = losses.filter((x) => x.kind === kind)
        if (!items.length) return null
        return (
          <div className="p-study__stack" key={kind}>
            <h3>
              {kinds[kind]} · {items.length}
            </h3>
            {items.map((x) => (
              <div className="p-study__figure" key={x.point || x.number}>
                <strong>
                  第 {x.number} 题 · {x.name} · 失 {x.lost} 分
                </strong>
                <p>{x.reason}</p>
                {r.applied && (
                  <small>
                    {x.day
                      ? '计划 ' + x.day
                      : data.forecast?.dated
                        ? '暂无剩余排期，请查看进度或时间缺口'
                        : '已加入队列，可设考试日查看排期'}
                  </small>
                )}
                <div>
                  {x.parent ? (
                    <Link
                      className="p-study__link"
                      to={'?writing=' + x.parent + '&fromExam=' + r.id}
                    >
                      查看原稿与复练
                    </Link>
                  ) : (
                    !x.point && (
                      <Link
                        className="p-study__link"
                        to={'?lesson=' + x.target + '&fromExam=' + r.id}
                      >
                        查看课程
                      </Link>
                    )
                  )}
                </div>
              </div>
            ))}
          </div>
        )
      })}
      {r.applied ? (
        <p>已安排本场补弱，不会重复加入。</p>
      ) : (
        !pending &&
        losses.length > 0 && (
          <div className="p-study__actions">
            <Button
              variant="primary"
              disabled={busy || dirty}
              onClick={() => setConfirm(true)}
            >
              加入剩余计划
            </Button>
            {!data.goal && <span>未设置学习日，先加入待学和复习队列。</span>}
          </div>
        )
      )}
      {confirm && (
        <ConfirmDialog
          actionLabel="确认安排"
          title="将本场失分加入计划？"
          description="确认后本场自评将锁定。已学内容加入强化，未学内容先排课，案例和论文按漏点分别复练。"
          loading={busy}
          danger={false}
          onCancel={() => setConfirm(false)}
          onConfirm={async () => {
            await send({ action: 'planMock', attempt: r.id, confirmed: true })
            setConfirm(false)
          }}
        />
      )}
    </section>
  )
}
