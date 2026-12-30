import { PracticeFile } from '../../api/practice'
import { Modal } from '../ui/Modal'

interface PdfPreviewDialogProps {
  file: PracticeFile
  onClose: () => void
}

export function PdfPreviewDialog({ file, onClose }: PdfPreviewDialogProps) {
  return (
    <Modal className="c-modal--pdf" onClose={onClose} title={file.name}>
      <iframe
        className="c-pdf-viewer"
        src={file.url}
        title={`预览 ${file.name}`}
      />
    </Modal>
  )
}
