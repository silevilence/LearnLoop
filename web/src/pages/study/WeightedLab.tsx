import { useState } from 'react'
import { Button } from '../../components/ui/Button'
import { Network } from './Network'
import type { LabProps } from './FlowLab'
import { edges, routes, trees, POINTS } from '../../utils/weighted'

export function WeightedDiagram({
  kind,
  params,
  highlight = [],
}: {
  kind: string
  params: number[]
  highlight?: string[]
}) {
  const [text, setText] = useState(false)
  const unit = kind === 'route' ? '公里' : '万元'
  const desc =
    '双向线路，' + edges.map((e, i) => e + ' ' + params[i] + unit).join('、')
  return (
    <div className="p-study__figure">
      <div className="p-study__row">
        <small>双向线路 · {unit}</small>
        <Button variant="ghost" onClick={() => setText(!text)}>
          {text ? '图形模式' : '文字模式'}
        </Button>
      </div>
      {text ? (
        <p>{desc}</p>
      ) : (
        <Network
          nodes={POINTS}
          edges={edges}
          weights={params}
          highlight={highlight}
          directed={false}
          description={desc}
        />
      )}
      {highlight.length > 0 && <small>重点线路 {highlight.join('、')}</small>}
    </div>
  )
}

export function WeightedLab({
  kind,
  params,
  saved,
  focus,
  onSave,
  busy,
}: LabProps & { kind: string }) {
  const [weights, setWeights] = useState(saved ?? params)
  const [index, setIndex] = useState(5)
  const [compare, setCompare] = useState<string>()
  const tree = kind === 'tree'
  const unit = tree ? '万元' : '公里'
  const choices = tree ? trees(weights) : routes(weights)
  const best = choices[0]
  const equal = choices.filter((c) => c.total === best.total).length
  const active = choices.find((c) => c.name === compare) ?? best
  const initial = focus && weights === params && !compare
  return (
    <div className="p-study__stack">
      <WeightedDiagram
        kind={kind}
        params={weights}
        highlight={initial ? focus.split(',') : active.edges}
      />
      <div className="p-study__actions">
        <label>
          调整路段{' '}
          <select
            aria-label="调整路段"
            value={index}
            onChange={(e) => setIndex(Number(e.target.value))}
          >
            {edges.map((e, i) => (
              <option value={i} key={e}>
                {e.split('').join(' ↔ ')}
              </option>
            ))}
          </select>
        </label>
        <Button
          onClick={() => {
            setWeights(params)
            setCompare(undefined)
          }}
        >
          复位
        </Button>
      </div>
      <label className="p-study__range">
        {edges[index]} · {weights[index]} {unit}
        <input
          type="range"
          min={1}
          max={12}
          value={weights[index]}
          aria-label={tree ? '线路造价' : '路段长度'}
          onChange={(e) => {
            setWeights(
              weights.map((w, i) => (i === index ? e.target.valueAsNumber : w)),
            )
            setCompare(undefined)
          }}
        />
      </label>
      <div className="p-study__insight" aria-live="polite">
        <strong>
          {tree ? '最低' : '最短'} {best.total} {unit}
        </strong>
        <p>{best.name}</p>
        {equal > 1 && (
          <p>
            {equal}
            {tree ? ' 种方案同为最低价' : ' 条路线并列最短'}
          </p>
        )}
        {active.total > best.total && (
          <p>
            当前方案{tree ? '多花' : '多走'} {active.total - best.total} {unit}
          </p>
        )}
      </div>
      <p>
        {tree
          ? '点选不同的连通方案，比较总造价。'
          : '点选路线，在图中对照每段距离。'}
      </p>
      <div className="p-study__actions">
        {choices.map((c) => (
          <Button
            key={c.name}
            variant={active === c && !initial ? 'primary' : 'secondary'}
            onClick={() => setCompare(c.name)}
          >
            {c.name} · {c.total} {unit}
          </Button>
        ))}
      </div>
      {onSave && (
        <div>
          <Button loading={busy} onClick={() => onSave(weights)}>
            保存实验位置
          </Button>
        </div>
      )}
    </div>
  )
}
