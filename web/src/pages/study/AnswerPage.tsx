import { answerMode } from '../../utils/answerLabels'
import { useState } from 'react'
import { useConfirmShortcut } from '../../hooks/useConfirmShortcut'
import { Link, useSearchParams } from 'react-router-dom'
import type { Answer, Study } from '../../types/study'
import { DailyNext } from './DailySession'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { EmptyState } from '../../components/ui/EmptyState'
import { Diagram } from './Experiment'
import { LessonImage } from './LessonImage'
import { Revisit } from './Mistakes'
import { ScenarioLab } from './ScenarioLab'
import type { StudyActions } from './useStudy'

export function MixedButton({ busy, send }: StudyActions) {
  const [, setParams] = useSearchParams()
  async function begin() {
    const result = await send({ action: 'mixed' })
    if (result?.open) setParams({ answer: result.open.id })
  }
  return (
    <Button disabled={busy} onClick={() => void begin()}>
      图论混合练习 · 判断模型
    </Button>
  )
}

export function PracticeButton({
  data,
  busy,
  send,
  lesson,
}: StudyActions & { lesson: string }) {
  const [, setParams] = useSearchParams()
  async function start() {
    const q = data.open ?? (await send({ action: 'open', lesson }))?.open
    if (q) setParams({ answer: q.id })
  }
  return (
    <Button disabled={busy} onClick={() => void start()}>
      {data.open ? '继续未交题' : '直接练习'}
    </Button>
  )
}

export function AnswerPage({ id, ...actions }: StudyActions & { id: string }) {
  const { data } = actions
  const result = data.history.find((a) => a.id === id)
  if (result) return <AnswerResult answer={result} {...actions} />
  if (!data.open || id !== data.open.id)
    return (
      <EmptyState
        title="未找到这次答题"
        message="请返回学习路线查看作答历史。"
      />
    )
  return <AnswerForm q={data.open} {...actions} />
}

function AnswerForm({
  q,
  send,
  busy,
}: StudyActions & { q: NonNullable<Study['open']> }) {
  const draft = 'study-' + q.id
  const [choice, setChoice] = useState(() =>
    Number(sessionStorage.getItem(draft) ?? -1),
  )
  const [confirm, setConfirm] = useState(false)
  useConfirmShortcut(!busy && !confirm && choice >= 0, () => setConfirm(true))
  async function submit() {
    const result = await send({ action: 'submit', attempt: q.id, choice })
    if (result) sessionStorage.removeItem(draft)
    else setConfirm(false)
  }
  return (
    <section className="c-panel p-study__stack">
      <small>
        {q.mode === 'correction'
          ? '订正练习'
          : q.hint
            ? '辅助练习'
            : '独立作答'}{' '}
        · {q.mode === 'review' ? '跨天复测 · ' : ''}
        {q.repeat ? '旧题重练 · ' : ''}单选
      </small>
      {q.diagnostic && <small>课前短测 · 独立答对后可跳过讲解</small>}
      <h1>{q.prompt}</h1>
      {q.material && <p>{q.material}</p>}
      <Diagram kind={q.kind} question={q} />
      <fieldset className="p-study__options">
        <legend>选择一个答案</legend>
        {q.options.map((o, i) => (
          <label key={o}>
            <input
              type="radio"
              name="choice"
              checked={choice === i}
              onChange={() => {
                setChoice(i)
                sessionStorage.setItem(draft, String(i))
              }}
            />
            {o}
          </label>
        ))}
      </fieldset>
      {q.hint && <p className="p-study__insight">{q.hint}</p>}
      <div className="p-study__actions p-study__submit">
        <Button
          variant="primary"
          disabled={busy || choice < 0}
          onClick={() => setConfirm(true)}
        >
          提交答案
        </Button>
        {!q.hint && (
          <Button
            variant="ghost"
            disabled={busy}
            onClick={() => void send({ action: 'hint', attempt: q.id })}
          >
            看提示（转为辅助练习）
          </Button>
        )}
      </div>
      {confirm && (
        <ConfirmDialog
          title="提交这道题？"
          description={
            '你选了「' + q.options[choice] + '」，提交后会保留本次作答。'
          }
          actionLabel="确认提交"
          danger={false}
          loading={busy}
          onCancel={() => setConfirm(false)}
          onConfirm={() => void submit()}
        />
      )}
    </section>
  )
}
function AnswerResult({
  answer: a,
  ...actions
}: StudyActions & { answer: Answer }) {
  const q = a.question
  const [, setParams] = useSearchParams()
  async function nextBlank(lesson: string) {
    const next = await actions.send({ action: 'open', lesson })
    if (next?.open) setParams({ answer: next.open.id })
  }
  const lesson = actions.data.lessons.find((l) => l.id === a.lesson)
  return (
    <section className="c-panel p-study__stack">
      <small>
        {a.date} · {answerMode(a)} · 第 {a.version} 版
      </small>
      <h1>{a.choice < 0 ? '未作答' : a.correct ? '答对了' : '再想一想'}</h1>
      <h2>{q.prompt}</h2>
      {q.material && <p>{q.material}</p>}
      {actions.data.library?.find((e) => e.id === q.id)?.retired && (
        <p className="p-study__insight">
          此题已停用，保留作答时的判分。
          {actions.data.library.find((e) => e.id === q.id)?.retired}
        </p>
      )}
      <Diagram kind={a.kind} question={q} focus={q.focus?.[a.choice]} />
      <p>
        你的答案 {q.options[a.choice] ?? '未作答'} · 正确答案{' '}
        {q.options[q.answer]}
      </p>
      <div className="p-study__insight">
        <b>{q.feedback[a.choice] ?? '未作答，先看解题思路。'}</b>
        <p>{q.explanation}</p>
      </div>
      <details>
        <summary>查看提示与各选项解析</summary>
        <p>提示 · {q.hint}</p>
        {q.options.map((opt, i) => (
          <p key={opt}>
            {opt} · {q.feedback[i]}
            {i === q.answer ? '（正确）' : ''}
          </p>
        ))}
      </details>
      <DailyNext attempt={a.id} {...actions} />
      {actions.data.reviews?.[a.lesson] && (
        <p>
          {actions.data.reviews[a.lesson].needsVariant
            ? '还缺一道不同的题，请补题后复测。'
            : actions.data.reviews[a.lesson].due
              ? '当前复测日 ' +
                actions.data.reviews[a.lesson].due +
                ' · 订正和看提示都不抵扣复测。'
              : '已通过两次复测，答卷保留在历史中。'}
        </p>
      )}
      <Revisit answer={a} {...actions} />
      {q.nextBlank &&
        !actions.data.history.some(
          (item) =>
            item.lesson === q.nextBlank &&
            item.question.material === q.material,
        ) && (
          <Button
            disabled={actions.busy || !!actions.data.open}
            onClick={() => void nextBlank(q.nextBlank!)}
          >
            继续同一材料的下一空
          </Button>
        )}
      {lesson?.lab && (
        <details className="p-study__stack">
          <summary>回到实验 · {lesson.title}</summary>
          <ScenarioLab
            lab={lesson.lab}
            saved={[Number(q.focus?.[a.choice]?.split(':')[1]) || 1]}
          />
        </details>
      )}
      {q.source && lesson && (
        <details className="p-study__figure">
          <summary>
            回看
            {q.location === 'lab'
              ? '实验'
              : q.location === 'image'
                ? '插图'
                : '正文'}{' '}
            · {q.source}
          </summary>
          {q.location === 'image' ? (
            <LessonImage lesson={lesson} />
          ) : q.location === 'lab' ? (
            <Link to={'?lesson=' + lesson.id} className="p-study__link">
              打开本课实验
            </Link>
          ) : (
            <p>{lesson.body}</p>
          )}
        </details>
      )}
      {a.diagnostic &&
        a.correct &&
        !a.hinted &&
        !actions.data.progress[a.lesson]?.read &&
        (actions.data.progress[a.lesson]?.skipped ? (
          <p>已跳过讲解，随时可回到课程。</p>
        ) : (
          <Button
            disabled={actions.busy}
            onClick={() =>
              void actions.send(
                { action: 'skip', lesson: a.lesson },
                '已跳过本节讲解',
              )
            }
          >
            跳过本节讲解
          </Button>
        ))}
      <div className="p-study__actions">
        <Link to={'?lesson=' + a.lesson} className="c-button">
          回到课程
          {a.kind === 'model' &&
            ' · ' + actions.data.lessons.find((l) => l.id === a.lesson)?.title}
        </Link>
        <PracticeButton {...actions} lesson={a.lesson} />
        {a.kind === 'model' && !actions.data.open && (
          <MixedButton {...actions} />
        )}
      </div>
    </section>
  )
}
