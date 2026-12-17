import { ReactNode, useEffect, useId, useRef } from 'react'

interface ModalProps {
  children: ReactNode
  className?: string
  onClose: () => void
  title: string
}

export function Modal({
  children,
  className = '',
  onClose,
  title,
}: ModalProps) {
  const dialogRef = useRef<HTMLElement>(null)
  const previousFocusRef = useRef<HTMLElement | null>(null)
  const titleId = useId()
  const closeRef = useRef(onClose)
  useEffect(() => {
    closeRef.current = onClose
  }, [onClose])

  useEffect(() => {
    const dialog = dialogRef.current
    previousFocusRef.current =
      document.activeElement instanceof HTMLElement
        ? document.activeElement
        : null
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const firstField = dialog?.querySelector<HTMLElement>(
      'input:not([type="hidden"]),textarea,select',
    )
    ;(firstField ?? dialog?.querySelector<HTMLElement>('button'))?.focus()
    function onKeyDown(event: KeyboardEvent) {
      const dialogs = document.querySelectorAll('[aria-modal="true"]')
      if (dialogs[dialogs.length - 1] !== dialog) return
      if (event.key === 'Escape' && !event.defaultPrevented) closeRef.current()
      if (event.key !== 'Tab' || !dialog) return
      const elements = Array.from(
        dialog.querySelectorAll<HTMLElement>(
          'input, select, textarea, button, [href]',
        ),
      ).filter((item) => !item.hasAttribute('disabled'))
      if (!elements.length) return
      const first = elements[0]
      const last = elements[elements.length - 1]
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault()
        last.focus()
      }
      if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault()
        first.focus()
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => {
      window.removeEventListener('keydown', onKeyDown)
      document.body.style.overflow = previousOverflow
      previousFocusRef.current?.focus()
    }
  }, [])

  return (
    <div className="c-modal-backdrop" role="presentation">
      <section
        aria-labelledby={titleId}
        aria-modal="true"
        className={`c-modal ${className}`.trim()}
        ref={dialogRef}
        role="dialog"
      >
        <header className="c-modal__header">
          <h2 id={titleId}>{title}</h2>
          <button
            aria-label="关闭"
            className="c-icon-button"
            onClick={onClose}
            title="关闭"
            type="button"
          >
            ×
          </button>
        </header>
        {children}
      </section>
    </div>
  )
}
