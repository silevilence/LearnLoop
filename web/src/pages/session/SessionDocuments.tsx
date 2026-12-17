import { useEffect, useState } from 'react'
import { practiceApi, PracticeFile } from '../../api/practice'
import { Button } from '../../components/ui/Button'
import { Icon } from '../../components/ui/Icon'
import { PdfPreviewDialog } from '../../components/practice/PdfPreviewDialog'

export function SessionDocuments({ practiceId }: { practiceId: string }) {
  const [items, setItems] = useState<PracticeFile[]>()
  const [preview, setPreview] = useState<PracticeFile>()
  const [failed, setFailed] = useState(false)
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    let active = true
    setFailed(false)
    practiceApi
      .listFiles(practiceId)
      .then((files) => {
        if (active) setItems(files.filter((file) => file.kind === 'document'))
      })
      .catch(() => {
        if (active) setFailed(true)
      })
    return () => {
      active = false
    }
  }, [practiceId, attempt])
  if (failed)
    return (
      <Button onClick={() => setAttempt((n) => n + 1)}>重新加载 PDF</Button>
    )
  if (!items) return <small role="status">正在加载练习材料…</small>
  if (!items.length) return null
  return (
    <div className="p-inline-actions">
      {items.map((file) => (
        <Button key={file.id} onClick={() => setPreview(file)}>
          <Icon name="note" />
          {file.role === 'answer' ? '答案' : '习题'} · {file.name}
        </Button>
      ))}
      {preview && (
        <PdfPreviewDialog
          file={preview}
          onClose={() => setPreview(undefined)}
        />
      )}
    </div>
  )
}
