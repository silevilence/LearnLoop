import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import type { Writing } from '../../types/study'
import { Button } from '../../components/ui/Button'
import { NotePicker } from './NotePicker'
import type { StudyActions } from './useStudy'

export function SourcePanel({
  taskId,
  w,
  append,
  all,
}: {
  taskId: string
  w: Writing
  all: Writing[]
  append: (i: number, v: string) => void
}) {
  const [open, setOpen] = useState(false)
  const [index, setIndex] = useState(0)
  const outline = all.find(
    (a) =>
      a.kind === 'outline' &&
      a.submitted &&
      !a.focus &&
      a.materialId === w.materialId,
  )
  return (
    <div className="p-study__stack">
      <div className="p-study__actions">
        <Button onClick={() => setOpen(!open)}>
          {open ? '收起笔记' : '从项目笔记选材'}
        </Button>
        {open && w.items.length > 1 && (
          <select
            aria-label="填入提纲位置"
            value={index}
            onChange={(e) => setIndex(Number(e.target.value))}
          >
            {w.items.map((it, i) => (
              <option key={i} value={i}>
                {it.prompt}
              </option>
            ))}
          </select>
        )}
      </div>
      {open && (
        <NotePicker
          taskId={taskId}
          onSelect={(note) => append(index, note.content)}
        />
      )}
      {outline && w.kind !== 'outline' && (
        <details>
          <summary>对照最近的提纲</summary>
          {outline.items.map((it, i) => (
            <p key={i}>
              <b>{it.prompt}</b> · {it.text}
            </p>
          ))}
        </details>
      )}
    </div>
  )
}

export function WritingTools({
  w,
  data,
  busy,
  send,
}: StudyActions & { w: Writing }) {
  const [, setParams] = useSearchParams()
  const older =
    data.writings?.filter(
      (a) => a.id !== w.id && a.kind === w.kind && a.submitted,
    ) ?? []
  const [id, setId] = useState(w.parent ?? older[0]?.id)
  const previous = older.find((a) => a.id === id)
  const next = data.writings?.find((a) => a.parent === w.id && !a.focus)
  async function copy() {
    const newVersion = (
      await send(
        { action: 'newDraft', attempt: w.id },
        '已复制原文，请在新稿上修改',
      )
    )?.writings?.[0]
    if (newVersion) setParams({ writing: newVersion.id })
  }
  return (
    <section className="c-panel p-study__stack">
      <div className="p-study__actions">
        {next ? (
          <Link className="c-button" to={'?writing=' + next.id}>
            查看下一稿
          </Link>
        ) : (
          <Button disabled={busy} onClick={() => void copy()}>
            复制为新稿
          </Button>
        )}
        {older.length > 0 && (
          <label>
            对照稿{' '}
            <select value={id} onChange={(e) => setId(e.target.value)}>
              {older.map((a, i) => (
                <option key={a.id} value={a.id}>
                  {a.title} · 第 {a.version} 版 · {a.submitted} · 记录{' '}
                  {older.length - i}
                </option>
              ))}
            </select>
          </label>
        )}
      </div>
      {previous && (
        <div className="p-study__compare">
          {[previous, w].map((a) => (
            <div key={a.id} className="p-study__stack">
              <strong>
                {a === w ? '本稿' : '对照稿'} · {a.title}
              </strong>
              {a.items.map((it, i) => (
                <div key={i}>
                  <p>{it.text}</p>
                  {it.points?.map((p) => (
                    <small key={p.id}>
                      {p.name} ·{' '}
                      {p.mark === 'met'
                        ? '已满足'
                        : p.mark === 'missed'
                          ? '遗漏'
                          : '待核对'}{' '}
                    </small>
                  ))}
                </div>
              ))}
            </div>
          ))}
        </div>
      )}
    </section>
  )
}
