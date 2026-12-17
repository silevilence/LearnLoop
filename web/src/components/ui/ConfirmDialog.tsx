import { Modal } from './Modal'
import { Button } from './Button'

interface ConfirmDialogProps {
  actionLabel: string
  danger?: boolean
  loading?: boolean
  description: string
  onCancel: () => void
  onConfirm: () => void
  title: string
}

export function ConfirmDialog({
  actionLabel,
  danger = true,
  loading = false,
  description,
  onCancel,
  onConfirm,
  title,
}: ConfirmDialogProps) {
  return (
    <Modal
      onClose={() => {
        if (!loading) onCancel()
      }}
      title={title}
    >
      <p className={danger ? 'c-confirm-dialog__description' : undefined}>
        {description}
      </p>
      <div className="c-form-actions">
        <Button disabled={loading} onClick={onCancel} type="button">
          取消
        </Button>
        <Button
          loading={loading}
          onClick={onConfirm}
          type="button"
          variant={danger ? 'danger' : 'primary'}
        >
          {actionLabel}
        </Button>
      </div>
    </Modal>
  )
}
