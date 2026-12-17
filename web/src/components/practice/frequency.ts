import { PracticeFrequency } from '../../api/practice'

export const WEEKDAYS = ['日', '一', '二', '三', '四', '五', '六']
export const MONTH_DAYS = Array.from({ length: 31 }, (_, index) => index + 1)

export function frequencyLabel(frequency: PracticeFrequency) {
  switch (frequency.kind) {
    case 'daily':
      return '每天'
    case 'weekly':
      return `每周${(frequency.weekdays ?? []).map((day) => WEEKDAYS[day]).join('、') || '一'}`
    case 'monthly':
      return `每月 ${(frequency.monthDays ?? []).join('、') || '1'} 日`
    case 'ebbinghaus':
      return `间隔复习（${(frequency.ebbinghausIntervals ?? [1, 2, 4, 7, 15, 30]).join(' / ')} 天）`
    case 'cron':
      return cronDescription(frequency.cron ?? '* * * * *')
  }
}

export function cronDescription(expression: string) {
  const [minute = '*', hour = '*', day = '*', month = '*', weekday = '*'] =
    expression.trim().split(/\s+/)
  const time =
    hour === '*' && minute === '*'
      ? '任意时间'
      : `${hour === '*' ? '每小时' : `${hour.padStart(2, '0')} 时`}${minute === '*' ? '' : ` ${minute.padStart(2, '0')} 分`}`
  const week =
    weekday === '*'
      ? ''
      : `，周${weekday
          .split(',')
          .map((value) => WEEKDAYS[Number(value)] ?? value)
          .join('、')}`
  const date = day === '*' ? '' : `，每月 ${day} 日`
  const monthText = month === '*' ? '' : `，${month} 月`
  return `${time}${week}${date}${monthText}`
}

export function isValidCron(expression: string) {
  const fields = expression.trim().split(/\s+/)
  const bounds = [
    [0, 59],
    [0, 23],
    [1, 31],
    [1, 12],
    [0, 6],
  ]
  return (
    fields.length === 5 &&
    fields.every((field, i) => {
      const [min, max] = bounds[i]
      return field.split(',').every((part) => {
        const match = /^(\*|\d+)(?:([/-])(\d+))?$/.exec(part)
        if (!match) return false
        const [, base, op, tail] = match
        if (base !== '*' && (Number(base) < min || Number(base) > max))
          return false
        if (op === '/')
          return Number.isSafeInteger(Number(tail)) && Number(tail) > 0
        if (op === '-')
          return (
            base !== '*' && Number(base) <= Number(tail) && Number(tail) <= max
          )
        return true
      })
    })
  )
}

export function nextCronRuns(expression: string, limit = 5) {
  if (!isValidCron(expression)) return []
  const [minute, hour, day, month, weekday] = expression.trim().split(/\s+/)
  const output: Date[] = []
  const now = new Date()
  const cursor = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const hours = Array.from({ length: 24 }, (_, i) => i).filter((i) =>
    matches(hour, i, 0),
  )
  const minutes = Array.from({ length: 60 }, (_, i) => i).filter((i) =>
    matches(minute, i, 0),
  )
  for (
    let d = 0;
    d < 365 && output.length < limit;
    d++, cursor.setDate(cursor.getDate() + 1)
  ) {
    if (
      !matches(day, cursor.getDate(), 1) ||
      !matches(month, cursor.getMonth() + 1, 1) ||
      !matches(weekday, cursor.getDay(), 0)
    )
      continue
    for (const h of hours) {
      for (const m of minutes) {
        const date = new Date(cursor)
        date.setHours(h, m)
        if (date > now) output.push(date)
        if (output.length >= limit) break
      }
      if (output.length >= limit) break
    }
  }
  return output.map((date) =>
    new Intl.DateTimeFormat('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      hour12: false,
    }).format(date),
  )
}

function matches(field: string, value: number, min: number) {
  return field.split(',').some((part) => {
    if (part === '*') return true
    if (part.startsWith('*/')) {
      const step = Number(part.slice(2))
      return Number.isInteger(step) && step > 0 && (value - min) % step === 0
    }
    if (part.includes('/')) {
      const [start, step] = part.split('/').map(Number)
      return (
        Number.isInteger(start) &&
        Number.isInteger(step) &&
        step > 0 &&
        value >= start &&
        (value - start) % step === 0
      )
    }
    if (part.includes('-')) {
      const [start, end] = part.split('-').map(Number)
      return (
        Number.isInteger(start) &&
        Number.isInteger(end) &&
        value >= start &&
        value <= end
      )
    }
    return Number(part) === value
  })
}

export const DEFAULT_INTERVALS = [1, 2, 4, 7, 15, 30]
export const INTERVAL_KEY = 'learnloop.review-intervals'
export function parseIntervals(text: string) {
  const parts = text.trim().split(/[，,/\s]+/)
  const items = parts.map(Number)
  return parts.every(
    (value, i) => /^\d+$/.test(value) && items[i] >= 1 && items[i] <= 3650,
  )
    ? items
    : []
}
export function configuredIntervals() {
  try {
    const saved = parseIntervals(localStorage.getItem(INTERVAL_KEY) ?? '')
    return saved.length ? saved : DEFAULT_INTERVALS
  } catch {
    return DEFAULT_INTERVALS
  }
}
export function frequencyError(value: PracticeFrequency) {
  if (
    (value.kind === 'weekly' && !value.weekdays?.length) ||
    (value.kind === 'monthly' && !value.monthDays?.length)
  )
    return '请至少选择一个复习日期。'
  if (value.kind === 'cron' && !isValidCron(value.cron ?? ''))
    return '请检查自定义时间。'
  if (value.kind === 'ebbinghaus' && !value.ebbinghausIntervals?.length)
    return '请输入 1 到 3650 之间的整数，用逗号分隔。'
}
