import { ResultImages } from './ResultImages'
import { useCallback, useEffect, useState } from 'react'
import {
  PracticeFrequency,
  PracticeFrequencyChange,
  PracticeInstance,
  practiceApi,
} from '../../api/practice'
import { frequencyLabel } from './frequency'
import { EmptyState } from '../ui/EmptyState'
import { ErrorBanner } from '../ui/ErrorBanner'
import { Modal } from '../ui/Modal'

export function PracticeHistoryDialog({
  practiceId,
  title,
  onClose,
}: {
  practiceId: string
  title: string
  onClose: () => void
}) {
  const [items, setItems] = useState<PracticeInstance[]>([])
  const [frequencyChanges, setFrequencyChanges] = useState<
    PracticeFrequencyChange[]
  >([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string>()
  const load = useCallback(async () => {
    try {
      setLoading(true)
      setError(undefined)
      const history = await practiceApi.history(practiceId)
      setItems(history.instances)
      setFrequencyChanges(history.frequencyChanges)
    } catch (caught) {
      setError(
        caught instanceof Error ? caught.message : '暂时无法载入练习记录。',
      )
    } finally {
      setLoading(false)
    }
  }, [practiceId])
  useEffect(() => {
    void load()
  }, [load])
  return (
    <Modal onClose={onClose} title={`练习记录 · ${title}`}>
      {error ? (
        <ErrorBanner
          message={error}
          onDismiss={onClose}
          onRetry={() => void load()}
        />
      ) : loading ? (
        <div className="c-skeleton c-skeleton--card" />
      ) : (
        <>
          {items.length ? (
            <div className="c-history-table-wrap">
              <table className="c-history-table">
                <thead>
                  <tr>
                    <th>安排日期</th>
                    <th>用时</th>
                    <th>结果</th>
                    <th>状态</th>
                  </tr>
                </thead>
                <tbody>
                  {items.map((item) => (
                    <tr key={item.id}>
                      <td>{item.scheduledDate}</td>
                      <td>{formatDuration(item.activeSeconds)}</td>
                      <td>
                        {item.totalCount
                          ? `${item.correctCount}/${item.totalCount} 正确`
                          : item.completionNote || '—'}
                        {item.status === 'completed' && !item.totalCount && (
                          <HistoryImages
                            practiceId={practiceId}
                            instanceId={item.id}
                          />
                        )}
                      </td>
                      <td>
                        <span
                          className={
                            item.passed === false
                              ? 'is-failed'
                              : item.passed
                                ? 'is-passed'
                                : ''
                          }
                        >
                          {statusLabel(item)}
                        </span>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <EmptyState
              icon="◌"
              message="完成一次练习后，时间、结果与合格状态会显示在这里。"
              title="还没有练习记录"
            />
          )}
          {frequencyChanges.length > 0 && (
            <section className="c-frequency-history">
              <h3>频率调整</h3>
              {frequencyChanges.map((change) => (
                <p key={change.id}>
                  <strong>
                    {frequencyLabel(parseFrequency(change.frequencyJson))}
                  </strong>
                  <span>
                    {change.effectiveDate} 生效 · {change.note}
                  </span>
                </p>
              ))}
            </section>
          )}
        </>
      )}
    </Modal>
  )
}

function statusLabel(item: PracticeInstance) {
  if (item.status === 'ignored') return '已忽略'
  if (item.passed === true) return '合格'
  if (item.passed === false) return '未合格'
  if (item.timerStatus === 'running') return '计时中'
  if (item.timerStatus === 'paused') return '已暂停'
  return '待完成'
}
function HistoryImages({
  practiceId,
  instanceId,
}: {
  practiceId: string
  instanceId: string
}) {
  const [open, setOpen] = useState(false)
  return (
    <details onToggle={(event) => setOpen(event.currentTarget.open)}>
      <summary>结果图片</summary>
      {open && <ResultImages practiceId={practiceId} instanceId={instanceId} />}
    </details>
  )
}
function formatDuration(seconds: number) {
  const minutes = Math.floor(seconds / 60)
  const rest = seconds % 60
  return `${minutes}:${rest.toString().padStart(2, '0')}`
}
function parseFrequency(raw: string): PracticeFrequency {
  try {
    return JSON.parse(raw) as PracticeFrequency
  } catch {
    return { kind: 'daily' }
  }
}
