import { Icon } from '../../components/ui/Icon'
import { Modal } from '../../components/ui/Modal'
import { runLink, useTodos } from '../../components/practice/useTodos'
import { ChangeEvent, useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import {
  practiceApi,
  Practice,
  PracticeFile,
  PracticeFrequency,
  PracticeInput,
  TableCell,
} from '../../api/practice'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { EmptyState } from '../../components/ui/EmptyState'
import { ErrorBanner } from '../../components/ui/ErrorBanner'
import { useToast } from '../../components/ui/useToast'
import { FrequencyDialog } from '../../components/practice/FrequencyDialog'
import { frequencyLabel } from '../../components/practice/frequency'
import { PracticeHistoryDialog } from '../../components/practice/PracticeHistoryDialog'
import { PdfPreviewDialog } from '../../components/practice/PdfPreviewDialog'

type PendingPDF = { file: File; role: 'question' | 'answer' }

export function PracticePage() {
  const { id = '' } = useParams()
  return <PracticeDetails id={id} key={id} />
}
function PracticeDetails({ id }: { id: string }) {
  const navigate = useNavigate()
  const { pushToast } = useToast()
  const pending = useTodos()
  const todo = pending.todos.find((t) => t.practice.id === id)
  const [original, setOriginal] = useState<Practice>()
  const [practice, setPractice] = useState<Practice>()
  const [files, setFiles] = useState<PracticeFile[]>([])
  const [pendingPDFs, setPendingPDFs] = useState<PendingPDF[]>([])
  const [error, setError] = useState<string>()
  const [saving, setSaving] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [showFrequencyDialog, setShowFrequencyDialog] = useState(false)
  const [showHistory, setShowHistory] = useState(false)
  const [fileToDelete, setFileToDelete] = useState<PracticeFile>()
  const [previewFile, setPreviewFile] = useState<PracticeFile>()
  const load = useCallback(async () => {
    try {
      setError(undefined)
      const item = await practiceApi.get(id)
      setOriginal(item)
      setPractice(item)
      if (item.type === 'offline')
        setFiles(
          (await practiceApi.listFiles(id)).filter(
            (file) => file.kind === 'document',
          ),
        )
    } catch (caught) {
      setError(messageOf(caught))
    }
  }, [id])
  useEffect(() => {
    void load()
  }, [load])
  async function save() {
    if (!practice) return
    try {
      setSaving(true)
      const input: PracticeInput = {
        title: practice.title,
        type: practice.type,
        frequency: practice.frequency,
        table: practice.table,
        passingMode: practice.passingMode,
        passingValue: practice.passingValue,
        associations: (practice.associations ?? []).map(
          ({ resourceType, resourceId }) => ({ resourceType, resourceId }),
        ),
      }
      const updated = await practiceApi.update(id, input)
      setOriginal(updated)
      setPractice(updated)
      for (const pending of pendingPDFs) {
        const data = new FormData()
        data.set('file', pending.file)
        data.set('kind', 'document')
        data.set('role', pending.role)
        const uploaded = await practiceApi.uploadFile(id, data)
        setFiles((items) => [...items, uploaded])
        setPendingPDFs((items) => items.filter((item) => item !== pending))
      }
      pushToast('练习设置已保存。', 'success')
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
    } finally {
      setSaving(false)
    }
  }
  async function changeFrequency(frequency: PracticeFrequency, note: string) {
    if (!practice) return
    const updated = await practiceApi.changeFrequency(id, frequency, note)
    setPractice({
      ...practice,
      pendingFrequency: updated.pendingFrequency,
      pendingFrequencyDate: updated.pendingFrequencyDate,
      pendingFrequencyNote: updated.pendingFrequencyNote,
    })
    setShowFrequencyDialog(false)
    pushToast('新频率将从明天开始生效。', 'success')
  }
  function selectPDF(
    event: ChangeEvent<HTMLInputElement>,
    role: 'question' | 'answer',
  ) {
    const selected = Array.from(event.target.files ?? [])
    if (selected.some((file) => !/\.pdf$/i.test(file.name))) {
      pushToast('请选择 PDF 文件。', 'error')
      return
    }
    if (selected.some((file) => file.size > 20 * 1024 * 1024)) {
      pushToast('每个 PDF 不能超过 20 MB。', 'error')
      return
    }
    setPendingPDFs((items) => [
      ...items,
      ...selected.map((file) => ({ file, role })),
    ])
    event.target.value = ''
  }
  async function deleteFile() {
    if (!fileToDelete) return
    try {
      setSaving(true)
      await practiceApi.deleteFile(fileToDelete.id)
      setFiles((items) => items.filter((file) => file.id !== fileToDelete.id))
      pushToast('PDF 已删除。', 'success')
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
    } finally {
      setSaving(false)
      setFileToDelete(undefined)
    }
  }
  if (error) return <ErrorBanner message={error} onRetry={() => void load()} />
  if (!practice)
    return (
      <section className="p-practice">
        <div className="c-skeleton c-skeleton--large" />
      </section>
    )
  const dirty =
    original?.title !== practice.title ||
    original?.table !== practice.table ||
    original?.passingValue !== practice.passingValue ||
    original?.passingMode !== practice.passingMode ||
    pendingPDFs.length > 0
  const count =
    practice.table.cells
      ?.flat()
      .filter((c) => c.state === 'practice' && c.value.trim()).length ?? 0
  const random = practice.table.mode === 'random'
  const limit = random ? (practice.table.randomCount ?? 1) : count
  const issue = !practice.title.trim()
    ? '请填写练习名称。'
    : practice.type === 'offline'
      ? ''
      : !count
        ? '至少填写一个参与练习的标准答案。'
        : random && (!Number.isInteger(limit) || limit < 1 || limit > count)
          ? '随机数量应在 1 到 ' + count + ' 之间。'
          : !Number.isInteger(practice.passingValue) ||
              practice.passingValue <
                (practice.passingMode === 'error_count' ? 0 : 1) ||
              practice.passingValue >
                (practice.passingMode === 'accuracy' ? 100 : limit)
            ? '请检查合格要求，正确率为 1–100%，题数不能超过出题数量。'
            : ''
  return (
    <div className="p-practice">
      <Link
        className="c-inline p-practice__back"
        to={'/tasks/' + practice.taskId}
      >
        <Icon name="back" size={16} />
        返回任务
      </Link>
      <header className="p-practice__hero">
        <div>
          <span className="c-tag">
            {practice.type === 'table' ? '填表练习' : '线下练习'}
          </span>
          <h1>{original?.title}</h1>
        </div>
        <div className="p-practice__actions">
          <Button onClick={() => setShowHistory(true)}>
            <Icon name="clock" />
            练习记录
          </Button>
          {pending.error ? (
            <Button onClick={pending.refresh}>重载待办</Button>
          ) : todo ? (
            <Button
              disabled={dirty || saving}
              onClick={() => navigate(runLink(todo))}
              variant="primary"
            >
              <Icon name="play" size={15} />
              {todo.instance.timerStatus
                ? '继续练习'
                : todo.overdue
                  ? '补做'
                  : '开始练习'}
            </Button>
          ) : (
            <span className="c-tag">
              {pending.loading ? '正在加载' : '暂无待办'}
            </span>
          )}
        </div>
      </header>
      <section
        className="p-practice__panel c-panel"
        inert={saving}
        aria-busy={saving}
      >
        <div className="p-practice__basics">
          <label>
            练习名称
            <input
              maxLength={200}
              onChange={(e) =>
                setPractice({ ...practice, title: e.target.value })
              }
              value={practice.title}
            />
          </label>
          <div>
            <span>复习频率</span>
            <div className="p-inline-actions">
              <strong>{frequencyLabel(practice.frequency)}</strong>
              <Button
                disabled={saving}
                onClick={() => setShowFrequencyDialog(true)}
              >
                修改频率
              </Button>
            </div>
            {practice.pendingFrequency && (
              <p className="p-practice__pending">
                {practice.pendingFrequencyDate} 生效 ·{' '}
                {frequencyLabel(practice.pendingFrequency)}
              </p>
            )}
          </div>
        </div>
        {practice.type === 'table' ? (
          <TableSettings practice={practice} onChange={setPractice} />
        ) : (
          <OfflineFiles
            files={files}
            onDelete={setFileToDelete}
            onPreview={setPreviewFile}
            onRoleChange={async (file, role) => {
              try {
                const updated = await practiceApi.updateFileRole(file.id, role)
                setFiles((items) =>
                  items.map((item) =>
                    item.id === updated.id ? updated : item,
                  ),
                )
                pushToast('已更新 PDF 用途', 'success')
              } catch (caught) {
                pushToast(messageOf(caught), 'error')
              }
            }}
            onRemovePending={(index) =>
              setPendingPDFs((items) =>
                items.filter((_, itemIndex) => itemIndex !== index),
              )
            }
            onSelect={selectPDF}
            pending={pendingPDFs}
          />
        )}
        <div
          className={
            'c-form-actions p-practice__footer' + (dirty ? ' is-dirty' : '')
          }
        >
          <Button
            disabled={saving}
            onClick={() => setDeleting(true)}
            variant="danger"
          >
            删除练习
          </Button>
          {issue ? (
            <span role="alert" className="c-field-error">
              {issue}
            </span>
          ) : (
            dirty && <small>有未保存的修改，请保存后再开始练习</small>
          )}
          <Button
            loading={saving}
            disabled={!dirty || !!issue}
            onClick={() => void save()}
            variant="primary"
          >
            保存设置
          </Button>
        </div>
      </section>
      {deleting && (
        <ConfirmDialog
          actionLabel="删除练习"
          description="将永久删除练习、历史记录和上传文件，此操作无法撤销。"
          onCancel={() => setDeleting(false)}
          loading={saving}
          onConfirm={() => {
            setSaving(true)
            void practiceApi
              .remove(id)
              .then(() => {
                pushToast('已删除练习', 'success')
                navigate('/tasks/' + practice.taskId)
              })
              .catch((e) => pushToast(messageOf(e), 'error'))
              .finally(() => setSaving(false))
          }}
          title="确认删除练习？"
        />
      )}
      {showFrequencyDialog && (
        <FrequencyDialog
          initialValue={practice.pendingFrequency ?? practice.frequency}
          onClose={() => setShowFrequencyDialog(false)}
          onSubmit={changeFrequency}
          requireNote
        />
      )}
      {showHistory && (
        <PracticeHistoryDialog
          onClose={() => setShowHistory(false)}
          practiceId={practice.id}
          title={practice.title}
        />
      )}
      {fileToDelete && (
        <ConfirmDialog
          loading={saving}
          actionLabel="删除 PDF"
          description={`将删除「${fileToDelete.name}」，此操作无法撤销。`}
          onCancel={() => setFileToDelete(undefined)}
          onConfirm={() => void deleteFile()}
          title="确认删除 PDF？"
        />
      )}
      {previewFile && (
        <PdfPreviewDialog
          file={previewFile}
          onClose={() => setPreviewFile(undefined)}
        />
      )}
    </div>
  )
}

function TableSettings({
  practice,
  onChange,
}: {
  practice: Practice
  onChange: (practice: Practice) => void
}) {
  const [remove, setRemove] = useState<'行' | '列'>()
  const cells = practice.table.cells
  const [menuCell, setMenuCell] = useState<{ row: number; column: number }>()
  function updateCell(row: number, column: number, patch: Partial<TableCell>) {
    onChange({
      ...practice,
      table: {
        ...practice.table,
        cells: cells.map((items, r) =>
          items.map((cell, c) =>
            r === row && c === column ? { ...cell, ...patch } : cell,
          ),
        ),
      },
    })
  }
  function updateLine(
    axis: 'row' | 'column',
    index: number,
    state: TableCell['state'],
  ) {
    onChange({
      ...practice,
      table: {
        ...practice.table,
        cells: cells.map((row, r) =>
          row.map((cell, c) =>
            axis === 'row'
              ? r === index
                ? { ...cell, state }
                : cell
              : c === index
                ? { ...cell, state }
                : cell,
          ),
        ),
      },
    })
  }
  function addRow() {
    const width = cells[0]?.length ?? 1
    onChange({
      ...practice,
      table: {
        ...practice.table,
        cells: [
          ...cells,
          Array.from({ length: width }, () => ({
            value: '',
            state: 'empty' as const,
          })),
        ],
      },
    })
  }
  function addColumn() {
    onChange({
      ...practice,
      table: {
        ...practice.table,
        cells: cells.map((row) => [
          ...row,
          { value: '', state: 'empty' as const },
        ]),
      },
    })
  }
  function removeRow() {
    if (cells.length > 1)
      onChange({
        ...practice,
        table: { ...practice.table, cells: cells.slice(0, -1) },
      })
  }
  function removeColumn() {
    if ((cells[0]?.length ?? 0) > 1)
      onChange({
        ...practice,
        table: {
          ...practice.table,
          cells: cells.map((row) => row.slice(0, -1)),
        },
      })
  }
  return (
    <>
      <div className="p-section-heading">
        <div>
          <h2>
            <Icon name="table" />
            标准答案表
          </h2>
        </div>
        <div className="p-inline-actions">
          <Button disabled={cells.length >= 50} onClick={addRow}>
            + 行
          </Button>
          <Button
            disabled={cells.length <= 1}
            onClick={() =>
              cells[cells.length - 1].some((c) => c.value.trim())
                ? setRemove('行')
                : removeRow()
            }
          >
            − 行
          </Button>
          <Button disabled={(cells[0]?.length ?? 0) >= 50} onClick={addColumn}>
            + 列
          </Button>
          <Button
            disabled={(cells[0]?.length ?? 0) <= 1}
            onClick={() =>
              cells.some((row) => row[row.length - 1].value.trim())
                ? setRemove('列')
                : removeColumn()
            }
          >
            − 列
          </Button>
        </div>
      </div>
      <p className="c-table-editor__hint">
        填写标准答案，点格子内的类型可改为固定提示或不出题。留空不出题。
      </p>
      <div className="c-table-editor">
        {cells.map((row, r) => (
          <div className="c-table-editor__row" key={r}>
            {row.map((cell, c) => (
              <div
                className={`c-table-editor__cell is-${cell.state}`}
                key={c}
                onContextMenu={(event) => {
                  event.preventDefault()
                  event.stopPropagation()
                  setMenuCell({ row: r, column: c })
                }}
              >
                <input
                  aria-label={`第 ${r + 1} 行第 ${c + 1} 列内容`}
                  maxLength={2000}
                  onChange={(event) =>
                    updateCell(r, c, {
                      value: event.target.value,
                      state:
                        cell.state === 'empty' && !cell.value
                          ? 'practice'
                          : cell.state,
                    })
                  }
                  value={cell.value}
                />
                <button
                  type="button"
                  aria-label={'第 ' + (r + 1) + ' 行第 ' + (c + 1) + ' 列类型'}
                  onClick={() => setMenuCell({ row: r, column: c })}
                >
                  {cell.state === 'practice'
                    ? '参与练习'
                    : cell.state === 'fixed'
                      ? '固定显示'
                      : '不出题'}{' '}
                  ▾
                </button>
              </div>
            ))}
          </div>
        ))}
      </div>
      {remove && (
        <ConfirmDialog
          title={'删除最后一' + remove + '？'}
          description="其中的提示和标准答案也会被移除。"
          actionLabel={'删除' + remove}
          onCancel={() => setRemove(undefined)}
          onConfirm={() => {
            if (remove === '行') removeRow()
            else removeColumn()
            setRemove(undefined)
          }}
        />
      )}
      {menuCell && (
        <Modal
          title={
            '第 ' +
            (menuCell.row + 1) +
            ' 行第 ' +
            (menuCell.column + 1) +
            ' 列'
          }
          onClose={() => setMenuCell(undefined)}
        >
          <div className="c-table-editor__menu">
            {(
              [
                ['practice', '参与练习'],
                ['fixed', '固定显示'],
                ['empty', '不出题'],
              ] as Array<[TableCell['state'], string]>
            ).map(([state, label]) => (
              <button
                key={state}
                onClick={() => {
                  updateCell(menuCell.row, menuCell.column, { state })
                  setMenuCell(undefined)
                }}
                type="button"
              >
                {label}
              </button>
            ))}
            <button
              onClick={() => {
                updateLine('row', menuCell.row, 'fixed')
                setMenuCell(undefined)
              }}
              type="button"
            >
              整行固定显示
            </button>
            <button
              onClick={() => {
                updateLine('column', menuCell.column, 'fixed')
                setMenuCell(undefined)
              }}
              type="button"
            >
              整列固定显示
            </button>
          </div>
        </Modal>
      )}
      <div className="p-practice__rules">
        <label>
          练习范围
          <select
            onChange={(event) =>
              onChange({
                ...practice,
                table: {
                  ...practice.table,
                  mode: event.target.value as 'all' | 'random',
                  randomCount: practice.table.randomCount || 1,
                },
              })
            }
            value={practice.table.mode}
          >
            <option value="all">全部参与格</option>
            <option value="random">随机指定数量</option>
          </select>
        </label>
        {practice.table.mode === 'random' && (
          <label>
            随机数量
            <input
              min="1"
              onChange={(event) =>
                onChange({
                  ...practice,
                  table: {
                    ...practice.table,
                    randomCount: Number(event.target.value),
                  },
                })
              }
              type="number"
              value={practice.table.randomCount ?? 1}
            />
          </label>
        )}
        <label>
          合格规则
          <select
            onChange={(event) =>
              onChange({
                ...practice,
                passingMode: event.target.value as Practice['passingMode'],
                passingValue:
                  event.target.value === 'accuracy'
                    ? 80
                    : event.target.value === 'correct_count'
                      ? 1
                      : 0,
              })
            }
            value={practice.passingMode}
          >
            <option value="accuracy">正确率 ≥</option>
            <option value="correct_count">正确数 ≥</option>
            <option value="error_count">错误数 ≤</option>
          </select>
        </label>
        <label>
          {practice.passingMode === 'accuracy' ? '要求（%）' : '要求（题）'}
          <input
            min="0"
            onChange={(event) =>
              onChange({
                ...practice,
                passingValue: Number(event.target.value),
              })
            }
            type="number"
            value={practice.passingValue}
          />
        </label>
      </div>
    </>
  )
}
function OfflineFiles({
  files,
  pending,
  onSelect,
  onDelete,
  onPreview,
  onRoleChange,
  onRemovePending,
}: {
  files: PracticeFile[]
  pending: PendingPDF[]
  onSelect: (
    event: ChangeEvent<HTMLInputElement>,
    role: 'question' | 'answer',
  ) => void
  onDelete: (file: PracticeFile) => void
  onPreview: (file: PracticeFile) => void
  onRoleChange: (
    file: PracticeFile,
    role: 'question' | 'answer',
  ) => Promise<void>
  onRemovePending: (index: number) => void
}) {
  return (
    <>
      <div className="p-section-heading">
        <div>
          <h2>
            <Icon name="note" />
            PDF 习题与答案
          </h2>
        </div>
      </div>
      <div className="p-pdf-list">
        {files.map((file) => (
          <article key={file.id}>
            <span className="c-tag">
              {file.role === 'question' ? '习题' : '答案'}
            </span>
            <strong>{file.name}</strong>
            <label className="p-pdf-list__role">
              用途
              <select
                onChange={(event) =>
                  void onRoleChange(
                    file,
                    event.target.value as 'question' | 'answer',
                  )
                }
                value={file.role}
              >
                <option value="question">习题</option>
                <option value="answer">答案</option>
              </select>
            </label>
            <div className="p-pdf-list__actions">
              <Button onClick={() => onPreview(file)}>预览</Button>
              {file.role === 'question' && (
                <a
                  className="c-button c-button--secondary"
                  href={file.url}
                  rel="noreferrer"
                  target="_blank"
                >
                  打开并打印
                </a>
              )}
              <Button onClick={() => onDelete(file)} variant="danger">
                删除
              </Button>
            </div>
          </article>
        ))}
        {pending.map((item, index) => (
          <article className="is-pending" key={`${item.file.name}-${index}`}>
            <span className="c-tag">
              {item.role === 'question' ? '习题' : '答案'}
            </span>
            <strong>{item.file.name}</strong>
            <small>待保存</small>
            <Button onClick={() => onRemovePending(index)} variant="danger">
              移除
            </Button>
          </article>
        ))}
      </div>
      {!files.length && !pending.length && (
        <EmptyState
          message="选择 PDF 后会先显示为待保存；点击“保存设置”才会真正上传。"
          title="还没有 PDF 材料"
        />
      )}
      <div className="p-upload-row">
        <label className="c-button">
          选择习题 PDF
          <input
            multiple
            accept="application/pdf"
            onChange={(event) => onSelect(event, 'question')}
            type="file"
          />
        </label>
        <label className="c-button">
          选择答案 PDF
          <input
            multiple
            accept="application/pdf"
            onChange={(event) => onSelect(event, 'answer')}
            type="file"
          />
        </label>
      </div>
    </>
  )
}
function messageOf(error: unknown) {
  return error instanceof Error ? error.message : '暂时无法处理练习。'
}
