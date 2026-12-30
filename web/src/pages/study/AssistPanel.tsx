import { useState } from 'react'
import { studyApi } from '../../api/study'
import { type Draft, type Study } from '../../types/study'
import { Button } from '../../components/ui/Button'
import { NotePicker } from './NotePicker'

interface Props {
  provider: NonNullable<Study['ai']>
  taskId: string
  onApply: (draft: Draft, variants: boolean) => void
}
export function AssistPanel({ provider, taskId, onApply }: Props) {
  const [source, setSource] = useState('')
  const [text, setText] = useState('')
  const [target, setTarget] = useState<'lesson' | 'variants'>('lesson')
  const [pick, setPick] = useState(false)
  const [busy, setBusy] = useState(false)
  const [draft, setDraft] = useState<Draft>()
  const [error, setError] = useState('')
  async function generate() {
    setBusy(true)
    setError('')
    setDraft(undefined)
    try {
      setDraft(await studyApi.assist(taskId, { source, text, target }))
    } catch (e) {
      setError(e instanceof Error ? e.message : '生成失败，可手工编写。')
    } finally {
      setBusy(false)
    }
  }
  return (
    <details className="c-panel">
      <summary>AI 辅助编写 · 可选</summary>
      <div className="p-study__stack p-study__editor">
        <p>
          点击生成后，仅把下面的摘录和生成目标发给 {provider.host} 的{' '}
          {provider.model}。先删除个人和客户信息。来源保存在草稿里。
        </p>
        <div>
          <Button disabled={busy} onClick={() => setPick(!pick)}>
            {pick ? '收起资料' : '从当前任务选择笔记'}
          </Button>
        </div>
        {pick && !busy && (
          <NotePicker
            taskId={taskId}
            label="选作材料"
            onSelect={(n) => {
              setSource(n.title)
              setText(n.content)
              setPick(false)
              setDraft(undefined)
            }}
          />
        )}
        <label>
          选材来源
          <input
            disabled={busy}
            value={source}
            maxLength={300}
            onChange={(e) => {
              setSource(e.target.value)
              setDraft(undefined)
            }}
          />
        </label>
        <label>
          待发送摘录
          <textarea
            disabled={busy}
            rows={6}
            value={text}
            onChange={(e) => {
              setText(e.target.value)
              setDraft(undefined)
            }}
          />
        </label>
        <small>{text.length} / 12000 字符</small>
        <label>
          生成目标
          <select
            disabled={busy}
            value={target}
            onChange={(e) => {
              setTarget(e.target.value === 'lesson' ? 'lesson' : 'variants')
              setDraft(undefined)
            }}
          >
            <option value="lesson">完整课程草稿</option>
            <option value="variants">只追加变式题</option>
          </select>
        </label>
        <div>
          <Button
            loading={busy}
            disabled={!source.trim() || !text.trim() || text.length > 12000}
            onClick={() => void generate()}
          >
            发送摘录并生成草稿
          </Button>
        </div>
        {error && <p role="alert">{error}</p>}
        {draft && (
          <div className="p-study__insight">
            <h3>{draft.title}</h3>
            {target === 'lesson' && <p>{draft.body}</p>}
            {draft.questions.map((q, i) => (
              <p key={i}>
                {i + 1}. {q.prompt} · 拟答 {q.options[q.answer ?? 0]}
                <br />
                {q.explanation}
              </p>
            ))}
            <small>
              {draft.source} · 请对照原文检查题意、答案与解析。
              {target === 'lesson'
                ? '填入会替换当前编辑内容。'
                : '变式题将附在已有题目之后。'}
            </small>
            <div>
              <Button
                onClick={() => {
                  onApply(draft, target === 'variants')
                  setDraft(undefined)
                }}
              >
                {target === 'lesson'
                  ? '用这份草稿填入编辑器'
                  : '把变式题追加到编辑器'}
              </Button>
            </div>
          </div>
        )}
      </div>
    </details>
  )
}
