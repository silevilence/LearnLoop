import { useEffect, useState, useRef } from 'react'
import { studyApi } from '../../api/study'
import { type Command, type Study } from '../../types/study'
import { useToast } from '../../components/ui/useToast'

export type StudyActions = {
  data: Study
  busy: boolean
  send: (command: Command, message?: string) => Promise<Study | undefined>
}
export function useStudy(taskId: string) {
  const [data, setData] = useState<Study>()
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const locked = useRef(false)
  const [reload, setReload] = useState(0)
  const { pushToast } = useToast()
  useEffect(() => {
    let active = true
    setData(undefined)
    setError(undefined)
    studyApi
      .load(taskId)
      .then((d) => {
        if (active) setData(d)
      })
      .catch((err: Error) => {
        if (active) setError(err.message)
      })
    return () => {
      active = false
    }
  }, [taskId, reload])
  async function send(command: Command, message?: string) {
    if (!data || locked.current) return
    locked.current = true
    setBusy(true)
    try {
      const next = await studyApi.save(data, command)
      setData(next)
      if (message) pushToast(message, 'success')
      return next
    } catch (err) {
      pushToast(
        err instanceof Error ? err.message : '保存失败，请重试',
        'error',
      )
    } finally {
      locked.current = false
      setBusy(false)
    }
  }
  return { data, busy, error, send, retry: () => setReload((n) => n + 1) }
}
