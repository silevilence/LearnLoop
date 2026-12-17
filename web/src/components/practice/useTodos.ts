import { useCallback, useEffect, useState } from 'react'
import { useLocation, useOutletContext } from 'react-router-dom'
import { practiceApi, PracticeTodo, PracticeInstance } from '../../api/practice'

export function usePendingPractices() {
  const { key } = useLocation()
  const [todos, setTodos] = useState<PracticeTodo[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string>()
  const [revision, setRevision] = useState(0)
  const refresh = useCallback(() => setRevision((n) => n + 1), [])
  useEffect(() => {
    let active = true
    setLoading(true)
    setError(undefined)
    practiceApi
      .listTodos()
      .then((items) => {
        if (active) setTodos(items)
      })
      .catch((e: unknown) => {
        if (active)
          setError(e instanceof Error ? e.message : '无法加载待办，请重试')
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [key, revision])
  return { todos, loading, error, refresh }
}
export function useTodos() {
  return useOutletContext<ReturnType<typeof usePendingPractices>>()
}
export function runLink(todo: PracticeTodo) {
  return (
    '/practice/' +
    todo.practice.id +
    '/run?instance=' +
    encodeURIComponent(todo.instance.id)
  )
}
export function useElapsed(instance?: PracticeInstance) {
  const [now, setNow] = useState(Date.now)
  const since =
    instance?.timerStatus === 'running' ? instance.timerStartedAt : undefined
  useEffect(() => {
    if (!since) return
    setNow(Date.now())
    const handle = window.setInterval(() => setNow(Date.now()), 1000)
    return () => window.clearInterval(handle)
  }, [since])
  const elapsed =
    (instance?.activeSeconds ?? 0) +
    (since ? Math.max(0, Math.floor((now - Date.parse(since)) / 1000)) : 0)
  return [Math.floor(elapsed / 60), elapsed % 60]
    .map((n) => String(n).padStart(2, '0'))
    .join(':')
}
