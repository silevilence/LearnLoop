import { useCallback, useEffect, useRef, useState } from 'react'

// One writer for both pause and interval saves. A failed edit waits for user input.
export function useTimedSave(
  dirty: boolean,
  busy: boolean,
  value: string,
  save: () => Promise<unknown>,
) {
  const [failed, setFailed] = useState<string>()
  const last = useRef<string | undefined>(undefined)
  const latest = useRef({ save, value })
  const saving = useRef(false)
  useEffect(() => {
    latest.current = { save, value }
    if (!dirty) last.current = undefined
  }, [save, value, dirty])
  const run = useCallback(async () => {
    const { save, value } = latest.current
    if (saving.current || last.current === value) return
    saving.current = true
    last.current = value
    try {
      const ok = await save()
      setFailed(ok ? undefined : value)
    } finally {
      saving.current = false
    }
  }, [])
  useEffect(() => {
    if (!dirty || busy) return
    const id = window.setInterval(() => void run(), 4000)
    const onBlur = () => {
      if (document.hidden) void run()
    }
    const online = () => {
      last.current = undefined
      void run()
    }
    window.addEventListener('online', online)
    document.addEventListener('visibilitychange', onBlur)
    return () => {
      window.clearInterval(id)
      window.removeEventListener('online', online)
      document.removeEventListener('visibilitychange', onBlur)
    }
  }, [dirty, busy, run])
  useEffect(() => {
    if (!dirty || busy) return
    const id = window.setTimeout(() => void run(), 650)
    return () => window.clearTimeout(id)
  }, [dirty, busy, run, value])
  return failed === value && dirty
    ? '未同步，请手动保存'
    : dirty
      ? '等待同步'
      : '已同步'
}
