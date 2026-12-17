import { ChangeEvent, useCallback, useEffect, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import {
  practiceApi,
  PracticeInstance,
  StartedPractice,
  PracticeFile,
} from '../../api/practice'
import { ResultImages } from '../../components/practice/ResultImages'
import { SessionDocuments } from './SessionDocuments'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { ErrorBanner } from '../../components/ui/ErrorBanner'
import { Icon } from '../../components/ui/Icon'
import { useToast } from '../../components/ui/useToast'
import { useElapsed } from '../../components/practice/useTodos'

export function PracticeSessionPage() {
  const { id = '' } = useParams()
  const [params] = useSearchParams()
  const instanceId = params.get('instance') ?? undefined

  const [session, setSession] = useState<StartedPractice>()
  const [error, setError] = useState<string>()
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    let active = true
    setError(undefined)
    setSession(undefined)
    // Defer starting until the route has mounted, including React's development remount.
    const handle = window.setTimeout(() => {
      practiceApi
        .start(id, instanceId)
        .then((data) => {
          if (active) setSession(data)
        })
        .catch((e) => {
          if (active) setError(messageOf(e))
        })
    }, 0)
    return () => {
      active = false
      window.clearTimeout(handle)
    }
  }, [id, instanceId, attempt])
  if (!session)
    return (
      <main className="p-session">
        <Link className="p-practice__back c-inline" to={'/practices/' + id}>
          <Icon name="back" />
          返回练习
        </Link>
        {error ? (
          <ErrorBanner
            message={error}
            onRetry={() => setAttempt((n) => n + 1)}
          />
        ) : (
          <section
            aria-label="正在加载练习"
            className="c-skeleton c-skeleton--large"
          />
        )}
      </main>
    )
  return <Work key={session.instance.id} started={session} />
}
interface Draft {
  answers: Record<string, string>
  note: string
  passed: boolean
}
function readDraft(key: string): Draft {
  try {
    const draft = sessionStorage.getItem(key)
    if (draft) return JSON.parse(draft) as Draft
  } catch {
    return { answers: {}, note: '', passed: true }
  }
  return { answers: {}, note: '', passed: true }
}
function Work({ started }: { started: StartedPractice }) {
  const { pushToast } = useToast()
  const { practice, question } = started
  const id = practice.id
  const [instance, setInstance] = useState(started.instance)
  const key = 'learnloop.draft.' + instance.id
  const [draft, setDraft] = useState(() => readDraft(key))
  const { answers, note, passed } = draft
  const [busy, setBusy] = useState(false)
  const [confirm, setConfirm] = useState(false)
  const [missing, setMissing] = useState(false)
  const [files, setFiles] = useState<PracticeFile[]>([])
  const [rescheduled, setRescheduled] = useState(false)
  const elapsed = useElapsed(instance)
  const done = instance.status === 'completed'
  const running = instance.timerStatus === 'running'
  const required = question?.cells.flat().filter((cell) => cell.required) ?? []
  const unanswered = required.filter((cell) => !answers[cell.id]?.trim())
  useEffect(() => {
    try {
      if (done) sessionStorage.removeItem(key)
      else sessionStorage.setItem(key, JSON.stringify(draft))
    } catch {
      pushToast('浏览器无法暂存答案，请在离开前提交。', 'error')
    }
  }, [draft, done, key, pushToast])

  const toggle = useCallback(async () => {
    try {
      setBusy(true)
      setInstance(await practiceApi[running ? 'pause' : 'resume'](instance.id))
    } catch (e) {
      pushToast(messageOf(e), 'error')
    } finally {
      setBusy(false)
    }
  }, [instance.id, running, pushToast])
  const review = useCallback(() => {
    if (unanswered.length) {
      setMissing(true)
      document
        .querySelector<HTMLInputElement>(
          '.c-table-filler input:placeholder-shown',
        )
        ?.focus()
      return
    }
    setConfirm(true)
  }, [unanswered.length])
  useEffect(() => {
    function keydown(event: KeyboardEvent) {
      if (
        done ||
        busy ||
        confirm ||
        document.querySelector('[aria-modal=true]') ||
        event.repeat ||
        event.isComposing
      )
        return
      if (event.key === 'Enter' && (event.ctrlKey || event.metaKey)) {
        event.preventDefault()
        review()
      }
      if (event.code === 'Space' && event.target === document.body) {
        event.preventDefault()
        void toggle()
      }
    }
    window.addEventListener('keydown', keydown)
    return () => window.removeEventListener('keydown', keydown)
  }, [toggle, review, done, busy, confirm])
  async function submit() {
    try {
      setBusy(true)
      const result = question
        ? (
            await practiceApi.submitTable(
              id,
              instance.id,
              required.map((cell) => ({
                cellId: cell.id,
                value: answers[cell.id],
              })),
            )
          ).instance
        : await practiceApi.submitOffline(id, instance.id, note, passed)
      setInstance(result)
      setConfirm(false)
      pushToast('练习已提交，今天的打卡也完成了', 'success')
    } catch (e) {
      pushToast(messageOf(e), 'error')
    } finally {
      setBusy(false)
    }
  }
  async function upload(event: ChangeEvent<HTMLInputElement>) {
    const selected = Array.from(event.target.files ?? [])
    event.target.value = ''
    try {
      setBusy(true)
      for (const file of selected) {
        if (!/\.(jpe?g|png|gif|webp)$/i.test(file.name))
          throw new Error('请上传 JPG、PNG、GIF 或 WebP 图片。')
        if (file.size > 20 * 1024 * 1024)
          throw new Error('每张图片不能超过 20 MB。')
        const data = new FormData()
        data.set('file', file)
        data.set('kind', 'result_image')
        data.set('instanceId', instance.id)
        const item = await practiceApi.uploadFile(id, data)
        setFiles((prev) => [...prev, item])
      }
      if (selected.length) pushToast('已上传结果图片', 'success')
    } catch (e) {
      pushToast(messageOf(e), 'error')
    } finally {
      setBusy(false)
    }
  }
  async function reschedule() {
    try {
      setBusy(true)
      await practiceApi.rescheduleTomorrow(id, instance.id)
      setRescheduled(true)
      pushToast('已安排明天复习', 'success')
    } catch (e) {
      pushToast(messageOf(e), 'error')
    } finally {
      setBusy(false)
    }
  }
  return (
    <main className="p-session">
      <header className="p-session__top">
        <div>
          <p className="p-eyebrow">
            {question ? '填表' : '线下'}练习 · {instance.scheduledDate}
          </p>
          <h1>{practice.title}</h1>
        </div>
        <div className="p-session__timer">
          <strong>{elapsed}</strong>
          <small>{done ? '用时' : running ? '正在计时' : '已暂停'}</small>
        </div>
        {!done && (
          <Button disabled={busy} onClick={() => void toggle()}>
            {running ? '暂停' : '继续计时'}
          </Button>
        )}
        <Link className="c-button" to={'/practices/' + id}>
          {done ? '返回练习' : '退出会话'}
        </Link>
      </header>
      <section className="p-session__work c-panel">
        {done ? (
          <>
            <div
              className={
                'p-session__result ' +
                (instance.passed ? 'is-passed' : 'is-failed')
              }
            >
              <h2>{instance.passed ? '练习合格' : '本次未达标'}</h2>
              <p>
                {instance.totalCount > 0
                  ? '正确 ' +
                    instance.correctCount +
                    ' / ' +
                    instance.totalCount +
                    ' · ' +
                    Math.round(
                      (instance.correctCount / instance.totalCount) * 100,
                    ) +
                    '%'
                  : instance.completionNote}
              </p>
              <small>已记录本次练习并完成今日打卡</small>
            </div>
            {question && <Results instance={instance} started={started} />}
          </>
        ) : question ? (
          <>
            <div className="p-section-heading">
              <h2>填表作答</h2>
              <strong>
                已填 {required.length - unanswered.length} / {required.length}
              </strong>
            </div>
            <p>填写所有空格后统一判定，忽略首尾空白和大小写。</p>
            <div className="c-table-filler">
              {question.cells.map((row, r) => (
                <div className="c-table-filler__row" key={r}>
                  {row.map((cell, c) =>
                    cell.required ? (
                      <input
                        key={cell.id}
                        aria-label={
                          '第 ' + (r + 1) + ' 行第 ' + (c + 1) + ' 列答案'
                        }
                        aria-invalid={missing && !answers[cell.id]?.trim()}
                        placeholder="填写答案"
                        value={answers[cell.id] ?? ''}
                        onChange={(e) =>
                          setDraft({
                            ...draft,
                            answers: { ...answers, [cell.id]: e.target.value },
                          })
                        }
                      />
                    ) : (
                      <span key={cell.id}>{cell.value}</span>
                    ),
                  )}
                </div>
              ))}
            </div>
            {missing && unanswered.length > 0 && (
              <p role="alert" className="c-field-error">
                还有 {unanswered.length} 格未填写，请补齐后再提交。
              </p>
            )}
          </>
        ) : (
          <>
            <h2>线下练习记录</h2>
            <SessionDocuments practiceId={id} />
            <label>
              练习说明
              <textarea
                value={note}
                onChange={(e) => setDraft({ ...draft, note: e.target.value })}
                rows={4}
                placeholder="记录完成的内容和需要订正的题目（可选）"
              />
            </label>
            <label>
              自评结果
              <select
                value={String(passed)}
                onChange={(e) =>
                  setDraft({ ...draft, passed: e.target.value === 'true' })
                }
              >
                <option value="true">合格</option>
                <option value="false">不合格</option>
              </select>
            </label>
            <label className="c-button c-file-input">
              <Icon name="plus" />
              上传结果图片
              <input
                accept="image/*"
                multiple
                disabled={busy}
                onChange={upload}
                type="file"
              />
            </label>
          </>
        )}
        {!question && (
          <ResultImages
            practiceId={id}
            instanceId={instance.id}
            uploaded={files}
          />
        )}
        <footer className="c-form-actions">
          {done ? (
            <>
              {!instance.passed && (
                <Button
                  loading={busy}
                  disabled={rescheduled}
                  onClick={() => void reschedule()}
                >
                  {rescheduled ? '已安排明天复习' : '重新安排到明天'}
                </Button>
              )}
              <Link to="/" className="c-button c-button--primary">
                返回看板
              </Link>
            </>
          ) : (
            <>
              <small>
                {running ? '退出后继续计时，可先暂停。' : '当前已暂停。'}
                本标签页会暂存作答。
              </small>
              <Button loading={busy} variant="primary" onClick={review}>
                提交并结束练习
              </Button>
            </>
          )}
        </footer>
      </section>
      {confirm && (
        <ConfirmDialog
          title="提交这次练习？"
          danger={false}
          description={
            '「' +
            practice.title +
            '」 · 用时 ' +
            elapsed +
            ' · ' +
            (question
              ? '已填写 ' + required.length + ' 格'
              : passed
                ? '自评合格'
                : '自评不合格') +
            '。提交后将结束计时，结果无法修改。'
          }
          actionLabel="确认提交"
          loading={busy}
          onCancel={() => setConfirm(false)}
          onConfirm={() => void submit()}
        />
      )}
    </main>
  )
}
function Results({
  instance,
  started,
}: {
  instance: PracticeInstance
  started: StartedPractice
}) {
  const raw = instance.resultJson
  if (!raw) return <p>本次没有逐项记录。</p>
  try {
    const result = JSON.parse(raw) as {
      correct: Record<string, boolean>
      answers: Record<string, string>
    }
    return (
      <section className="p-session__answers">
        <h2>逐项结果</h2>
        {started.question?.cells.map((row, r) =>
          row.map(
            (cell, c) =>
              cell.required && (
                <p
                  key={cell.id}
                  className={
                    result.correct[cell.id] ? 'is-correct' : 'is-incorrect'
                  }
                >
                  <strong>
                    {result.correct[cell.id] ? '✓ 正确' : '需订正'} · {r + 1} 行{' '}
                    {c + 1} 列
                  </strong>
                  <span>
                    正确答案：{started.practice.table.cells[r][c].value}
                  </span>
                  {!result.correct[cell.id] && (
                    <span>你的答案：{result.answers[cell.id]}</span>
                  )}
                </p>
              ),
          ),
        )}
      </section>
    )
  } catch {
    return <p>无法读取逐项记录，已保留本次总成绩。</p>
  }
}
function messageOf(error: unknown) {
  return error instanceof Error ? error.message : '暂时无法处理练习，请重试。'
}
