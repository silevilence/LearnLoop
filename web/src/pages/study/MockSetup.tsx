import type { ExamRules, MockMode } from '../../types/simulation'
import { Button } from '../../components/ui/Button'
import type { StudyActions } from './useStudy'

export function RulesSummary({ rules: r }: { rules: ExamRules }) {
  const f = r.format
  return (
    <div className="p-study__stack">
      <small>
        {r.batch} · {r.version} · 请以本人准考证及当次通知为准
      </small>
      <strong>
        建议预留连续 {r.joint} 分钟，另留 {r.essay} 分钟写论文
      </strong>
      <p>
        综合知识作答 {r.earliest} 至 {r.lock}{' '}
        分钟，案例使用连考剩余时间。继续案例后，从第 {r.caseSubmit}{' '}
        分钟起可交卷。严格模式下论文到时收卷。
      </p>
      <p>
        每科满分 {r.max} 分，全国参考线 {r.line}{' '}
        分。同一场三科分别看分，地区政策另核。自评分仅供训练。
      </p>
      <p>
        <strong>{f.status} · 题型与配分待核</strong>
        <br />
        {f.order}。综合 {f.questions} 道单选，每题 {f.perChoice} 分。案例共{' '}
        {f.cases} 题，必答第 {f.requiredCase} 题，余下选 {f.choose} 题，每题{' '}
        {f.perCase} 分。论文 {f.essays} 选 1，建议 {f.wordsMin} 至 {f.wordsMax}{' '}
        字，字数仅提醒。
      </p>
      <div className="p-study__actions">
        {[
          [r.timingSource, '计时通知'],
          [r.scoreSource, '成绩依据'],
          [r.policySource, '考试问答'],
          [f.source, '题型参考'],
        ].map(([url, title]) => (
          <a
            className="p-study__link"
            key={title}
            href={url}
            target="_blank"
            rel="noreferrer"
          >
            {title}
          </a>
        ))}
      </div>
    </div>
  )
}

const modes: [MockMode, string][] = [
  ['strict', '严格模考'],
  ['practice', '整卷练习'],
  ['short', '短练'],
]
export function MockSetup({ data, busy, send }: StudyActions) {
  const v = data.simulation
  if (!v) return null
  return (
    <section className="c-panel p-study__stack">
      <h1>三科模拟考试</h1>
      <div className="p-study__actions">
        {modes.map(([id, title]) => (
          <Button
            key={id}
            disabled={busy}
            aria-pressed={v.mode === id}
            variant={v.mode === id ? 'primary' : 'secondary'}
            onClick={() =>
              void send({
                action: 'mockRules',
                kind: id,
                version: v.rules.version,
              })
            }
          >
            {title}
          </Button>
        ))}
      </div>
      {v.mode === 'short' ? (
        <p>
          快速熟悉三科作答 · {v.shortSeen ? '已见过，将重做原卷' : '首次短练'}
          。可自行设定总时长。
        </p>
      ) : (
        <>
          <label>
            参考批次{' '}
            <select
              disabled={busy}
              value={v.rules.version}
              onChange={(e) =>
                void send({
                  action: 'mockRules',
                  kind: v.mode,
                  version: e.target.value,
                })
              }
            >
              {v.batches.map((r) => (
                <option key={r.version} value={r.version}>
                  {r.batch}
                </option>
              ))}
            </select>
          </label>
          {v.mode === 'practice' && (
            <p>
              整卷练习允许提前交卷，计时上限和试题与严格模考相同，之后再做同一卷会标为重做。
            </p>
          )}
          <RulesSummary rules={v.rules} />
          {v.papers?.map((p, i) => (
            <div key={p.code} className="p-study__row">
              <div>
                <strong>
                  {p.name} · {p.version}
                </strong>
                <small>
                  {p.seen
                    ? '重做 · ' + p.reason + '，不计入独立新卷'
                    : i === 0
                      ? '优先推荐 · 未见过'
                      : '未见过'}
                </small>
              </div>
              {!p.ready && <small>待完成内容校验</small>}
            </div>
          ))}
        </>
      )}
    </section>
  )
}
