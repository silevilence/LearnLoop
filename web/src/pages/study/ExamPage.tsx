import { MockResults, MockHistory } from './MockResults'
import { MockSetup } from './MockSetup'
import { answerOutcome } from '../../utils/answerLabels'
import { useState } from 'react'
import { useConfirmShortcut } from '../../hooks/useConfirmShortcut'
import { Link, useSearchParams } from 'react-router-dom'
import type { Exam, ExamResult, PaperInput, Writing } from '../../types/study'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { Countdown } from './Countdown'
import { Diagram } from './Experiment'
import type { StudyActions } from './useStudy'
import { useStudyDraft } from '../../hooks/useStudyDraft'
import { useTimedSave } from '../../hooks/useTimedSave'

export function ExamPage(actions: StudyActions) {
  const { data, busy, send } = actions
  const [params, setParams] = useSearchParams()
  const [minutes, setMinutes] = useState(60)
  if (data.exam)
    return <ExamForm {...actions} exam={data.exam} key={data.exam.id} />
  const selected = params.get('exam')
  if (selected && data.simulation?.runs?.some((x) => x.id === selected))
    return <MockResults key={selected} {...actions} id={selected} />
  const result =
    selected === 'latest'
      ? data.exams?.[0]
      : data.exams?.find((x) => x.id === selected)
  if (result) return <Report {...actions} result={result} />
  async function start() {
    const next = await send({ action: 'startExam', minutes })
    if (next?.exam) setParams({ exam: 'latest' })
  }
  return (
    <>
      <MockHistory data={data} />
      <MockSetup {...actions} />
      {(!data.simulation || data.simulation.mode === 'short') && (
        <section className="c-panel p-study__intro">
          <small>系统分析师 · 原创试学卷 01</small>
          <h1>三科模拟卷</h1>
          <p>
            6
            道单选、一道双问案例、一篇论文。题量和时间为试学设置，重复开卷会使用同一套题。
          </p>
          <p>
            三科共用一个倒计时。可切换题目，交卷后再看解析和评分点。离开页面仍继续计时，到时按服务端已保存的内容交卷。
          </p>
          {data.open ? (
            <Link className="c-button" to={'?answer=' + data.open.id}>
              先完成未交题
            </Link>
          ) : (
            <>
              <label>
                总时长（分钟）{' '}
                <input
                  type="number"
                  className="p-study__number"
                  min={1}
                  max={480}
                  value={minutes || ''}
                  onChange={(e) => setMinutes(Number(e.target.value))}
                />
              </label>
              <Button
                variant="primary"
                loading={busy}
                disabled={
                  !Number.isInteger(minutes) || minutes < 1 || minutes > 480
                }
                onClick={() => void start()}
              >
                开始计时答卷
              </Button>
            </>
          )}
        </section>
      )}
      {!!data.exams?.length && (
        <section className="c-panel p-study__stack">
          <h2>往次模拟</h2>
          {data.exams.map((r, i) => (
            <Link key={r.id} className="p-study__link" to={'?exam=' + r.id}>
              {r.date} · 第 {data.exams!.length - i} 次 · 单选答对 {r.correct} /{' '}
              {r.objectives.length} · 查看三科
            </Link>
          ))}
        </section>
      )}
    </>
  )
}
const parts = ['综合知识', '案例分析', '论文']
function ExamForm({ exam, ...actions }: StudyActions & { exam: Exam }) {
  const { busy, send } = actions
  const [, setParams] = useSearchParams()
  const saved: PaperInput = {
    choices: exam.choices,
    caseTexts: exam.case.items.map((i) => i.text),
    essay: exam.essay.items[0].text,
  }
  const {
    value: paper,
    setValue: setPaper,
    dirty,
    raw,
    clear,
  } = useStudyDraft(exam.id, saved)
  const [part, setPart] = useState(0)
  const [confirm, setConfirm] = useState(false)
  useConfirmShortcut(!busy && !confirm, () => setConfirm(true))
  const [finishing, setFinishing] = useState(false)
  const sync = useTimedSave(dirty, busy, raw, () =>
    send({ action: 'saveExam', attempt: exam.id, paper }),
  )
  const done = [
    paper.choices.filter((c) => c >= 0).length,
    paper.caseTexts.filter((s) => s.trim()).length,
    Number(!!paper.essay.trim()),
  ]
  const totals = [exam.items.length, exam.case.items.length, 1]
  const left = totals.reduce((n, count, i) => n + count - done[i], 0)
  async function finish() {
    setFinishing(true)
    const result = await send({ action: 'finishExam', attempt: exam.id, paper })
    setFinishing(false)
    setConfirm(false)
    if (result) {
      clear()
      setParams({ exam: exam.id })
    }
  }
  const writing = part === 1 ? exam.case : exam.essay
  return (
    <>
      <section className="c-panel p-study__stack">
        <div className="p-study__row">
          <h1>三科模拟卷</h1>
          <Countdown deadline={exam.deadline} {...actions} />
        </div>
        <div className="p-study__actions">
          {parts.map((name, i) => (
            <Button
              key={name}
              variant={i === part ? 'primary' : 'secondary'}
              onClick={() => setPart(i)}
            >
              {name} {done[i]}/{totals[i]}
            </Button>
          ))}
        </div>
        <small>{sync} · 到时按最后保存的内容交卷。切换科目不交卷。</small>
      </section>
      {part === 0 ? (
        exam.items.map((q, i) => (
          <section key={q.id} className="c-panel p-study__stack">
            <h2>
              {i + 1}. {q.prompt}
            </h2>
            <Diagram question={q} kind={q.kind} />
            <fieldset className="p-study__options" disabled={finishing}>
              <legend>第 {i + 1} 题 · 单选</legend>
              {q.options.map((o, k) => (
                <label key={o}>
                  <input
                    type="radio"
                    name={q.id}
                    checked={paper.choices[i] === k}
                    onChange={() =>
                      setPaper({
                        ...paper,
                        choices: paper.choices.map((v, j) => (i === j ? k : v)),
                      })
                    }
                  />
                  {o}
                </label>
              ))}
            </fieldset>
          </section>
        ))
      ) : (
        <section className="c-panel p-study__stack">
          <h2>{writing.title}</h2>
          <p>{writing.brief}</p>
          {writing.items.map((it, i) => (
            <label className="p-study__stack" key={i}>
              {it.prompt}
              <textarea
                maxLength={16000}
                rows={part === 1 ? 6 : 18}
                disabled={finishing}
                value={part === 1 ? paper.caseTexts[i] : paper.essay}
                onChange={(e) =>
                  setPaper(
                    part === 1
                      ? {
                          ...paper,
                          caseTexts: paper.caseTexts.map((v, j) =>
                            i === j ? e.target.value : v,
                          ),
                        }
                      : { ...paper, essay: e.target.value },
                  )
                }
              />
            </label>
          ))}
        </section>
      )}
      <div className="c-panel p-study__actions p-study__submit">
        {part < 2 && <Button onClick={() => setPart(part + 1)}>下一科</Button>}
        <Button
          loading={busy}
          onClick={() =>
            void send(
              { action: 'saveExam', attempt: exam.id, paper },
              '已保存整卷',
            )
          }
        >
          保存进度
        </Button>
        <Button
          variant="primary"
          disabled={busy}
          onClick={() => setConfirm(true)}
        >
          整卷交卷
        </Button>
      </div>
      {confirm && (
        <ConfirmDialog
          title="提交全部三科？"
          description={
            (left ? '还有 ' + left + ' 项未作答。' : '所有项目均已填写。') +
            '提交后无法再改答案。'
          }
          danger={false}
          loading={busy}
          actionLabel="确认交卷"
          onConfirm={() => void finish()}
          onCancel={() => setConfirm(false)}
        />
      )}
    </>
  )
}

function WrittenResult({
  name,
  w,
  id,
}: {
  name: string
  w: Writing
  id: string
}) {
  const points = w.items.flatMap((i) => i.points ?? [])
  return (
    <section className="c-panel p-study__row">
      <div>
        <h2>{name}</h2>
        <span>
          {points.filter((p) => !p.mark).length} 项待核对 ·{' '}
          {points.filter((p) => p.mark === 'met').length} 项已满足 ·{' '}
          {points.filter((p) => p.mark === 'missed').length} 项遗漏
        </span>
      </div>
      <Link className="c-button" to={'?writing=' + w.id + '&fromExam=' + id}>
        核对{name}
      </Link>
    </section>
  )
}
function Report({ data, result: r }: StudyActions & { result: ExamResult }) {
  const c = data.writings?.find((w) => w.id === r.caseId)
  const essay = data.writings?.find((w) => w.id === r.essayId)
  return (
    <>
      <section className="c-panel p-study__intro">
        <small>
          {r.date} · {r.timeout ? '到时收卷' : '已交卷'}
        </small>
        <h1>三科回顾</h1>
        {r.rules && (
          <small>
            短练 · {r.rules.version} · {r.rules.joint} 分钟
          </small>
        )}
        <p>
          单选题按题判分，错题和未答题可复练。案例和论文分别自评，不合成预测成绩。
        </p>
        <Link className="p-study__link" to="?exam=home">
          查看往次模拟
        </Link>
      </section>
      <section className="c-panel p-study__stack">
        <h2>
          综合知识 · 答对 {r.correct} / {r.objectives.length}
        </h2>
        <small>其中 {r.unanswered} 题未作答</small>
        {r.objectives.map((id, i) => {
          const a = data.history.find((row) => row.id === id)
          return (
            a && (
              <Link
                className="p-study__link"
                key={id}
                to={'?answer=' + id + '&fromExam=' + r.id}
              >
                {i + 1}. {answerOutcome(a)} · {a.question.prompt}
              </Link>
            )
          )
        })}
      </section>
      {c && <WrittenResult name="案例分析" w={c} id={r.id} />}
      {essay && <WrittenResult name="论文" w={essay} id={r.id} />}
    </>
  )
}
