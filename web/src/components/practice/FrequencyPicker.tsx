import { PracticeFrequency } from '../../api/practice'
import { useState } from 'react'
import {
  MONTH_DAYS,
  WEEKDAYS,
  configuredIntervals,
  parseIntervals,
} from './frequency'
import { CronBuilder } from './CronBuilder'

const OPTIONS: Array<{
  kind: PracticeFrequency['kind']
  title: string
  description: string
}> = [
  { kind: 'daily', title: '每天', description: '每天安排一次复习' },
  { kind: 'weekly', title: '每周', description: '选择要复习的星期' },
  { kind: 'monthly', title: '每月', description: '选择每月的日期' },
  { kind: 'cron', title: '自定义时间', description: '按自己的节奏组合时间' },
  {
    kind: 'ebbinghaus',
    title: '间隔复习',
    description: '按遗忘曲线逐步拉长间隔',
  },
]

export function FrequencyPicker({
  value,
  onChange,
}: {
  value: PracticeFrequency
  onChange: (value: PracticeFrequency) => void
}) {
  const [defaultIntervals] = useState(configuredIntervals)
  const [text, setText] = useState(() =>
    (value.ebbinghausIntervals ?? defaultIntervals).join(', '),
  )
  function selectKind(kind: PracticeFrequency['kind']) {
    if (kind === 'weekly')
      onChange({
        kind,
        weekdays: value.weekdays?.length ? value.weekdays : [1],
      })
    else if (kind === 'monthly')
      onChange({
        kind,
        monthDays: value.monthDays?.length ? value.monthDays : [1],
      })
    else if (kind === 'cron')
      onChange({ kind, cron: value.cron || '0 9 * * *' })
    else if (kind === 'ebbinghaus')
      onChange({ kind, ebbinghausIntervals: parseIntervals(text) })
    else onChange({ kind })
  }
  return (
    <div className="c-frequency-picker">
      <strong>复习频率</strong>
      <div
        className="c-frequency-picker__choices"
        role="group"
        aria-label="复习频率"
      >
        {OPTIONS.map((option) => (
          <button
            aria-pressed={value.kind === option.kind}
            className={`c-frequency-picker__choice ${value.kind === option.kind ? 'is-selected' : ''}`}
            key={option.kind}
            onClick={() => selectKind(option.kind)}
            title={option.description}
            type="button"
          >
            <strong>{option.title}</strong>
            <span>{option.description}</span>
          </button>
        ))}
      </div>
      {value.kind === 'weekly' && (
        <ChoiceGrid
          label="选择星期"
          options={WEEKDAYS.map((label, index) => ({
            label: `周${label}`,
            value: index,
          }))}
          selected={value.weekdays ?? []}
          onChange={(weekdays) => onChange({ kind: 'weekly', weekdays })}
        />
      )}
      {value.kind === 'monthly' && (
        <ChoiceGrid
          label="选择日期"
          options={MONTH_DAYS.map((day) => ({
            label: String(day),
            value: day,
          }))}
          selected={value.monthDays ?? []}
          onChange={(monthDays) => onChange({ kind: 'monthly', monthDays })}
        />
      )}
      {value.kind === 'cron' && (
        <CronBuilder
          value={value.cron ?? '0 9 * * *'}
          onChange={(cron) => onChange({ kind: 'cron', cron })}
        />
      )}
      {value.kind === 'ebbinghaus' && (
        <label className="c-frequency-picker__intervals">
          间隔天数（用逗号分隔）
          <input
            value={text}
            onChange={(event) => {
              setText(event.target.value)
              onChange({
                kind: 'ebbinghaus',
                ebbinghausIntervals: parseIntervals(event.target.value),
              })
            }}
          />
        </label>
      )}
    </div>
  )
}

function ChoiceGrid({
  label,
  options,
  selected,
  onChange,
}: {
  label: string
  options: Array<{ label: string; value: number }>
  selected: number[]
  onChange: (items: number[]) => void
}) {
  return (
    <fieldset className="c-frequency-picker__details">
      <legend>{label}</legend>
      <div className="c-frequency-picker__grid">
        {options.map((option) => (
          <label key={option.value}>
            <input
              checked={selected.includes(option.value)}
              onChange={() =>
                onChange(
                  selected.includes(option.value)
                    ? selected.filter((item) => item !== option.value)
                    : [...selected, option.value].sort((a, b) => a - b),
                )
              }
              type="checkbox"
            />
            <span>{option.label}</span>
          </label>
        ))}
      </div>
      {selected.length === 0 && <p className="c-field-error">至少选择一项。</p>}
    </fieldset>
  )
}
