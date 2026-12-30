import { useEffect, useState } from 'react'

// Only restore local edits if the server copy they were based on is unchanged.
export function useStudyDraft<T>(id: string, saved: T) {
  const key = 'study-draft-answer-' + id
  const base = JSON.stringify(saved)
  const [value, setValue] = useState<T>(() => {
    const raw = sessionStorage.getItem(key)
    if (!raw) return saved
    const pending = JSON.parse(raw) as { base: string; value: T }
    return pending.base === base ? pending.value : saved
  })
  const raw = JSON.stringify(value)
  const dirty = raw !== base
  useEffect(() => {
    if (dirty) sessionStorage.setItem(key, JSON.stringify({ base, value }))
    else sessionStorage.removeItem(key)
  }, [base, dirty, key, value])
  return {
    value,
    setValue,
    dirty,
    raw,
    clear: () => sessionStorage.removeItem(key),
  }
}
