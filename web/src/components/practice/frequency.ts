import { PracticeFrequency } from '../../api/practice'

export const WEEKDAYS = ['日', '一', '二', '三', '四', '五', '六']
export const MONTH_DAYS = Array.from({ length: 31 }, (_, index) => index + 1)

export function frequencyLabel(frequency: PracticeFrequency) {
  switch (frequency.kind) {
    case 'daily': return '每天'
    case 'weekly': return `每周${(frequency.weekdays ?? []).map((day) => WEEKDAYS[day]).join('、') || '一'}`
    case 'monthly': return `每月 ${(frequency.monthDays ?? []).join('、') || '1'} 日`
    case 'ebbinghaus': return `间隔复习（${(frequency.ebbinghausIntervals ?? [1, 2, 4, 7, 15, 30]).join(' / ')} 天）`
    case 'cron': return cronDescription(frequency.cron ?? '* * * * *')
  }
}

export function cronDescription(expression: string) {
  const [minute = '*', hour = '*', day = '*', month = '*', weekday = '*'] = expression.trim().split(/\s+/)
  const time = hour === '*' && minute === '*' ? '任意时间' : `${hour === '*' ? '每小时' : `${hour.padStart(2, '0')} 时`}${minute === '*' ? '' : ` ${minute.padStart(2, '0')} 分`}`
  const week = weekday === '*' ? '' : `，周${weekday.split(',').map((value) => WEEKDAYS[Number(value)] ?? value).join('、')}`
  const date = day === '*' ? '' : `，每月 ${day} 日`
  const monthText = month === '*' ? '' : `，${month} 月`
  return `${time}${week}${date}${monthText}`
}

export function isValidCron(expression: string) {
  const fields = expression.trim().split(/\s+/)
  return fields.length === 5 && fields.every((field) => /^[\d*/,-]+$/.test(field))
}

export function nextCronRuns(expression: string, limit = 5) {
  if (!isValidCron(expression)) return []
  const [minute, hour, day, month, weekday] = expression.trim().split(/\s+/)
  const output: Date[] = []
  const cursor = new Date()
  cursor.setSeconds(0, 0)
  cursor.setMinutes(cursor.getMinutes() + 1)
  for (let count = 0; count < 525_600 && output.length < limit; count += 1) {
    if (matches(minute, cursor.getMinutes(), 0) && matches(hour, cursor.getHours(), 0) && matches(day, cursor.getDate(), 1) && matches(month, cursor.getMonth() + 1, 1) && matches(weekday, cursor.getDay(), 0)) output.push(new Date(cursor))
    cursor.setMinutes(cursor.getMinutes() + 1)
  }
  return output.map((date) => new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false }).format(date))
}

function matches(field: string, value: number, min: number) {
  return field.split(',').some((part) => {
    if (part === '*') return true
    if (part.startsWith('*/')) { const step = Number(part.slice(2)); return Number.isInteger(step) && step > 0 && (value - min) % step === 0 }
    if (part.includes('/')) { const [start, step] = part.split('/').map(Number); return Number.isInteger(start) && Number.isInteger(step) && step > 0 && value >= start && (value - start) % step === 0 }
    if (part.includes('-')) { const [start, end] = part.split('-').map(Number); return Number.isInteger(start) && Number.isInteger(end) && value >= start && value <= end }
    return Number(part) === value
  })
}
