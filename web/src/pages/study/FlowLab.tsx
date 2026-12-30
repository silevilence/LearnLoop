import { useState } from 'react'
import { Button } from '../../components/ui/Button'
import { Network, type Point } from './Network'

const POINTS: Record<string, Point> = {
  S: [23, 81],
  A: [134, 25],
  B: [134, 137],
  M: [245, 81],
  T: [357, 81],
}
const EDGES = ['SA', 'AM', 'SB', 'BM', 'MT']
export function FlowDiagram({
  params,
  highlight = [],
}: {
  params: number[]
  highlight?: string[]
}) {
  const [text, setText] = useState(false)
  const [a, b, c, d, e] = params
  const desc = `上路 S → A → M 依次为 ${a}、${b} 箱，下路 S → B → M 依次为 ${c}、${d} 箱，共用出口 M → T 为 ${e} 箱。`
  return (
    <div className="p-study__figure">
      <div className="p-study__row">
        <small>每段容量 · 箱 / 分钟</small>
        <Button variant="ghost" onClick={() => setText(!text)}>
          {text ? '图形模式' : '文字模式'}
        </Button>
      </div>
      {text ? (
        <p>{desc}</p>
      ) : (
        <Network
          nodes={POINTS}
          edges={EDGES}
          weights={params}
          highlight={highlight}
          description={desc}
        />
      )}
      {highlight.length > 0 && (
        <small>
          重点线路 {highlight.map((x) => x.split('').join(' → ')).join('、')}
        </small>
      )}
    </div>
  )
}
interface LabProps {
  params: number[]
  saved?: number[]
  focus?: string
  onSave?: (params: number[]) => void
  busy?: boolean
}
export function FlowLab({ params, saved, focus, onSave, busy }: LabProps) {
  const [a, b, c, d, initial] = params
  const [exit, setExit] = useState(saved?.[4] ?? initial)
  const upper = Math.min(a, b),
    lower = Math.min(c, d),
    sum = upper + lower
  const max = Math.min(sum, exit),
    sent = Math.min(upper, max)
  const bottleneck = EDGES.filter((_, i) =>
    i === 4
      ? exit <= sum
      : exit >= sum && params[i] === (i < 2 ? upper : lower),
  )
  const current = [a, b, c, d, exit]
  return (
    <div className="p-study__stack">
      <FlowDiagram
        params={current}
        highlight={focus && exit === initial ? focus.split(',') : bottleneck}
      />
      <label className="p-study__range">
        出口容量 {exit} 箱 / 分钟
        <input
          aria-label="出口容量"
          type="range"
          min={1}
          max={12}
          value={exit}
          onChange={(e) => setExit(e.target.valueAsNumber)}
        />
      </label>
      <div className="p-study__insight" aria-live="polite">
        <div className="p-study__row">
          <strong>每分钟最多 {max} 箱</strong>
          <b>
            {exit === sum
              ? '支路与出口同时受限'
              : exit < sum
                ? '共用出口受限'
                : '两条支路受限'}
          </b>
        </div>
        <p>
          上路最多 {upper} 箱，下路最多 {lower} 箱。两路合计 {sum}{' '}
          箱，还要经过容量为 {exit} 箱的出口。
        </p>
        {['上路', '下路'].map((name, i) => (
          <div key={name} className="p-study__cargo">
            {name} {i ? max - sent : sent} 箱
            {Array.from({ length: i ? lower : upper }, (_, j) => (
              <i
                aria-hidden
                key={j}
                className={j < (i ? max - sent : sent) ? 'is-sent' : ''}
              />
            ))}
          </div>
        ))}
        <small>一种可行分配 · 实心方块代表已送出的箱子</small>
      </div>
      <div className="p-study__actions">
        <Button onClick={() => setExit(initial)}>复位</Button>
        {onSave && (
          <Button disabled={busy} onClick={() => onSave(current)}>
            保存实验位置
          </Button>
        )}
      </div>
    </div>
  )
}
