import { ButtonHTMLAttributes, PropsWithChildren } from 'react'

type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost'

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  loading?: boolean
  variant?: ButtonVariant
}

export function Button({
  children,
  className = '',
  loading = false,
  variant = 'secondary',
  ...props
}: PropsWithChildren<ButtonProps>) {
  return (
    <button
      className={`c-button c-button--${variant} ${className}`.trim()}
      disabled={loading || props.disabled}
      {...props}
    >
      {loading && <span aria-hidden="true" className="c-button__spinner" />}
      {children}
    </button>
  )
}
