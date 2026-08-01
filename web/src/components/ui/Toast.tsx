import {
  ReactNode,
  useCallback,
  useContext,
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
  const pushToast = useCallback(
    (message: string, kind: ToastKind = 'info') => {
      const id = ++nextToastId.current
      setToasts((current) => [...current, { id, kind, message }])
      window.setTimeout(() => dismissToast(id), 3000)
    },
    [dismissToast],
  )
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
