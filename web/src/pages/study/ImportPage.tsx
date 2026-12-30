import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import type { BankRow } from '../../types/study'
import { Button } from '../../components/ui/Button'
import { PrivateLibrary, BankContent } from './PrivateLibrary'
import type { StudyActions } from './useStudy'

const sample = [
  {
    lesson: 'flow',
    prompt:
      '共用出口最多每分钟送出 5 箱。两路每分钟合计可送来 8 箱，最终最多送出多少箱？',
    options: ['5', '8'],
    answer: 0,
    hint: '看看汇合点之后的限制。',
    explanation: '出口的 5 箱是上限，两路供应充足。',
    source: '手编示例',
    location: 'body',
  },
]
const names: Record<string, string> = {
  body: '正文',
  lab: '实验',
  image: '插图',
}
interface Preview {
  rows: BankRow[]
  bank: unknown[]
}
export function ImportPage({ data, send, busy }: StudyActions) {
  const [, setParams] = useSearchParams()
  const [text, setText] = useState('')
  const [error, setError] = useState('')
  const [preview, setPreview] = useState<Preview>()
  const count = preview?.rows.filter((row) => !row.problem).length ?? 0
  function edit(source: string) {
    setText(source)
    setError('')
    setPreview(undefined)
  }
  async function load(file?: File) {
    if (!file) return
    edit('')
    if (file.size > 2 * 1024 * 1024) {
      setError('文件超过 2 MB，请分批导入。')
      return
    }
    try {
      edit(await file.text())
    } catch {
      setError('文件读取失败，请检查文件或粘贴内容。')
    }
  }
  async function check() {
    let bank: unknown
    try {
      bank = JSON.parse(text)
    } catch {
      setError('无法解析 JSON，请检查引号和逗号。')
      return
    }
    if (
      !Array.isArray(bank) ||
      !bank.length ||
      bank.length > 100 ||
      bank.some((v) => !v || typeof v !== 'object' || Array.isArray(v))
    ) {
      setError('需要 1 至 100 个题目对象组成的数组。')
      return
    }
    setError('')
    const result = await send({ action: 'previewBank', bank })
    if (result?.preview) setPreview({ bank, rows: result.preview })
  }
  async function apply() {
    if (
      preview &&
      (await send(
        {
          action: 'importBank',
          bank: preview.bank,
          ...(preview.rows.some(
            (q) => q.kind === 'case' || q.kind === 'essay' || q.replaces,
          )
            ? { confirmed: true }
            : {}),
        },
        '已添加 ' + count + ' 道题，原有答卷保持不变',
      ))
    ) {
      setPreview(undefined)
      edit('')
      setParams({ bank: '1' })
    }
  }
  return (
    <>
      <section className="c-panel p-study__intro">
        <h1>导入个人题库</h1>
        <p>
          仅添加到当前任务。每一题都需写清考点和来源，选择题要能独立阅读。预览后只导入合格题。
        </p>
        <details>
          <summary>考点编号与 JSON 格式</summary>
          {data.lessons.map((l) => (
            <p key={l.id}>
              {l.title} · <code>{l.id}</code>
            </p>
          ))}
          <p>
            lesson 为上面的编号。answer 从 0 开始，0 代表第一个选项。location
            可填 body（正文）、lab（实验）或 image（插图）。
          </p>
          <pre>{JSON.stringify(sample, null, 2)}</pre>
          {data.course === 'analyst' && (
            <>
              <p>
                案例用 case，论文用 essay。material 可填共用材料，figure
                可粘贴文本图表。引用图表时填写
                requiresFigure。每个评分点都要写参考依据和分值。
              </p>
              <pre>
                {JSON.stringify(
                  [
                    {
                      kind: 'case',
                      lesson: 'db',
                      prompt: '故障分析',
                      source: '个人练习',
                      material: '转账过程异常中断',
                      requiresFigure: true,
                      figure: '扣款 → 中断 → 入账',
                      max: 5,
                      items: [
                        {
                          prompt: '指出事务要求',
                          points: [
                            {
                              name: '原子性',
                              score: 5,
                              reference: '整体完成或整体回滚',
                            },
                          ],
                        },
                      ],
                    },
                  ],
                  null,
                  2,
                )}
              </pre>
            </>
          )}
          <p>
            同源变式可填相同的 family。修订请填写 replaces（原题编号）和
            change（修订理由）。待审题 status 为 draft，复核后改为 reviewed。
          </p>
        </details>
      </section>
      <PrivateLibrary data={data} send={send} busy={busy} />
      <section className="c-panel p-study__stack">
        <label>
          选择 JSON 文件（不超过 2 MB）{' '}
          <input
            type="file"
            disabled={busy}
            accept=".json,application/json"
            onChange={(e) => void load(e.target.files?.[0])}
          />
        </label>
        <label>
          或粘贴题库 JSON
          <textarea
            disabled={busy}
            value={text}
            onChange={(e) => edit(e.target.value)}
            rows={8}
          />
        </label>
        {error && <p role="alert">{error}</p>}
        <div>
          <Button
            loading={busy}
            disabled={!text.trim()}
            onClick={() => void check()}
          >
            检查并预览
          </Button>
        </div>
      </section>
      {preview && (
        <>
          <h2>
            预览 · {count} 道合格，{preview.rows.length - count} 道跳过
          </h2>
          {preview.rows.map((q, i) => (
            <section className="c-panel p-study__stack" key={i}>
              <small>
                {q.title || q.lesson || '无考点'} · 来源 {q.source || '未填写'}{' '}
                · 回看 {names[q.location] ?? '无效位置'}
              </small>
              <strong>
                {i + 1}. {q.prompt || '题干缺失'}
              </strong>
              <BankContent row={q} />
              {q.problem && <p role="alert">跳过 · {q.problem}</p>}
            </section>
          ))}
          <div>
            <Button
              variant="primary"
              disabled={count === 0}
              loading={busy}
              onClick={() => void apply()}
            >
              确认导入 {count} 道合格题
            </Button>
          </div>
        </>
      )}
    </>
  )
}
