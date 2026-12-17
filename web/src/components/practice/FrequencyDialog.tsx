import { FormEvent, useState } from 'react'
import { PracticeFrequency } from '../../api/practice'
import { Button } from '../ui/Button'
import { Modal } from '../ui/Modal'
import { FrequencyPicker } from './FrequencyPicker'
import { frequencyError } from './frequency'

export function FrequencyDialog({
  initialValue,
  onClose,
  onSubmit,
  requireNote,
}: {
  initialValue: PracticeFrequency
  onClose: () => void
  onSubmit: (frequency: PracticeFrequency, note: string) => Promise<void>
  requireNote: boolean
}) {
  const [frequency, setFrequency] = useState(initialValue)
  const [note, setNote] = useState('')
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string>()
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const issue = frequencyError(frequency)
    if (issue) {
      setError(issue)
      return
    }
    if (requireNote && !note.trim()) {
      setError('请说明本次调整的原因。')
      return
    }
    try {
      setSaving(true)
      setError(undefined)
      await onSubmit(frequency, note.trim())
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : '暂时无法保存频率。')
    } finally {
      setSaving(false)
    }
  }
  return (
    <Modal
      onClose={onClose}
      title={requireNote ? '修改复习频率' : '设置复习频率'}
    >
      <form onSubmit={(event) => void submit(event)}>
        <FrequencyPicker onChange={setFrequency} value={frequency} />
        {requireNote && (
          <label>
            修改说明
            <textarea
              maxLength={500}
              onChange={(event) => setNote(event.target.value)}
              placeholder="例如：这一阶段工作繁忙，改为每周复习三次。"
              required
              rows={3}
              value={note}
            />
          </label>
        )}
        {error && <p className="c-field-error">{error}</p>}
        <div className="c-form-actions">
          <Button disabled={saving} type="submit" variant="primary">
            {saving ? '正在保存…' : requireNote ? '保存，明天生效' : '确定频率'}
          </Button>
          <Button onClick={onClose} type="button">
            取消
          </Button>
        </div>
      </form>
    </Modal>
  )
}
