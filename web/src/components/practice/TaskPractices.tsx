import { FormEvent, useCallback, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { practiceApi, Practice, PracticeFrequency, PracticeInput, PracticeType } from '../../api/practice'
import { Button } from '../ui/Button'
import { EmptyState } from '../ui/EmptyState'
import { Modal } from '../ui/Modal'
import { useToast } from '../ui/useToast'
import { FrequencyPicker } from './FrequencyPicker'
import { frequencyLabel } from './frequency'
import { PracticeHistoryDialog } from './PracticeHistoryDialog'

const DEFAULT_TABLE: PracticeInput['table'] = {
  cells: [
    [{ value: '项目', state: 'fixed' }, { value: '答案', state: 'fixed' }],
    [{ value: '示例', state: 'fixed' }, { value: '请填写标准答案', state: 'practice' }],
  ], mode: 'all',
}

export function TaskPractices({ taskId }: { taskId: string }) {
  const [practices, setPractices] = useState<Practice[]>([])
  const [showCreate, setShowCreate] = useState(false)
  const [loading, setLoading] = useState(true)
  const [historyPractice, setHistoryPractice] = useState<Practice>()
  const navigate = useNavigate()
  const { pushToast } = useToast()
  const load = useCallback(async () => { try { setLoading(true); setPractices(await practiceApi.listForTask(taskId)) } catch (error) { pushToast(messageOf(error), 'error') } finally { setLoading(false) } }, [pushToast, taskId])
  useEffect(() => { void load() }, [load])
  return <section className="p-task-practices">
    <div className="p-section-heading"><div><p className="p-eyebrow">练习与复习</p><h2>把知识变成行动</h2></div><Button onClick={() => setShowCreate(true)} variant="primary">+ 新建练习</Button></div>
    {loading ? <div className="c-skeleton c-skeleton--card" /> : practices.length ? <div className="p-practice-list">{practices.map((practice) => <article className="p-practice-row" key={practice.id}><Link className="p-practice-row__main" to={`/practices/${practice.id}`}><span className="c-tag">{practice.type === 'table' ? '填表' : '线下'}</span><strong>{practice.title}</strong><small>{frequencyLabel(practice.frequency)} · 下次 {practice.nextDueDate || '按计划生成'}</small></Link><div className="p-practice-row__actions"><Button onClick={() => navigate(`/practice/${practice.id}/run`)} variant="primary">开始练习</Button><Button onClick={() => setHistoryPractice(practice)}>练习记录</Button></div></article>)}</div> : <EmptyState action={<Button onClick={() => setShowCreate(true)} variant="primary">创建练习</Button>} icon="⏱" message="从一次小复习开始，系统会把下一次安排到合适的日子。" title="这个任务还没有练习" />}
    {showCreate && <CreatePractice taskId={taskId} onClose={() => setShowCreate(false)} onCreated={(practice) => { setPractices((items) => [...items, practice]); setShowCreate(false); pushToast('练习已创建，今天就可以开始。', 'success') }} />}
    {historyPractice && <PracticeHistoryDialog onClose={() => setHistoryPractice(undefined)} practiceId={historyPractice.id} title={historyPractice.title} />}
  </section>
}

function CreatePractice({ taskId, onClose, onCreated }: { taskId: string; onClose: () => void; onCreated: (practice: Practice) => void }) {
  const [title, setTitle] = useState('')
  const [type, setType] = useState<PracticeType>('table')
  const [frequency, setFrequency] = useState<PracticeFrequency>({ kind: 'daily' })
  const [error, setError] = useState<string>()
  const [saving, setSaving] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) { event.preventDefault(); if ((frequency.kind === 'weekly' && !frequency.weekdays?.length) || (frequency.kind === 'monthly' && !frequency.monthDays?.length)) { setError('请至少选择一个复习日期。'); return } try { setSaving(true); setError(undefined); onCreated(await practiceApi.create(taskId, { title, type, frequency, table: DEFAULT_TABLE, passingMode: 'accuracy', passingValue: 80, associations: [] })) } catch (caught) { setError(messageOf(caught)) } finally { setSaving(false) } }
  return <Modal onClose={onClose} title="新建练习"><form onSubmit={(event) => void submit(event)}><label>练习名称<input autoFocus maxLength={200} onChange={(event) => setTitle(event.target.value)} placeholder="例如：Go 并发表格复习" required value={title} /></label><label>练习类型<select onChange={(event) => setType(event.target.value as PracticeType)} value={type}><option value="table">填表练习</option><option value="offline">线下练习</option></select></label><FrequencyPicker onChange={setFrequency} value={frequency} />{error && <p className="c-field-error">{error}</p>}<div className="c-form-actions"><Button disabled={saving} type="submit" variant="primary">{saving ? '正在创建…' : '创建练习'}</Button><Button onClick={onClose} type="button">取消</Button></div></form></Modal>
}

function messageOf(error: unknown) { return error instanceof Error ? error.message : '暂时无法处理练习。' }
