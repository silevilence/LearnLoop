import { useState, useEffect } from 'react'
export function useDeadline(deadline: number, server: number) {
  const [remaining, setRemaining] = useState(
    Math.ceil((deadline - server) / 1000),
  )
  useEffect(() => {
    const started = Date.now()
    function tick() {
      setRemaining(
        Math.max(
          0,
          Math.ceil((deadline - server - (Date.now() - started)) / 1000),
        ),
      )
    }
    tick()
    const timer = window.setInterval(tick, 500)
    return () => window.clearInterval(timer)
  }, [deadline, server])
  return remaining
}
