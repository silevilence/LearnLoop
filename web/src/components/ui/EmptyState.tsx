import { ReactNode } from 'react'

interface EmptyStateProps {
  action?: ReactNode
  icon?: string
  message: string
  title: string
}

export function EmptyState({
  action,
  icon = '✦',
  message,
  title,
}: EmptyStateProps) {
  return (
    <section className="c-empty-state">
      <span aria-hidden="true" className="c-empty-state__icon">
        {icon}
      </span>
      <h3>{title}</h3>
      <p>{message}</p>
      {action}
    </section>
  )
}
