import { useEffect, useState } from 'react'

// A cached edit belongs to this tab and to the exact server copy it was based on.
export function useStudyDraft<T>(
  id: string,
  saved: T,
  accept?: (v: T) => boolean,
) {
  const key = 'study-draft-answer-' + id
  const base = JSON.stringify(saved)
  const [localAvailable, setLocalAvailable] = useState(true)
  const [value, setValue] = useState<T>(() => {
    try {
      const raw = sessionStorage.getItem(key)
      if (!raw) return saved
      const pending = JSON.parse(raw) as { base: string; value: T }
      if (
        pending?.base !== base ||
        pending.value == null ||
        (accept && !accept(pending.value))
      )
        return saved
      return pending.value
    } catch {
      // A damaged entry or a disabled storage API must not lock out a timed exam.
      return saved
    }
  })
  const raw = JSON.stringify(value)
  const dirty = raw !== base
  useEffect(() => {
    try {
      if (dirty) sessionStorage.setItem(key, JSON.stringify({ base, value }))
      else sessionStorage.removeItem(key)
      setLocalAvailable(true)
    } catch {
      setLocalAvailable(false)
    }
  }, [base, dirty, key, value])
  return {
    value,
    setValue,
    dirty,
    raw,
    localAvailable,
    clear: () => {
      try {
        sessionStorage.removeItem(key)
      } catch {
        setLocalAvailable(false)
      }
    },
  }
}
