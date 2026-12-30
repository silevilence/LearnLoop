import { useState } from 'react'
import type { Lab } from '../../types/analyst'
import { Button } from '../../components/ui/Button'

type Props = {
  lab: Lab
  saved?: number[]
  busy?: boolean
  save?: (params: number[]) => void
}
const modes = {
  switch: '切换条件',
  map: '观察路径',
  order: '流程排序',
  evidence: '选择证据',
}

export function ScenarioLab({ lab, saved, busy, save }: Props) {
  const [which, setWhich] = useState(
    saved?.[0] && lab.frames[saved[0] - 1] ? saved[0] - 1 : 0,
  )
  const [plain, setPlain] = useState(false)
  const sort = lab.mode === 'order'
  const initial = lab.columns.map((_, i) => lab.columns.length - i)
  const [order, setOrder] = useState(
    saved?.length === initial.length + 1 ? saved.slice(1) : initial,
  )
  const [checked, setChecked] = useState(false)
  const [selected, setSelected] = useState<number>()
  const state = lab.frames[which]
  const error = order.findIndex((v, i) => v !== i + 1)
  const focus = selected ?? state.focus - 1

  function move(i: number, by: number) {
    const next = [...order]
    const other = i + by
    next[i] = order[other]
    next[other] = order[i]
    setOrder(next)
    setChecked(false)
  }
  return (
    <section
      className="p-study__lab p-study__stack"
      aria-label={modes[lab.mode]}
    >
      <div className="p-study__row">
        <strong>{modes[lab.mode]}</strong>
        <Button variant="ghost" onClick={() => setPlain(!plain)}>
          {plain ? '图形模式' : '文字模式'}
        </Button>
      </div>
      <p>{lab.instruction}</p>
      <div className="p-study__actions" role="group" aria-label="选择实验条件">
        {lab.frames.map((frame, i) => (
          <Button
            key={frame.label}
            aria-pressed={which === i}
            variant={which === i ? 'primary' : 'secondary'}
            onClick={() => {
              setWhich(i)
              setSelected(undefined)
              setChecked(false)
            }}
          >
            {frame.label}
          </Button>
        ))}
      </div>
      {sort && (
        <div className="p-study__stack">
          {order.map((v, i) => (
            <div key={v} className="p-study__row">
              <b>
                {i + 1} · {lab.columns[v - 1]}
              </b>
              <span>
                <Button
                  aria-label={'上移 ' + lab.columns[v - 1]}
                  disabled={!i}
                  onClick={() => move(i, -1)}
                >
                  上移
                </Button>
                <Button
                  aria-label={'下移 ' + lab.columns[v - 1]}
                  disabled={i === order.length - 1}
                  onClick={() => move(i, 1)}
                >
                  下移
                </Button>
              </span>
            </div>
          ))}
          <div>
            <Button onClick={() => setChecked(true)}>检查顺序</Button>
          </div>
          <div aria-live="polite">
            {checked &&
              (error < 0
                ? '顺序正确，看看每一步发生了什么。'
                : '从第 ' + (error + 1) + ' 步重新想想，先做哪件事？')}
          </div>
        </div>
      )}
      {(!sort || (checked && error < 0)) && (
        <>
          {plain ? (
            <ol>
              {lab.columns.map((label, i) => (
                <li key={label}>
                  {label} · {state.cells[i]}
                  {i === focus ? '（当前观察）' : ''}
                </li>
              ))}
            </ol>
          ) : (
            <div className="p-study__trace" aria-label="逐步观察">
              {lab.columns.map((label, i) => (
                <button
                  key={label}
                  type="button"
                  aria-pressed={focus === i}
                  className={focus === i ? 'is-current' : ''}
                  onClick={() => setSelected(i)}
                >
                  <small>{label}</small>
                  <strong>{state.cells[i]}</strong>
                </button>
              ))}
            </div>
          )}
          <div className="p-study__insight" aria-live="polite">
            <small>
              观察 {lab.columns[focus]} · {state.cells[focus]}
            </small>
            <h3>{state.result}</h3>
            <p>{state.note}</p>
          </div>
        </>
      )}
      <div className="p-study__actions">
        <Button
          variant="ghost"
          onClick={() => {
            setWhich(0)
            setOrder(initial)
            setChecked(false)
            setSelected(undefined)
          }}
        >
          复位
        </Button>
        {save && (
          <Button
            loading={busy}
            onClick={() => save(sort ? [which + 1, ...order] : [which + 1])}
          >
            保存实验位置
          </Button>
        )}
      </div>
    </section>
  )
}
