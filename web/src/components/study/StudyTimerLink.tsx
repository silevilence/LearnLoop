import { useState, useEffect } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { studyApi } from '../../api/study'
import { type StudyTimer } from '../../types/study'
import { useDeadline } from '../../hooks/useDeadline'
import { Icon } from '../ui/Icon'

export function StudyTimerLink() {
  const { pathname, search } = useLocation()
  const [timer, setTimer] = useState<StudyTimer>()
  useEffect(() => {
    let active = true
    studyApi
      .timers()
      .then((items) => {
        if (!active || !items?.length) return
        const params = new URLSearchParams(search)
        setTimer(
          items.find(
            (item) =>
              pathname !== '/tasks/' + item.taskId + '/study' ||
              (item.writing
                ? params.get('writing') !== item.writing
                : !params.has('exam')),
          ),
        )
      })
      .catch(() => {
        if (active) setTimer(undefined)
      })
    return () => {
      active = false
    }
  }, [pathname, search])
  return timer ? <Running timer={timer} /> : null
}
function Running({ timer }: { timer: StudyTimer }) {
  const remaining = useDeadline(timer.deadline, timer.serverNow)
  const link =
    '/tasks/' +
    encodeURIComponent(timer.taskId) +
    '/study?' +
    (timer.writing
      ? 'writing=' + encodeURIComponent(timer.writing)
      : 'exam=latest')
  return (
    <Link className="c-timer-link" to={link}>
      <Icon name="clock" />
      <span>{timer.writing ? '限时全文' : '三科模拟卷'}</span>
      {remaining > 0
        ? Math.floor(remaining / 60) +
          ':' +
          String(remaining % 60).padStart(2, '0') +
          ' · 继续作答'
        : '查看结果'}
    </Link>
  )
}
