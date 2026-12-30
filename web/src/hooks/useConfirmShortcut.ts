import { useEffect } from 'react'
export function useConfirmShortcut(enabled: boolean, open: () => void) {
  useEffect(() => {
    if (!enabled) return
    function handle(e: KeyboardEvent) {
      if (
        e.isComposing ||
        e.repeat ||
        e.defaultPrevented ||
        e.key !== 'Enter' ||
        (!e.ctrlKey && !e.metaKey) ||
        window.innerWidth < 780 ||
        document.querySelector('[aria-modal="true"]')
      )
        return
      e.preventDefault()
      open()
    }
    window.addEventListener('keydown', handle)
    return () => window.removeEventListener('keydown', handle)
  }, [enabled, open])
}
