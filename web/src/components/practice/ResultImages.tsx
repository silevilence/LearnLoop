import { useEffect, useState } from 'react'
import { practiceApi, PracticeFile } from '../../api/practice'
import { Button } from '../ui/Button'
export function ResultImages({
  practiceId,
  instanceId,
  uploaded,
}: {
  practiceId: string
  instanceId: string
  uploaded?: PracticeFile[]
}) {
  const [saved, setSaved] = useState<PracticeFile[]>()
  const [failed, setFailed] = useState(false)
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    let active = true
    setFailed(false)
    practiceApi
      .listFiles(practiceId, instanceId)
      .then((items) => {
        if (active)
          setSaved(items.filter((file) => file.kind === 'result_image'))
      })
      .catch(() => {
        if (active) setFailed(true)
      })
    return () => {
      active = false
    }
  }, [practiceId, instanceId, attempt])
  const files = [
    ...(saved ?? []),
    ...(uploaded ?? []).filter(
      (file) => !saved?.some((item) => item.id === file.id),
    ),
  ]
  return (
    <>
      {failed ? (
        <Button onClick={() => setAttempt((n) => n + 1)}>
          重新加载结果图片
        </Button>
      ) : !saved ? (
        <small role="status">正在加载图片…</small>
      ) : !uploaded && !files.length ? (
        <small>本次没有上传图片</small>
      ) : null}
      {files.length > 0 && (
        <div className="p-result-images">
          {files.map((file) => (
            <a key={file.id} href={file.url} target="_blank" rel="noreferrer">
              <img loading="lazy" alt="" src={file.url} />
              {file.name}
            </a>
          ))}
        </div>
      )}
    </>
  )
}
