import { FormEvent, useCallback, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import {
  practiceApi,
  Practice,
  PracticeFrequency,
  PracticeInput,
  PracticeType,
} from '../../api/practice'
import { Button } from '../ui/Button'
import { EmptyState } from '../ui/EmptyState'
import { Modal } from '../ui/Modal'
import { useToast } from '../ui/useToast'
import { FrequencyPicker } from './FrequencyPicker'
import { Icon } from '../ui/Icon'
import { useTodos, runLink } from './useTodos'
import { frequencyLabel, frequencyError } from './frequency'
import { PracticeHistoryDialog } from './PracticeHistoryDialog'

function initialTable(prompt: string, answer: string): PracticeInput['table'] {
  return {
    cells: [
      [
        { value: '项目', state: 'fixed' },
        { value: '答案', state: 'fixed' },
      ],
      [
        { value: prompt.trim(), state: 'fixed' },
        { value: answer.trim(), state: 'practice' },
      ],
    ],
    mode: 'all',
  }
}

export function TaskPractices({ taskId }: { taskId: string }) {
  const [practices, setPractices] = useState<Practice[]>([])
  const [showCreate, setShowCreate] = useState(false)
  const [loading, setLoading] = useState(true)
  const [historyPractice, setHistoryPractice] = useState<Practice>()
  const navigate = useNavigate()
  const pending = useTodos()
  const [failed, setFailed] = useState(false)
  const { pushToast } = useToast()
  const load = useCallback(async () => {
    try {
      setLoading(true)
      setFailed(false)
      setPractices(await practiceApi.listForTask(taskId))
    } catch (error) {
      setFailed(true)
      pushToast(messageOf(error), 'error')
    } finally {
      setLoading(false)
    }
  }, [pushToast, taskId])
  useEffect(() => {
    void load()
  }, [load])
  return (
    <section className="p-task-practices">
      <div className="p-section-heading">
        <h2>
          <Icon name="repeat" size={20} />
          练习计划
        </h2>
        <Button onClick={() => setShowCreate(true)} variant="primary">
          + 新建练习
        </Button>
      </div>
      {failed ? (
        <Button onClick={() => void load()}>重新加载练习</Button>
      ) : loading ? (
        <div className="c-skeleton c-skeleton--card" />
      ) : practices.length ? (
        <div className="p-practice-list">
          {practices.map((practice) => {
            const todo = pending.todos.find(
              (t) => t.practice.id === practice.id,
            )
            return (
              <article className="p-practice-row" key={practice.id}>
                <Link
                  className="p-practice-row__main"
                  to={`/practices/${practice.id}`}
                >
                  <span
                    className={
                      'p-todo-icon ' +
                      (practice.type === 'table' ? '' : 'is-offline')
                    }
                  >
                    <Icon name={practice.type === 'table' ? 'table' : 'pen'} />
                  </span>
                  <strong>{practice.title}</strong>
                  <small>
                    {practice.type === 'table' ? '填表' : '线下'} ·{' '}
                    {frequencyLabel(practice.frequency)} ·{' '}
                    {todo
                      ? todo.overdue
                        ? '逾期待补做'
                        : '今日待练'
                      : pending.loading
                        ? '正在加载'
                        : pending.error
                          ? '待办加载失败'
                          : '暂无待办'}
                  </small>
                </Link>
                <div className="p-practice-row__actions">
                  {todo ? (
                    <Link
                      className="c-button c-button--start"
                      to={runLink(todo)}
                    >
                      {todo.instance.timerStatus
                        ? '继续练习'
                        : todo.overdue
                          ? '补做'
                          : '开始练习'}
                    </Link>
                  ) : (
                    <Link className="c-button" to={'/practices/' + practice.id}>
                      练习设置
                    </Link>
                  )}
                  <Button onClick={() => setHistoryPractice(practice)}>
                    练习记录
                  </Button>
                </div>
              </article>
            )
          })}
        </div>
      ) : (
        <EmptyState
          message="创建填表或线下练习，按计划复习。"
          title="还没有练习计划"
        />
      )}
      {showCreate && (
        <CreatePractice
          taskId={taskId}
          onClose={() => setShowCreate(false)}
          onCreated={(practice) => {
            navigate('/practices/' + practice.id)
            pushToast('已创建练习，可以继续完善设置', 'success')
          }}
        />
      )}
      {historyPractice && (
        <PracticeHistoryDialog
          onClose={() => setHistoryPractice(undefined)}
          practiceId={historyPractice.id}
          title={historyPractice.title}
        />
      )}
    </section>
  )
}

function CreatePractice({
  taskId,
  onClose,
  onCreated,
}: {
  taskId: string
  onClose: () => void
  onCreated: (practice: Practice) => void
}) {
  const [prompt, setPrompt] = useState('')
  const [answer, setAnswer] = useState('')
  const [title, setTitle] = useState('')
  const [type, setType] = useState<PracticeType>('table')
  const [frequency, setFrequency] = useState<PracticeFrequency>({
    kind: 'daily',
  })
  const [error, setError] = useState<string>()
  const [saving, setSaving] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const issue = frequencyError(frequency)
    if (issue) {
      setError(issue)
      return
    }
    if (
      !title.trim() ||
      (type === 'table' && (!prompt.trim() || !answer.trim()))
    ) {
      setError('请填写练习名称和完整的第一道题。')
      return
    }
    try {
      setSaving(true)
      setError(undefined)
      onCreated(
        await practiceApi.create(taskId, {
          title,
          type,
          frequency,
          table:
            type === 'table'
              ? initialTable(prompt, answer)
              : { mode: 'all', cells: [] },
          passingMode: 'accuracy',
          passingValue: 80,
          associations: [],
        }),
      )
    } catch (caught) {
      setError(messageOf(caught))
    } finally {
      setSaving(false)
    }
  }
  return (
    <Modal onClose={onClose} title="新建练习">
      <form onSubmit={(event) => void submit(event)}>
        <label>
          练习名称
          <input
            autoFocus
            maxLength={200}
            onChange={(event) => setTitle(event.target.value)}
            placeholder="例如：Go 并发表格复习"
            required
            value={title}
          />
        </label>
        <label>
          练习类型
          <select
            onChange={(event) => setType(event.target.value as PracticeType)}
            value={type}
          >
            <option value="table">填表练习</option>
            <option value="offline">线下练习</option>
          </select>
        </label>
        {type === 'table' && (
          <>
            <div className="p-first-pair">
              <label>
                第一题 · 提示
                <input
                  required
                  maxLength={2000}
                  placeholder="例如：苹果"
                  value={prompt}
                  onChange={(e) => setPrompt(e.target.value)}
                />
              </label>
              <label>
                标准答案
                <input
                  required
                  maxLength={2000}
                  placeholder="例如：apple"
                  value={answer}
                  onChange={(e) => setAnswer(e.target.value)}
                />
              </label>
            </div>
            <small>创建后可在答案表中继续添加题目。</small>
          </>
        )}
        <FrequencyPicker onChange={setFrequency} value={frequency} />
        {error && <p className="c-field-error">{error}</p>}
        <div className="c-form-actions">
          <Button disabled={saving} type="submit" variant="primary">
            {saving ? '正在创建…' : '创建练习'}
          </Button>
          <Button onClick={onClose} type="button">
            取消
          </Button>
        </div>
      </form>
    </Modal>
  )
}

function messageOf(error: unknown) {
  return error instanceof Error ? error.message : '暂时无法处理练习。'
}
