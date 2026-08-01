import { createContext } from 'react'

export type ToastKind = 'success' | 'error' | 'info'
export interface Toast {
  id: number
  kind: ToastKind
  message: string
}
export interface ToastContextValue {
  dismissToast: (id: number) => void
  pushToast: (message: string, kind?: ToastKind) => void
  toasts: Toast[]
}
export const ToastContext = createContext<ToastContextValue | undefined>(
  undefined,
)
