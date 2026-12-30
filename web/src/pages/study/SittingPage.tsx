import { useState, useEffect } from 'react'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { useDeadline } from '../../hooks/useDeadline'
import { useConfirmShortcut } from '../../hooks/useConfirmShortcut'
import { useStudyDraft } from '../../hooks/useStudyDraft'
import { useTimedSave } from '../../hooks/useTimedSave'
import type { MockDraft, Sitting } from '../../types/simulation'
import { MockEssay } from './MockEssay'
import { Countdown } from './Countdown'
import { blanks, selectionWarning, fitsCard } from '../../utils/mockCard'
import { CasePicks, NavigationCard, MockQuestion } from './MockCard'
import type { StudyActions } from './useStudy'

type Props = StudyActions & { active: Sitting }
const names = {
  knowledge: '综合知识',
  case: '案例分析',
  break: '连考已结束',
  essay: '论文',
}
export function SittingPage({ active: s, ...actions }: Props) {
  const { data } = actions
  const [offline, setOffline] = useState(!navigator.onLine)
  useEffect(() => {
    const down = () => setOffline(true)
    const up = () => setOffline(false)
    window.addEventListener('offline', down)
    window.addEventListener('online', up)
    return () => {
      window.removeEventListener('offline', down)
      window.removeEventListener('online', up)
    }
  }, [])
  const left = useDeadline(s.deadline, data.serverNow ?? 0)
  const sim = data.simulation!
  return (
    <>
      <section className="c-panel p-study__row">
        <div>
          <small>
            {s.name} · {s.edition} · {s.seen ? '重做 · ' : ''}
            {sim.mode === 'strict' ? '严格模考' : '整卷练习'}
          </small>
          <h1>{names[s.phase]}</h1>
        </div>
        {!!s.deadline && (
          <Countdown key={s.deadline} {...actions} deadline={s.deadline} />
        )}
      </section>
      {offline && (
        <p role="alert">当前离线，计时继续。到时只收服务端最后保存的内容。</p>
      )}
      {s.deadline > 0 && left <= 0 ? (
        <p>已停止答题。若未能收卷，请联网后重试。</p>
      ) : s.phase === 'break' ? (
        <BreakPage active={s} {...actions} />
      ) : s.phase === 'case' && !s.caseEntered ? (
        <CaseEntry active={s} {...actions} />
      ) : s.draft && s.items?.length ? (
        <ActiveCard
          key={s.id + s.phase}
          active={s}
          {...actions}
          saved={s.draft}
        />
      ) : (
        <Button
          loading={actions.busy}
          onClick={() => void actions.send({ action: 'collect' })}
        >
          重新加载试卷
        </Button>
      )}
    </>
  )
}
function CaseEntry({ active: s, data, send, busy }: Props) {
  const [skip, setSkip] = useState(false)
  const sim = data.simulation!
  return (
    <section className="c-panel p-study__stack">
      <h2>综合知识已{s.knowledgeTimeout ? '到时收卷' : '交卷'}，不能再改答</h2>
      <p>
        案例分析已开始计时，离开此页也会继续。
        {sim.mode === 'strict'
          ? '继续作答后，连考第 ' + sim.rules.caseSubmit + ' 分钟起才可交卷。'
          : ''}
      </p>
      <div className="p-study__actions">
        <Button
          variant="primary"
          loading={busy}
          onClick={() =>
            void send({ action: 'enterCases', attempt: s.id, confirmed: true })
          }
        >
          继续案例分析
        </Button>
        <Button disabled={busy} onClick={() => setSkip(true)}>
          放弃案例
        </Button>
      </div>
      {skip && (
        <ConfirmDialog
          title="确认放弃案例分析？"
          description="本场案例将记为缺考，之后不能再作答。论文仍需单独开考。"
          actionLabel="确认缺考"
          loading={busy}
          onCancel={() => setSkip(false)}
          onConfirm={() =>
            void send({ action: 'skipCases', attempt: s.id, confirmed: true })
          }
        />
      )}
    </section>
  )
}
function BreakPage({ active: s, data, busy, send }: Props) {
  const [confirm, setConfirm] = useState(false)
  return (
    <section className="c-panel p-study__stack">
      <h2>
        案例分析 ·{' '}
        {s.caseAbsent ? '缺考' : s.caseTimeout ? '到时收卷' : '已交卷'}
      </h2>
      {!!s.unselected?.length && (
        <p>未选题 {s.unselected.join('、')}，不计入错题</p>
      )}
      {!!s.vacant && <p>少选 {s.vacant} 题，对应分值空缺</p>}
      {!!s.missing?.length && <p>未答小问 {s.missing.join('、')}</p>}
      <p>
        可先休息。论文单独计时 {data.simulation!.rules.essay}{' '}
        分钟，整场结束后开放解析。
      </p>
      <Button
        variant="primary"
        disabled={busy}
        onClick={() => setConfirm(true)}
      >
        开始论文
      </Button>
      {confirm && (
        <ConfirmDialog
          title="单独开始论文？"
          description={
            '现在开始计时 ' +
            data.simulation!.rules.essay +
            ' 分钟。' +
            (data.simulation!.mode === 'strict'
              ? '严格模式到时自动收卷。'
              : '整卷练习允许提前交卷。') +
            '请确认选题，只有交卷稿会参与评阅。'
          }
          actionLabel="确认开考"
          danger={false}
          loading={busy}
          onCancel={() => setConfirm(false)}
          onConfirm={() =>
            void send({ action: 'openEssay', attempt: s.id, confirmed: true })
          }
        />
      )}
    </section>
  )
}
function ActiveCard({
  active: s,
  data,
  busy,
  send,
  saved,
}: Props & { saved: MockDraft }) {
  const [confirm, setConfirm] = useState(false)
  const {
    value: card,
    setValue,
    dirty,
    raw,
    clear,
    localAvailable,
  } = useStudyDraft(s.id + '-' + s.phase, saved, (value) =>
    fitsCard(value, saved),
  )
  const save = () => send({ action: 'saveMock', attempt: s.id, card })
  const status = useTimedSave(dirty, busy, raw, save)
  const earliest = useDeadline(s.earliest, data.serverNow ?? 0)
  const warning = selectionWarning(card, data.simulation!.rules.format)
  const essay = s.phase === 'essay'
  const strictEssay = essay && data.simulation!.mode === 'strict'
  const ready =
    !busy &&
    !warning &&
    earliest <= 0 &&
    !strictEssay &&
    (!essay || card.picks?.length === 1)
  useConfirmShortcut(ready && !confirm, () => setConfirm(true))
  const missing = blanks(card)
  const flagged = card.flags.flatMap((v, i) => (v ? [i + 1] : []))
  const edit = (patch: Partial<MockDraft>) =>
    setValue((v) => ({ ...v, ...patch }))
  const item = s.items![card.cursor - 1]
  async function hand() {
    const next = await send({
      action:
        s.phase === 'knowledge'
          ? 'handKnowledge'
          : essay
            ? 'handEssay'
            : 'handCases',
      attempt: s.id,
      confirmed: true,
      card,
    })
    if (next) clear()
    else setConfirm(false)
  }
  return (
    <section className="c-panel p-study__stack">
      {s.savedAt && (
        <small>
          服务端已保存到第 {saved.cursor} 题 ·{' '}
          {new Date(s.savedAt).toLocaleTimeString('zh-CN')} · {status}
        </small>
      )}
      {dirty && !localAvailable && (
        <p role="alert">本机无法暂存草稿，请保持本页打开并确认同步。</p>
      )}
      {status.includes('未同步') && (
        <p>
          保存失败可重试。如其他窗口已修改，请先复制需要保留的内容，再刷新本页。
        </p>
      )}
      {s.phase === 'case' && (
        <CasePicks
          card={card}
          edit={edit}
          format={data.simulation!.rules.format}
        />
      )}
      {essay ? (
        <MockEssay
          card={card}
          items={s.items!}
          rules={data.simulation!.rules}
          edit={edit}
        />
      ) : (
        <MockQuestion card={card} edit={edit} item={item} />
      )}
      <NavigationCard card={card} edit={edit} />
      <p>
        {essay && !card.picks?.length
          ? '尚未确认交卷稿'
          : missing.length
            ? '未答 ' + missing.length + ' 项'
            : '已选题均已作答'}{' '}
        · {flagged.length} 题标记回看
      </p>
      <div className="p-study__actions p-study__submit">
        <span role="status">{status}</span>
        <Button disabled={!dirty} loading={busy} onClick={() => void save()}>
          保存答题卡
        </Button>
        <Button
          disabled={!ready}
          variant="primary"
          onClick={() => setConfirm(true)}
        >
          交{names[s.phase]}
        </Button>
      </div>
      {strictEssay ? (
        <small>严格模式到时自动收卷，只收已选题的最后同步稿。</small>
      ) : (
        earliest > 0 && (
          <small>还需 {Math.ceil(earliest / 60)} 分钟可交卷</small>
        )
      )}
      {confirm && (
        <ConfirmDialog
          title={'提交' + names[s.phase] + '？'}
          danger={false}
          loading={busy}
          actionLabel="确认交卷"
          description={
            (card.picks ? '计分题 ' + card.picks.join('、') + '。' : '') +
            (missing.length ? '未答 ' + missing.join('、') + '。' : '') +
            (flagged.length ? '标记回看 ' + flagged.join('、') + '。' : '') +
            '交卷后不能再改答。'
          }
          onCancel={() => setConfirm(false)}
          onConfirm={() => void hand()}
        />
      )}
    </section>
  )
}
