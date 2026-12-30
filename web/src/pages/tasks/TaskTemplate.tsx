import { useState, useEffect } from 'react'
import { learningApi, type TaskInput } from '../../api/learning'

export function TaskTemplate({
  form,
  onChange,
}: {
  form: TaskInput
  onChange: (value: TaskInput) => void
}) {
  const [enabled, setEnabled] = useState<boolean>()
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    let active = true
    learningApi
      .templates()
      .then((items) => {
        if (active)
          setEnabled(Array.isArray(items) && items.includes('analyst'))
      })
      .catch(() => {
        if (active) setFailed(true)
      })
    return () => {
      active = false
    }
  }, [])
  if (failed)
    return <small>模板暂不可用，创建普通任务后仍可从学习路线选课。</small>
  if (enabled === undefined) return <small>正在读取可用模板…</small>
  if (!enabled) return null
  return (
    <label>
      备考模板
      <select
        value={form.template ?? ''}
        onChange={(e) => {
          const template = e.target.value === 'analyst' ? 'analyst' : undefined
          onChange({
            ...form,
            template,
            title:
              template && !form.title.trim()
                ? '软考 · 系统分析师备考'
                : form.title,
          })
        }}
      >
        <option value="">普通学习任务</option>
        <option value="analyst">软考高级 · 系统分析师（三科）</option>
      </select>
    </label>
  )
}
