import { useState } from 'react'
import type { Allocation, Forecast, Goal } from '../../types/study'
import { Button } from '../../components/ui/Button'

export function LeaveSettings({
  goal,
  change,
}: {
  goal: Goal
  change: (value: Goal) => void
}) {
  const [date, setDate] = useState('')
  const leave = goal.leave ?? []
  return (
    <div className="p-study__stack">
      <div className="p-study__actions">
        <label>
          请假日期{' '}
          <input
            type="date"
            value={date}
            onChange={(e) => setDate(e.target.value)}
          />
        </label>
        <Button
          disabled={!date || leave.includes(date)}
          onClick={() => {
            change({ ...goal, leave: [...leave, date].sort() })
            setDate('')
          }}
        >
          加入请假
        </Button>
        {leave.map((day) => (
          <Button
            key={day}
            variant="ghost"
            onClick={() =>
              change({ ...goal, leave: leave.filter((d) => d !== day) })
            }
          >
            取消 {day} 请假
          </Button>
        ))}
      </div>
      <label>
        <input
          type="checkbox"
          checked={goal.paused ?? false}
          onChange={(e) => change({ ...goal, paused: e.target.checked })}
        />{' '}
        暂停计划，保留进度和复习日期
      </label>
    </div>
  )
}

function List({ title, items }: { title: string; items?: Allocation[] }) {
  const [open, setOpen] = useState(false)
  const [count, setCount] = useState(12)
  if (!items?.length) return null
  return (
    <details onToggle={(e) => setOpen(e.currentTarget.open)}>
      <summary>
        {title} · {items.length} 项
      </summary>
      {open && (
        <>
          {items.slice(0, count).map((it, i) => (
            <div key={i} className="p-study__row">
              <div>
                {it.day && <small>{it.day}</small>}
                {it.name}
              </div>
              <small>{it.minutes} 分钟</small>
            </div>
          ))}
          {items.length > count && (
            <Button onClick={() => setCount(count + 20)}>再看 20 项</Button>
          )}
        </>
      )}
    </details>
  )
}
export function ForecastPanel({ value: f }: { value: Forecast }) {
  return (
    <div className="p-study__stack">
      <strong>剩余学习量约 {f.required} 分钟</strong>
      {f.dated ? (
        <>
          <span>
            考试日前还有 {f.days} 个学习日，可用 {f.available} 分钟。
            {f.gap > 0 ? '总时间还差 ' + f.gap + ' 分钟。' : '总时长够用。'}
          </span>
          {f.blocked > 0 && (
            <p>
              按整段时间计算，还需安排 {f.blocked}{' '}
              分钟。可调整学习日或留出更长时段。
            </p>
          )}
          <List title="没排下的内容" items={f.unplaced} />
          <List title="预计安排" items={f.placed} />
        </>
      ) : (
        <p>暂未设置考试日，可按今日安排推进。</p>
      )}
      <small>
        {f.reason}。估算含剩余课程、首答、已排复习、案例小问、各题写作和模考（
        {f.mockMinutes} 分钟）。以后新产生的复习会随作答更新。
      </small>
    </div>
  )
}
