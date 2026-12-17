interface ErrorBannerProps {
  message: string
  onDismiss?: () => void
  onRetry: () => void
}

export function ErrorBanner({ message, onDismiss, onRetry }: ErrorBannerProps) {
  return (
    <div className="c-error-banner" role="alert">
      <span>!</span>
      <p>{message}</p>
      <button onClick={onRetry} type="button">
        重试
      </button>
      {onDismiss && (
        <button
          aria-label="关闭错误提示"
          onClick={onDismiss}
          title="关闭"
          type="button"
        >
          ×
        </button>
      )}
    </div>
  )
}
