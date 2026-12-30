import { useEffect, useRef } from 'react'
import { useDeadline } from '../../hooks/useDeadline'
import { Button } from '../../components/ui/Button'
import type { StudyActions } from './useStudy'

export function Countdown({
  deadline,
  data,
  busy,
  send,
}: { deadline: number } & StudyActions) {
  const remaining = useDeadline(deadline, data.serverNow ?? 0)
  const sent = useRef(false)
  useEffect(() => {
    if (remaining <= 0 && !busy && !sent.current) {
      sent.current = true
      void send({ action: 'collect' })
    }
  }, [send, busy, remaining])
  if (remaining <= 0)
    return (
      <Button loading={busy} onClick={() => void send({ action: 'collect' })}>
        时间已到，查看交卷结果
      </Button>
    )
  return (
    <strong role="timer">
      剩余 {Math.floor(remaining / 60)} 分{' '}
      {String(remaining % 60).padStart(2, '0')} 秒
    </strong>
  )
}
