import { useEffect, useState } from 'react'
import { useConfirmShortcut } from '../../hooks/useConfirmShortcut'
import { TopicList, EventTrace } from './TopicList'
import { Countdown } from './Countdown'
import { SourcePanel, WritingTools } from './WritingTools'
import { useStudyDraft } from '../../hooks/useStudyDraft'
import { useTimedSave } from '../../hooks/useTimedSave'
import { Link, useSearchParams } from 'react-router-dom'
import type { Writing, Mark, RubricPoint } from '../../types/study'
import { DailyNext } from './DailySession'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { EmptyState } from '../../components/ui/EmptyState'
import type { StudyActions } from './useStudy'

function status(w: Writing) {
  if (!w.submitted) return '待作答'
  const points = w.items.flatMap((i) => i.points ?? [])
  const pending = points.filter((p) => !p.mark).length
  const missed = points.filter((p) => p.mark === 'missed').length
  return (
    w.submitted +
    ' · ' +
    (pending ? pending + ' 项待核对' : '已核对') +
    ' · ' +
    missed +
    ' 项遗漏'
  )
}
export function WritingList({ data, busy, send }: StudyActions) {
  const [, setParams] = useSearchParams()
  const all = (data.writings ?? []).filter((w) => w.kind === 'case')
  const draft = all.find((w) => !w.submitted && !w.parent && !w.materialId)
  async function begin() {
    const w =
      draft ??
      (await send({ action: 'startWriting', kind: 'case' }))?.writings?.[0]
    if (w) setParams({ writing: w.id })
  }
  return (
    <>
      <TopicList kind="case" data={data} busy={busy} send={send} />
      <section className="c-panel p-study__intro">
        <small>案例分析 · 两个小问</small>
        <h1>配送网络扩容</h1>
        <p>
          判断瓶颈，提出两种备选方案。提交后对照参考点逐项核对，遗漏的内容可以单独练。
        </p>
        <Button variant="primary" loading={busy} onClick={() => void begin()}>
          {draft ? '继续案例' : '开始案例'}
        </Button>
      </section>
      <WritingHistory all={all} />
    </>
  )
}
export function WritingHistory({ all }: { all: Writing[] }) {
  if (!all.length)
    return (
      <EmptyState
        title="还没有作答"
        message="保存的草稿、答卷和复练任务会出现在这里。"
      />
    )
  return (
    <section className="c-panel p-study__stack">
      <h2>作答与复练</h2>
      {all.map((w) => (
        <div key={w.id} className="p-study__row">
          <div>
            <strong>
              {w.parent ? '复练 · ' : ''}
              {w.title}
            </strong>
            <small>{status(w)}</small>
          </div>
          <Link className="c-button" to={'?writing=' + w.id}>
            {w.submitted ? '查看与核对' : '继续作答'}
          </Link>
        </div>
      ))}
    </section>
  )
}

export function WritingPage({ id, ...actions }: StudyActions & { id: string }) {
  const w = actions.data.writings?.find((v) => v.id === id)
  if (!w) return <EmptyState title="未找到答卷" message="请返回学习路线。" />
  return (
    <>
      <section className="c-panel p-study__intro">
        <Link
          to={w.kind === 'case' ? '?train=case' : '?train=essay'}
          className="p-study__link"
        >
          {w.kind === 'case' ? '案例分析' : '论文训练'} · 作答与复练
        </Link>
        <h1>{w.title}</h1>
        <small>
          {w.source || '原创练习'} · 第 {w.version} 版 · {status(w)}
        </small>
        <p>{w.brief}</p>
        {w.trace?.length ? (
          <EventTrace key={w.id} trace={w.trace} loop={w.target === 'C6'} />
        ) : null}
        {actions.data.library?.find((e) => e.id === w.materialId)?.retired && (
          <p className="p-study__insight">
            原题已停用，保留原答。
            {actions.data.library.find((e) => e.id === w.materialId)?.retired}
          </p>
        )}
        {w.parent && (
          <Link className="p-study__link" to={'?writing=' + w.parent}>
            对照原答
          </Link>
        )}
      </section>
      {w.submitted ? (
        <ReviewWriting {...actions} w={w} />
      ) : (
        <WritingEditor {...actions} w={w} />
      )}
    </>
  )
}

type Props = StudyActions & { w: Writing }
function WritingEditor({ w, busy, send, data }: Props) {
  const {
    value: texts,
    setValue: setTexts,
    dirty,
    raw,
    clear,
  } = useStudyDraft(
    w.id,
    w.items.map((item) => item.text),
  )
  const [confirm, setConfirm] = useState(false)
  useConfirmShortcut(!busy && !confirm && texts.every((v) => v.trim()), () =>
    setConfirm(true),
  )
  const sync = useTimedSave(Boolean(w.deadline) && dirty, busy, raw, () =>
    send({ action: 'saveWriting', attempt: w.id, texts }),
  )
  function change(i: number, value: string) {
    const v = value.slice(0, 16000)
    setTexts(texts.map((t, k) => (i === k ? v : t)))
  }
  async function save(handIn: boolean) {
    const result = await send(
      { action: handIn ? 'handIn' : 'saveWriting', attempt: w.id, texts },
      handIn ? '已提交，可以逐项核对' : '草稿已保存',
    )
    if (result && handIn) clear()
    if (handIn) setConfirm(false)
  }
  return (
    <section className="c-panel p-study__stack">
      {w.deadline && (
        <div className="p-study__actions">
          <Countdown
            data={data}
            busy={busy}
            send={send}
            deadline={w.deadline}
          />
          <small>{sync} · 到时收取已同步内容</small>
        </div>
      )}
      {w.kind !== 'case' && (
        <SourcePanel
          taskId={data.taskId}
          all={data.writings ?? []}
          w={w}
          append={(i, v) => change(i, [texts[i], v].filter(Boolean).join('\n'))}
        />
      )}
      {w.items.map((item, i) => (
        <label className="p-study__stack" key={i}>
          <strong>
            {i + 1}. {item.prompt}
          </strong>
          <textarea
            disabled={busy && !w.deadline}
            rows={w.kind === 'essay' ? 18 : w.kind === 'outline' ? 3 : 6}
            value={texts[i]}
            maxLength={16000}
            onChange={(e) => change(i, e.target.value)}
          />
          <small>{texts[i].length} / 16000 字符</small>
        </label>
      ))}
      <div className="p-study__actions p-study__submit">
        <Button loading={busy} onClick={() => void save(false)}>
          保存草稿
        </Button>
        <Button
          variant="primary"
          disabled={busy || texts.some((t) => !t.trim())}
          onClick={() => setConfirm(true)}
        >
          提交并核对
        </Button>
      </div>
      <small>
        各项填写后可提交。当前标签页会临时保留输入，跨设备继续请先保存草稿。
      </small>
      {confirm && (
        <ConfirmDialog
          title="提交答卷？"
          description="提交后会保存原文，展示自评参考点。原答不能修改，可另做复练。"
          actionLabel="确认提交"
          danger={false}
          loading={busy}
          onCancel={() => setConfirm(false)}
          onConfirm={() => void save(true)}
        />
      )}
    </section>
  )
}
function ReviewWriting({ w, ...actions }: Props) {
  const [params] = useSearchParams()
  const pointID = params.get('point')
  useEffect(() => {
    if (pointID)
      document
        .getElementById('writing-point-' + pointID)
        ?.scrollIntoView?.({ block: 'center' })
  }, [pointID])
  const points = w.items.flatMap((i) => i.points ?? [])
  const possible = points.reduce((n, p) => n + (p.score ?? 0), 0)
  const earned = points.reduce(
    (n, p) => n + (p.mark === 'met' ? (p.score ?? 0) : 0),
    0,
  )
  return (
    <>
      {possible > 0 && (
        <p className="p-study__insight">
          自评已得 {earned} / {possible} 分 ·{' '}
          {points.filter((p) => !p.mark).length}{' '}
          项待核对。能说明同一依据的其他方案也可计分。
        </p>
      )}
      <p>请按自己的原文核对。自评只用来安排复练，不代表考试分数。</p>
      <DailyNext attempt={w.id} {...actions} />
      {w.kind !== 'case' && <WritingTools {...actions} w={w} />}
      {w.items.map((item, i) => (
        <section key={i} className="c-panel p-study__stack">
          <h2>
            {i + 1}. {item.prompt}
          </h2>
          <p className="p-study__insight">{item.text || '未作答'}</p>
          {item.points?.map((point) => (
            <MarkPoint key={point.id} point={point} w={w} {...actions} />
          ))}
        </section>
      ))}
    </>
  )
}
function MarkPoint({
  w,
  point,
  data,
  send,
  busy,
}: Props & { point: RubricPoint }) {
  const [, setParams] = useSearchParams()
  const follow = data.writings?.find(
    (child) => child.parent === w.id && child.focus === point.id,
  )
  async function rewrite() {
    const next = (
      await send(
        { action: 'rewrite', attempt: w.id, point: point.id },
        '已创建单项复练',
      )
    )?.writings?.[0]
    if (next) setParams({ writing: next.id })
  }
  return (
    <div id={'writing-point-' + point.id} className="p-study__coverage">
      <strong>
        {point.name}
        {point.score ? ' · ' + point.score + ' 分' : ''}
      </strong>
      <p>{point.reference}</p>
      <div className="p-study__actions">
        <select
          disabled={busy}
          aria-label={point.name + ' 自评'}
          value={point.mark ?? ''}
          onChange={(e) =>
            void send({
              action: 'rate',
              attempt: w.id,
              point: point.id,
              mark: e.target.value as Mark,
            })
          }
        >
          <option value="">待核对</option>
          <option value="met">已满足</option>
          <option value="missed">遗漏</option>
        </select>
        {follow ? (
          <Link className="c-button" to={'?writing=' + follow.id}>
            {follow.submitted ? '查看复练' : '继续复练'}
          </Link>
        ) : (
          point.mark === 'missed' && (
            <Button disabled={busy} onClick={() => void rewrite()}>
              单独复练
            </Button>
          )
        )}
      </div>
    </div>
  )
}
