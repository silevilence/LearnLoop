import { useEffect, useState } from 'react'
import { learningApi, type Material, type StudyNote } from '../../api/learning'
import { Button } from '../../components/ui/Button'
import { ErrorBanner } from '../../components/ui/ErrorBanner'

export function NotePicker({
  taskId,
  onSelect,
  label = '引用这条笔记',
}: {
  taskId: string
  onSelect?: (note: StudyNote) => void
  label?: string
}) {
  const [materials, setMaterials] = useState<Material[]>()
  const [id, setId] = useState('')
  const [notes, setNotes] = useState<StudyNote[]>()
  const [error, setError] = useState<string>()
  const [retry, setRetry] = useState(0)
  useEffect(() => {
    let active = true
    setError(undefined)
    const load = async () => {
      if (!id) {
        const list = await learningApi.listMaterials(taskId)
        if (active) setMaterials(list)
      } else {
        const list = await learningApi.listNotes(id)
        if (active) setNotes(list)
      }
    }
    void load().catch((e: Error) => {
      if (active) setError(e.message)
    })
    return () => {
      active = false
    }
  }, [id, taskId, retry])
  return (
    <div className="p-study__stack">
      {materials?.length ? (
        <select
          aria-label="选择教材"
          value={id}
          onChange={(e) => {
            setId(e.target.value)
            setNotes(undefined)
          }}
        >
          <option value="">选择教材或项目资料</option>
          {materials.map((m) => (
            <option key={m.id} value={m.id}>
              {m.title}
            </option>
          ))}
        </select>
      ) : (
        materials && (
          <p>这个任务还没有教材{onSelect ? '，可以直接手写。' : '。'}</p>
        )
      )}
      {error ? (
        <ErrorBanner message={error} onRetry={() => setRetry((n) => n + 1)} />
      ) : !materials || (id && !notes) ? (
        <p>正在读取资料…</p>
      ) : null}
      {notes?.length === 0 && <p>此教材暂无笔记。</p>}
      {notes?.map((n) => (
        <details key={n.id}>
          <summary>{n.title}</summary>
          <p>{n.content}</p>
          {onSelect && <Button onClick={() => onSelect(n)}>{label}</Button>}
        </details>
      ))}
    </div>
  )
}
