import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import type { Draft, DraftQuestion } from '../../types/study'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { AssistPanel } from './AssistPanel'
import type { StudyActions } from './useStudy'

function blank(): DraftQuestion {
  return {
    prompt: '',
    options: ['', ''],
    hint: '',
    answer: null,
    explanation: '',
    source: '',
    location: 'body',
  }
}
const initial: Draft = {
  title: '',
  body: '',
  goal: '',
  template: '',
  source: '本人编写',
  image: '',
  alt: '',
  link: '',
  questions: [blank()],
}
function filled(q: DraftQuestion) {
  return !!(
    q.prompt ||
    q.options.some(Boolean) ||
    q.hint ||
    q.explanation ||
    q.source ||
    q.answer !== null
  )
}
function validate(draft: Draft) {
  if (
    ![draft.title, draft.goal, draft.body, draft.source].every((x) => x.trim())
  )
    return '请填写课程标题、学习目标、正文和来源。'
  if (draft.image && !draft.alt.trim()) return '请填写图片说明。'
  for (const link of [draft.image, draft.link]) {
    if (link && !/^https?:\/\/[^\s/]+/i.test(link))
      return '请使用有效的 HTTP 或 HTTPS 网址。'
  }
  const seen = new Set<string>()
  for (const [i, q] of draft.questions.entries()) {
    const prefix = '第 ' + (i + 1) + ' 题 · '
    if (
      ![q.prompt, q.hint, q.explanation, ...q.options].every((v) => v.trim()) ||
      q.answer === null
    )
      return prefix + '请补齐题干、选项、答案、提示和解析。'
    if (new Set(q.options.map((o) => o.trim())).size !== q.options.length)
      return prefix + '选项不能重复。'
    if (
      (q.location === 'lab' && !draft.template) ||
      (q.location === 'image' && !draft.image)
    )
      return prefix + '请选择有效的回看位置。'
    const key = q.prompt.replace(/\s/g, '').toLowerCase()
    if (seen.has(key)) return prefix + '题干重复。'
    seen.add(key)
  }
  return ''
}
type Guard = (title: string, run: () => void) => void
export function AuthorPage({ data, send, busy }: StudyActions) {
  const [, setParams] = useSearchParams()
  const key = 'study-draft-' + data.taskId
  const [draft, setDraft] = useState<Draft>(
    () => JSON.parse(sessionStorage.getItem(key) ?? 'null') ?? initial,
  )
  const [confirmed, setConfirmed] = useState(false)
  const [error, setError] = useState('')
  const [pending, setPending] = useState<{ title: string; run: () => void }>()
  const guard: Guard = (title, run) => setPending({ title, run })
  function update(patch: Partial<Draft>) {
    setError('')
    const next = { ...draft, ...patch }
    setDraft(next)
    sessionStorage.setItem(key, JSON.stringify(next))
    setConfirmed(false)
  }
  async function publish() {
    const issue = validate(draft)
    if (issue) {
      setError(issue)
      return
    }
    const saved = await send(
      { action: 'publish', draft, confirmed: true },
      '课程已发布到本任务',
    )
    if (saved) {
      sessionStorage.removeItem(key)
      setParams({ lesson: saved.current })
    }
  }
  function field(id: Exclude<keyof Draft, 'questions'>, name: string) {
    return (
      <label>
        {name}
        <input
          value={draft[id]}
          onChange={(e) => update({ [id]: e.target.value })}
        />
      </label>
    )
  }
  return (
    <>
      <section className="c-panel p-study__intro">
        <small>{data.title} · 自建课程</small>
        <h1>把一个目标写成一课</h1>
        <p>
          一节课练一个考点。加一道不同的题，答错后就能换题复测。发布前的内容暂存于当前标签页。
        </p>
      </section>
      <fieldset className="p-study__stack p-study__form" disabled={busy}>
        {data.ai && (
          <AssistPanel
            provider={data.ai}
            taskId={data.taskId}
            onApply={(result, variants) => {
              if (!variants) {
                if (JSON.stringify(draft) !== JSON.stringify(initial)) {
                  guard('用 AI 草稿替换已填内容？', () => update(result))
                } else update(result)
                return
              }
              const existing = draft.questions.filter(filled)
              update({ questions: [...existing, ...result.questions] })
            }}
          />
        )}
        <section className="c-panel p-study__stack p-study__editor">
          <h2>课程内容</h2>
          {field('title', '课程标题')}
          {field('goal', '学习目标')}
          <label>
            正文
            <textarea
              value={draft.body}
              rows={6}
              onChange={(e) => update({ body: e.target.value })}
            />
          </label>
          {field('source', '材料来源')}
          {field('image', '插图网址（可选）')}
          {draft.image && field('alt', '图片说明')}
          {field('link', '参考链接（可选）')}
          <label>
            实验模板
            <select
              value={draft.template}
              onChange={(e) => update({ template: e.target.value })}
            >
              <option value="">只用正文</option>
              <option value="flow">调节网络容量</option>
              <option value="route">比较最短路径</option>
              <option value="tree">比较建网造价</option>
              <option value="dfd">补齐数据流图</option>
            </select>
          </label>
          {draft.template && (
            <small>
              复用内置课程的暖身题与实验。下面的正式练习请写成可以独立阅读的单选题。
            </small>
          )}
        </section>
        {draft.questions.map((q, i) => (
          <section key={i} className="c-panel p-study__stack p-study__editor">
            <div className="p-study__row">
              <h2>单选题 {i + 1}</h2>
              {draft.questions.length > 1 && (
                <Button
                  onClick={() => {
                    const drop = () =>
                      update({
                        questions: draft.questions.filter((_, k) => i !== k),
                      })
                    if (filled(q))
                      guard('移除已填写的第 ' + (i + 1) + ' 题？', drop)
                    else drop()
                  }}
                >
                  移除此题
                </Button>
              )}
            </div>
            <QuestionFields
              guard={guard}
              q={q}
              draft={draft}
              onChange={(patch) =>
                update({
                  questions: draft.questions.map((it, k) =>
                    i === k ? { ...q, ...patch } : it,
                  ),
                })
              }
            />
          </section>
        ))}
        <section className="c-panel p-study__stack">
          <div>
            <Button
              disabled={draft.questions.length >= 100}
              onClick={() =>
                update({ questions: [...draft.questions, blank()] })
              }
            >
              再加一道变式题
            </Button>
          </div>
          {draft.questions.length === 1 && (
            <small>只有一道题时可以练习，补齐变式后才能跨天复测。</small>
          )}
          <label>
            <input
              type="checkbox"
              checked={confirmed}
              onChange={(e) => setConfirmed(e.target.checked)}
            />{' '}
            已核对来源、题意、答案与解析
          </label>
          {error && <p role="alert">{error}</p>}
          <div>
            <Button
              loading={busy}
              variant="primary"
              disabled={!confirmed}
              onClick={() => void publish()}
            >
              发布课程
            </Button>
          </div>
        </section>
      </fieldset>
      {pending && (
        <ConfirmDialog
          title={pending.title}
          description="当前填写的内容将被移除，无法撤销。"
          actionLabel={pending.title.includes('AI') ? '确认替换' : '确认移除'}
          onCancel={() => setPending(undefined)}
          onConfirm={() => {
            pending.run()
            setPending(undefined)
          }}
        />
      )}
    </>
  )
}

function QuestionFields({
  guard,
  q,
  draft,
  onChange,
}: {
  q: DraftQuestion
  guard: Guard
  draft: Draft
  onChange: (patch: Partial<DraftQuestion>) => void
}) {
  return (
    <>
      <label>
        题干
        <textarea
          rows={2}
          value={q.prompt}
          onChange={(e) => onChange({ prompt: e.target.value })}
        />
      </label>
      {q.options.map((opt, i) => (
        <label key={i}>
          选项 {i + 1}
          <input
            value={opt}
            onChange={(e) =>
              onChange({
                options: q.options.map((v, k) =>
                  k === i ? e.target.value : v,
                ),
              })
            }
          />
        </label>
      ))}
      <div className="p-study__actions">
        <Button
          disabled={q.options.length >= 8}
          onClick={() => onChange({ options: [...q.options, ''] })}
        >
          添加选项
        </Button>
        {q.options.length > 2 && (
          <Button
            onClick={() => {
              const drop = () =>
                onChange({
                  options: q.options.slice(0, -1),
                  answer: q.answer === q.options.length - 1 ? null : q.answer,
                })
              if (q.options.at(-1)) guard('移除已填写的选项？', drop)
              else drop()
            }}
          >
            移除末项
          </Button>
        )}
      </div>
      <label>
        正确答案
        <select
          value={q.answer ?? ''}
          onChange={(e) =>
            onChange({
              answer: e.target.value === '' ? null : Number(e.target.value),
            })
          }
        >
          <option value="">请选择</option>
          {q.options.map((o, i) => (
            <option value={i} key={i}>
              选项 {i + 1} · {o}
            </option>
          ))}
        </select>
      </label>
      <label>
        提示
        <input
          value={q.hint}
          onChange={(e) => onChange({ hint: e.target.value })}
        />
      </label>
      <label>
        解析
        <textarea
          rows={3}
          value={q.explanation}
          onChange={(e) => onChange({ explanation: e.target.value })}
        />
      </label>
      <label>
        题目来源（默认沿用材料来源）
        <input
          value={q.source}
          placeholder={draft.source}
          onChange={(e) => onChange({ source: e.target.value })}
        />
      </label>
      <label>
        错题回看位置
        <select
          value={q.location}
          onChange={(e) => onChange({ location: e.target.value })}
        >
          <option value="body">正文</option>
          {draft.template && <option value="lab">实验</option>}
          {draft.image && <option value="image">插图</option>}
          {((q.location === 'lab' && !draft.template) ||
            (q.location === 'image' && !draft.image)) && (
            <option value={q.location}>原位置已移除，请重选</option>
          )}
        </select>
      </label>
    </>
  )
}
