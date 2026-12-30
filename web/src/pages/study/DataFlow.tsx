import { useState } from 'react'
import type { FlowContext } from '../../types/study'
import { Button } from '../../components/ui/Button'

interface Props {
  context: FlowContext
  options?: string[]
  focus?: string
  onSave?: (params: number[]) => void
  busy?: boolean
}
export function DataFlow({ context: d, options, focus, onSave, busy }: Props) {
  const [active, setActive] = useState(focus)
  const [choice, setChoice] = useState<string>()
  const input = d.from + '向' + d.process + '提交' + d.input + '。'
  const output = d.process + '向' + d.to + '发出' + d.output + '。'
  const correct = d.blank === 'in' ? d.input : d.output
  function edge(side: 'in' | 'out') {
    const name = side === 'in' ? '输入' : '输出'
    const content =
      side === d.blank ? (choice ?? '？') : side === 'in' ? d.input : d.output
    return (
      <span className={'p-study__edge' + (active === side ? ' is-active' : '')}>
        <span>
          {name} · {content}
        </span>
        <strong aria-hidden>⟶</strong>
      </span>
    )
  }
  return (
    <div className="p-study__figure p-study__stack">
      <strong>需求原文</strong>
      <p>
        {active === 'in' ? <mark>{input}</mark> : input}
        <br />
        {active === 'out' ? <mark>{output}</mark> : output}
      </p>
      <div className="p-study__dataflow">
        <span>{d.from}</span>
        {edge('in')}
        <b>{d.process}</b>
        {edge('out')}
        <span>{d.to}</span>
      </div>
      {options && (
        <>
          <div className="p-study__actions">
            <Button onClick={() => setActive('in')}>检查输入</Button>
            <Button onClick={() => setActive('out')}>检查输出</Button>
            <Button
              variant="ghost"
              onClick={() => {
                setActive(undefined)
                setChoice(undefined)
              }}
            >
              复位
            </Button>
          </div>
          <p>点选内容填入缺口，再沿箭头核对。</p>
          <div className="p-study__actions">
            {options.map((o) => (
              <Button
                key={o}
                variant={choice === o ? 'primary' : 'secondary'}
                onClick={() => {
                  setChoice(o)
                  setActive(d.blank)
                }}
              >
                {o}
              </Button>
            ))}
          </div>
          {choice && (
            <p aria-live="polite">
              {choice === correct
                ? '这条数据流与需求一致。'
                : '再核对高亮原句里的发送方与接收方。'}
            </p>
          )}
          {onSave && (
            <div>
              <Button loading={busy} onClick={() => onSave([])}>
                保存实验位置
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  )
}
