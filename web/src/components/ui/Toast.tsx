import {
  ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react'
import { Toast, ToastContext, ToastKind } from './toast-context'

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([])
  const nextToastId = useRef(0)
  const dismissToast = useCallback(
    (id: number) =>
      setToasts((current) => current.filter((toast) => toast.id !== id)),
    [],
  )
  const pushToast = useCallback((message: string, kind: ToastKind = 'info') => {
    setToasts([{ id: ++nextToastId.current, kind, message }])
  }, [])
  useEffect(() => {
    if (!toasts.length) return
    const [toast] = toasts
    const handle = window.setTimeout(
      () => dismissToast(toast.id),
      toast.kind === 'error' ? 6000 : 3000,
    )
    return () => window.clearTimeout(handle)
  }, [toasts, dismissToast])
  const value = useMemo(
    () => ({ dismissToast, pushToast, toasts }),
    [dismissToast, pushToast, toasts],
  )
  return <ToastContext.Provider value={value}>{children}</ToastContext.Provider>
}

function ToastList({
  onDismiss,
  toasts,
}: {
  onDismiss: (id: number) => void
  toasts: Toast[]
}) {
  return (
    <div aria-live="polite" className="c-toast-viewport">
      {toasts.map((toast) => (
        <div className={`c-toast c-toast--${toast.kind}`} key={toast.id}>
          <span>
            {toast.kind === 'success'
              ? '✓'
              : toast.kind === 'error'
                ? '!'
                : 'i'}
          </span>
          <p>{toast.message}</p>
          <button
            aria-label="关闭提示"
            onClick={() => onDismiss(toast.id)}
            title="关闭提示"
            type="button"
          >
            ×
          </button>
        </div>
      ))}
    </div>
  )
}

export function ToastViewport() {
  const value = useContext(ToastContext)
  if (!value) throw new Error('ToastViewport 必须在 ToastProvider 中使用')
  return <ToastList onDismiss={value.dismissToast} toasts={value.toasts} />
}
