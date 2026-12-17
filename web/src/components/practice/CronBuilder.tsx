import { useMemo, useState } from 'react'
import { cronDescription, isValidCron, nextCronRuns } from './frequency'

const FIELDS = [
  {
    key: 'minute',
    label: '分',
    placeholder: '0',
    hints: ['*', '0', '0/15', '0,30'],
  },
  {
    key: 'hour',
    label: '时',
    placeholder: '9',
    hints: ['*', '9', '9-18', '0,12'],
  },
  {
    key: 'day',
    label: '日',
    placeholder: '*',
    hints: ['*', '1', '1,15', '1-7'],
  },
  {
    key: 'month',
    label: '月',
    placeholder: '*',
    hints: ['*', '1', '1,7', '1-6'],
  },
  {
    key: 'weekday',
    label: '周',
    placeholder: '*',
    hints: ['*', '1', '1,3,5', '1-5'],
  },
] as const

export function CronBuilder({
  value,
  onChange,
}: {
  value: string
  onChange: (value: string) => void
}) {
  const fields = value.trim().split(/\s+/)
  while (fields.length < 5) fields.push('*')
  const [pastedExpression, setPastedExpression] = useState('')
  const valid = isValidCron(value)
  const runs = useMemo(() => nextCronRuns(value), [value])
  function update(index: number, field: string) {
    const next = [...fields]
    next[index] = field || '*'
    onChange(next.join(' '))
  }
  return (
    <section className="c-cron-builder">
      <div className="c-cron-builder__fields">
        {FIELDS.map((field, index) => (
          <label key={field.key}>
            {field.label}
            <input
              aria-invalid={!valid}
              onChange={(event) => update(index, event.target.value)}
              placeholder={field.placeholder}
              value={fields[index]}
            />
            <span className="c-cron-builder__hints">
              {field.hints.map((hint) => (
                <button
                  key={hint}
                  onClick={() => update(index, hint)}
                  type="button"
                >
                  {hint}
                </button>
              ))}
            </span>
          </label>
        ))}
      </div>
      {!valid && (
        <p className="c-field-error">
          请检查分（0–59）、时（0–23）、日（1–31）、月（1–12）和周（0–6）的范围。
        </p>
      )}
      <div className="c-cron-builder__preview">
        <small>按匹配日期每天安排一次练习，时分仅用于预览。</small>
        <strong>
          预览：{valid ? cronDescription(value) : '等待完整的时间表达式'}
        </strong>
        <code>{value}</code>
        <span>
          {runs.length
            ? `匹配时间：${runs.join(' / ')}`
            : '未能在一年内找到匹配时间'}
        </span>
      </div>
      <div className="c-cron-builder__restore">
        <label>
          从别处粘贴表达式
          <input
            onChange={(event) => setPastedExpression(event.target.value)}
            placeholder="例如：0 9 * * 1,3,5"
            value={pastedExpression}
          />
        </label>
        <button
          disabled={!isValidCron(pastedExpression)}
          onClick={() => {
            onChange(pastedExpression.trim())
            setPastedExpression('')
          }}
          type="button"
        >
          还原到字段
        </button>
      </div>
    </section>
  )
}
