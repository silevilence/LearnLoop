import { Icon } from './Icon'
import { ReactNode } from 'react'

interface EmptyStateProps {
  action?: ReactNode
  icon?: ReactNode
  message: string
  title: string
}

export function EmptyState({
  action,
  icon = <Icon name="book" size={26} />,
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
