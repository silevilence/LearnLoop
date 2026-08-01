import { Modal } from './Modal'
import { Button } from './Button'

interface ConfirmDialogProps {
  actionLabel: string
  description: string
  onCancel: () => void
  onConfirm: () => void
  title: string
}

export function ConfirmDialog({
  actionLabel,
  description,
  onCancel,
  onConfirm,
  title,
}: ConfirmDialogProps) {
  return (
    <Modal onClose={onCancel} title={title}>
      <p className="c-confirm-dialog__description">{description}</p>
      <div className="c-form-actions">
        <Button onClick={onConfirm} type="button" variant="danger">
          {actionLabel}
        </Button>
        <Button onClick={onCancel} type="button">
          取消
        </Button>
      </div>
    </Modal>
  )
}
