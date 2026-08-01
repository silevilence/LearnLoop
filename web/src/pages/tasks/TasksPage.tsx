import {
  FormEvent,
  lazy,
  Suspense,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import {
  learningApi,
  Material,
  MaterialInput,
  MaterialType,
  NoteInput,
  StudyNote,
  StudyTask,
  TaskInput,
  TaskStatus,
} from '../../api/learning'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { EmptyState } from '../../components/ui/EmptyState'
import { ErrorBanner } from '../../components/ui/ErrorBanner'
import { Modal } from '../../components/ui/Modal'
import { useToast } from '../../components/ui/useToast'
import { TaskPractices } from '../../components/practice/TaskPractices'

const MarkdownEditor = lazy(async () => {
  const module = await import('../../components/MarkdownEditor')
  return { default: module.MarkdownEditor }
})
const EMPTY_TASK: TaskInput = {
  title: '',
  description: '',
  status: 'in_progress',
}
const EMPTY_NOTE: NoteInput = { title: '', content: '' }
const MATERIAL_LABEL: Record<MaterialType, string> = {
  book: '书籍',
  video: '视频',
  article: '文章',
}
type ConfirmTarget =
  | { kind: 'task'; task: StudyTask }
  | { kind: 'material'; material: Material }
  | { kind: 'note'; note: StudyNote }

export function TasksPage() {
  const { taskId } = useParams()
  const navigate = useNavigate()
  const { pushToast } = useToast()
  const [tasks, setTasks] = useState<StudyTask[]>([])
  const [materials, setMaterials] = useState<Material[]>([])
  const [notes, setNotes] = useState<Record<string, StudyNote[]>>({})
  const [selectedCheckIns, setSelectedCheckIns] = useState<Set<string>>(
    new Set(),
  )
  const [taskForm, setTaskForm] = useState<TaskInput>(EMPTY_TASK)
  const [editingTaskId, setEditingTaskId] = useState<string>()
  const [showTaskDialog, setShowTaskDialog] = useState(false)
  const [showMaterialDialog, setShowMaterialDialog] = useState(false)
  const [editingMaterial, setEditingMaterial] = useState<Material>()
  const [materialTitle, setMaterialTitle] = useState('')
  const [materialType, setMaterialType] = useState<MaterialType>('book')
  const [pendingLinks, setPendingLinks] = useState<
    Array<{ name: string; url: string }>
  >([])
  const [linkName, setLinkName] = useState('')
  const [linkURL, setLinkURL] = useState('')
  const [noteMaterialId, setNoteMaterialId] = useState<string>()
  const [noteForm, setNoteForm] = useState<NoteInput>(EMPTY_NOTE)
  const [editingNoteId, setEditingNoteId] = useState<string>()
  const [loading, setLoading] = useState(true)
  const [workspaceLoading, setWorkspaceLoading] = useState(false)
  const [error, setError] = useState<string>()
  const [confirmTarget, setConfirmTarget] = useState<ConfirmTarget>()
  const workspaceRequest = useRef(0)

  const selectedTask = tasks.find((task) => task.id === taskId) ?? tasks[0]
  const selectedForCheckIn = useMemo(
    () =>
      selectedCheckIns.size
        ? [...selectedCheckIns]
        : selectedTask
          ? [selectedTask.id]
          : [],
    [selectedCheckIns, selectedTask],
  )

  const refreshTasks = useCallback(
    async (preferredTaskId?: string) => {
      try {
        setLoading(true)
        setError(undefined)
        const loadedTasks = await learningApi.listTasks()
        setTasks(loadedTasks)
        const nextId =
          preferredTaskId &&
          loadedTasks.some((task) => task.id === preferredTaskId)
            ? preferredTaskId
            : loadedTasks.some((task) => task.id === taskId)
              ? taskId
              : loadedTasks[0]?.id
        if (nextId && nextId !== taskId)
          navigate(`/tasks/${nextId}`, { replace: true })
      } catch (caught) {
        setError(messageOf(caught))
      } finally {
        setLoading(false)
      }
    },
    [navigate, taskId],
  )

  const loadTaskWorkspace = useCallback(async (id: string) => {
    const requestId = ++workspaceRequest.current
    try {
      setWorkspaceLoading(true)
      const loadedMaterials = await learningApi.listMaterials(id)
      if (requestId !== workspaceRequest.current) return
      setMaterials(loadedMaterials)
      const notesByMaterial = await Promise.all(
        loadedMaterials.map(
          async (material) =>
            [material.id, await learningApi.listNotes(material.id)] as const,
        ),
      )
      if (requestId !== workspaceRequest.current) return
      setNotes(Object.fromEntries(notesByMaterial))
    } catch (caught) {
      setError(messageOf(caught))
    } finally {
      if (requestId === workspaceRequest.current) setWorkspaceLoading(false)
    }
  }, [])
  useEffect(() => {
    void refreshTasks()
  }, [refreshTasks])
  useEffect(() => {
    if (selectedTask) void loadTaskWorkspace(selectedTask.id)
    else {
      workspaceRequest.current += 1
      setMaterials([])
      setNotes({})
    }
  }, [loadTaskWorkspace, selectedTask])
  function openNewTask() {
    setEditingTaskId(undefined)
    setTaskForm(EMPTY_TASK)
    setShowTaskDialog(true)
  }
  function openTaskEditor(task: StudyTask) {
    setEditingTaskId(task.id)
    setTaskForm({
      title: task.title,
      description: task.description,
      status: task.status,
    })
    setShowTaskDialog(true)
  }
  async function saveTask(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    try {
      const task = editingTaskId
        ? await learningApi.updateTask(editingTaskId, taskForm)
        : await learningApi.createTask(taskForm)
      setShowTaskDialog(false)
      await refreshTasks(task.id)
      pushToast(editingTaskId ? '已保存任务更改' : '已创建学习任务', 'success')
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
    }
  }
  async function checkIn() {
    if (!selectedForCheckIn.length) return
    try {
      await learningApi.checkIn(selectedForCheckIn)
      setSelectedCheckIns(new Set())
      await refreshTasks(selectedTask?.id)
      pushToast('已完成今日打卡', 'success')
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
    }
  }
  function openMaterialDialog(material?: Material) {
    if (!selectedTask) {
      pushToast('请先创建或选择一个学习任务。', 'error')
      return
    }
    setEditingMaterial(material)
    setMaterialTitle(material?.title ?? '')
    setMaterialType(material?.type ?? 'book')
    setPendingLinks(
      material?.links.map((link) => ({ name: link.name, url: link.url })) ?? [],
    )
    setLinkName('')
    setLinkURL('')
    setShowMaterialDialog(true)
  }
  async function saveMaterial(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!selectedTask) return
    const input: MaterialInput = {
      title: materialTitle,
      type: materialType,
      links: pendingLinks,
    }
    try {
      if (editingMaterial)
        await learningApi.updateMaterial(editingMaterial.id, input)
      else await learningApi.createMaterial(selectedTask.id, input)
      setShowMaterialDialog(false)
      await loadTaskWorkspace(selectedTask.id)
      pushToast(editingMaterial ? '已更新教材' : '已添加教材', 'success')
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
    }
  }
  function addLink() {
    if (!linkName.trim() || !linkURL.trim()) return
    setPendingLinks((links) => [
      ...links,
      { name: linkName.trim(), url: linkURL.trim() },
    ])
    setLinkName('')
    setLinkURL('')
  }
  function startNote(materialId: string, note?: StudyNote) {
    setNoteMaterialId(materialId)
    setEditingNoteId(note?.id)
    setNoteForm(
      note ? { title: note.title, content: note.content } : EMPTY_NOTE,
    )
  }
  async function saveNote(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!noteMaterialId) return
    try {
      if (editingNoteId) await learningApi.updateNote(editingNoteId, noteForm)
      else await learningApi.createNote(noteMaterialId, noteForm)
      setNoteMaterialId(undefined)
      setEditingNoteId(undefined)
      setNoteForm(EMPTY_NOTE)
      if (selectedTask) {
        await loadTaskWorkspace(selectedTask.id)
        await refreshTasks(selectedTask.id)
      }
      pushToast('笔记已保存，并完成今日打卡', 'success')
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
    }
  }
  async function confirmDelete() {
    if (!confirmTarget) return
    try {
      if (confirmTarget.kind === 'task') {
        await learningApi.deleteTask(confirmTarget.task.id)
        await refreshTasks()
      }
      if (confirmTarget.kind === 'material') {
        await learningApi.deleteMaterial(confirmTarget.material.id)
        if (selectedTask) await loadTaskWorkspace(selectedTask.id)
      }
      if (confirmTarget.kind === 'note') {
        await learningApi.deleteNote(confirmTarget.note.id)
        if (selectedTask) await loadTaskWorkspace(selectedTask.id)
        setNoteMaterialId(undefined)
        setEditingNoteId(undefined)
      }
      pushToast('已删除', 'success')
      setConfirmTarget(undefined)
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
      setConfirmTarget(undefined)
    }
  }

  return (
    <div className="p-tasks">
      <header className="p-page-heading p-tasks__page-heading">
        <div>
          <p className="p-eyebrow">学习工作区</p>
          <h1>任务</h1>
          <p>把教材、笔记和每天的小进展放在同一个清晰的地方。</p>
        </div>
        <Button onClick={openNewTask} variant="primary">
          + 新建学习任务
        </Button>
      </header>
      {error && (
        <ErrorBanner
          message={error}
          onDismiss={() => setError(undefined)}
          onRetry={() => void refreshTasks(selectedTask?.id)}
        />
      )}
      {loading ? (
        <WorkspaceSkeleton />
      ) : (
        <section className="p-tasks__layout">
          <aside aria-label="学习任务" className="p-task-sidebar">
            <div className="p-task-sidebar__heading">
              <div>
                <p>学习任务</p>
                <span>
                  {tasks.filter((task) => task.status === 'in_progress').length}{' '}
                  个正在进行
                </span>
              </div>
              <button
                aria-label="新建学习任务"
                className="c-icon-button"
                onClick={openNewTask}
                title="新建学习任务"
                type="button"
              >
                +
              </button>
            </div>
            <div className="p-task-list">
              {tasks.map((task) => (
                <article
                  className={`p-task-row ${task.id === selectedTask?.id ? 'is-selected' : ''}`}
                  key={task.id}
                >
                  <label
                    className="p-task-check"
                    title="选择后可与其他任务一起打卡"
                  >
                    <input
                      checked={selectedCheckIns.has(task.id)}
                      onChange={() =>
                        setSelectedCheckIns((current) => {
                          const next = new Set(current)
                          if (next.has(task.id)) next.delete(task.id)
                          else next.add(task.id)
                          return next
                        })
                      }
                      type="checkbox"
                    />
                  </label>
                  <button
                    className="p-task-row__main"
                    onClick={() => navigate(`/tasks/${task.id}`)}
                    type="button"
                  >
                    <span className={`p-status-dot ${task.status}`} />
                    <strong>{task.title}</strong>
                    <small>
                      {task.status === 'completed'
                        ? '已完成'
                        : task.checkedInToday
                          ? '今日已打卡'
                          : '等待开始'}
                    </small>
                  </button>
                  {task.checkedInToday && (
                    <span className="p-done-mark">✓</span>
                  )}
                </article>
              ))}
              {!tasks.length && (
                <EmptyState
                  action={<Button onClick={openNewTask}>建立第一个任务</Button>}
                  message="从一个明确的目标开始。"
                  title="还没有学习任务"
                />
              )}
            </div>
            <Button
              disabled={!selectedForCheckIn.length}
              onClick={() => void checkIn()}
              variant="primary"
            >
              ● 为 {selectedForCheckIn.length || '—'} 个任务打卡
            </Button>
          </aside>
          <section className="p-task-content">
            {selectedTask ? (
              <>
                <header className="p-task-hero">
                  <div>
                    <span className={`c-tag c-tag--${selectedTask.status}`}>
                      {selectedTask.status === 'completed'
                        ? '已完成'
                        : '进行中'}
                    </span>
                    <h2>{selectedTask.title}</h2>
                    <p>
                      {selectedTask.description ||
                        '还没有目标说明。点击“管理任务”补充这一阶段的学习目标。'}
                    </p>
                  </div>
                  <div className="p-task-hero__actions">
                    <Button onClick={() => openTaskEditor(selectedTask)}>
                      管理任务
                    </Button>
                    <Button
                      onClick={() =>
                        setConfirmTarget({ kind: 'task', task: selectedTask })
                      }
                      variant="danger"
                    >
                      删除任务
                    </Button>
                  </div>
                </header>
                <TaskPractices taskId={selectedTask.id} />
                <div className="p-section-heading">
                  <div>
                    <p className="p-eyebrow">这个任务的学习资料</p>
                    <h2>教材与笔记</h2>
                  </div>
                  <Button
                    onClick={() => openMaterialDialog()}
                    variant="primary"
                  >
                    + 添加教材
                  </Button>
                </div>
                {workspaceLoading ? (
                  <MaterialsSkeleton />
                ) : materials.length ? (
                  <div className="p-material-grid">
                    {materials.map((material) => (
                      <article className="p-material-card" key={material.id}>
                        <div className="p-material-card__top">
                          <span className="c-tag">
                            {MATERIAL_LABEL[material.type]}
                          </span>
                          <button
                            aria-label={`删除 ${material.title}`}
                            className="c-icon-button c-icon-button--danger"
                            onClick={() =>
                              setConfirmTarget({ kind: 'material', material })
                            }
                            title="删除教材"
                            type="button"
                          >
                            ×
                          </button>
                        </div>
                        <h3>{material.title}</h3>
                        {material.links.length > 0 && (
                          <div className="p-resource-links">
                            {material.links.map((link) => (
                              <a
                                href={link.url}
                                key={link.id}
                                rel="noreferrer"
                                target="_blank"
                              >
                                ↗ {link.name}
                              </a>
                            ))}
                          </div>
                        )}
                        <div className="p-material-card__footer">
                          <span>
                            {(notes[material.id] ?? []).length} 篇笔记
                          </span>
                          <div>
                            <Button
                              onClick={() => openMaterialDialog(material)}
                            >
                              编辑教材
                            </Button>
                            <Button onClick={() => startNote(material.id)}>
                              写笔记
                            </Button>
                          </div>
                        </div>
                        {(notes[material.id] ?? []).length > 0 && (
                          <div className="p-note-list">
                            {(notes[material.id] ?? []).map((note) => (
                              <button
                                className="p-note-row"
                                key={note.id}
                                onClick={() => startNote(material.id, note)}
                                type="button"
                              >
                                <span>MD</span>
                                <strong>{note.title}</strong>
                                <small>编辑</small>
                              </button>
                            ))}
                          </div>
                        )}
                      </article>
                    ))}
                  </div>
                ) : (
                  <EmptyState
                    action={
                      <Button
                        onClick={() => openMaterialDialog()}
                        variant="primary"
                      >
                        添加教材
                      </Button>
                    }
                    icon="↗"
                    message="书籍、视频和网络文章都会以链接形式保存，内容不被复制进系统。"
                    title="给这个任务放上第一份教材"
                  />
                )}
              </>
            ) : (
              <EmptyState
                action={
                  <Button onClick={openNewTask} variant="primary">
                    新建学习任务
                  </Button>
                }
                message="任务是这个系统的主体。每个任务拥有自己的学习材料、笔记与打卡记录。"
                title="选择任务，进入它的教材和笔记。"
              />
            )}
          </section>
        </section>
      )}
      {noteMaterialId && (
        <section className="p-note-studio">
          <div className="p-note-studio__heading">
            <div>
              <p className="p-eyebrow">学习笔记 · 保存后自动打卡</p>
              <h2>{editingNoteId ? '继续打磨这页笔记' : '记下刚刚想通的事'}</h2>
              <p>
                支持 GitHub Flavored
                Markdown：表格、任务清单、代码块、引用、图片与链接。
              </p>
            </div>
            <Button onClick={() => setNoteMaterialId(undefined)} type="button">
              收起编辑器
            </Button>
          </div>
          <form onSubmit={saveNote}>
            <label htmlFor="note-title">笔记标题</label>
            <input
              id="note-title"
              maxLength={200}
              onChange={(event) =>
                setNoteForm({ ...noteForm, title: event.target.value })
              }
              placeholder="给这页笔记一个标题"
              required
              value={noteForm.title}
            />
            <div className="p-note-editor">
              <Suspense
                fallback={
                  <div className="c-editor-loading">
                    正在载入 Markdown 编辑器…
                  </div>
                }
              >
                <MarkdownEditor
                  onChange={(content) =>
                    setNoteForm((current) => ({ ...current, content }))
                  }
                  value={noteForm.content}
                />
              </Suspense>
            </div>
            <div className="c-form-actions">
              <Button type="submit" variant="primary">
                保存笔记并打卡
              </Button>
              {editingNoteId && (
                <Button
                  onClick={() => {
                    const note = Object.values(notes)
                      .flat()
                      .find((item) => item.id === editingNoteId)
                    if (note) setConfirmTarget({ kind: 'note', note })
                  }}
                  type="button"
                  variant="danger"
                >
                  删除笔记
                </Button>
              )}
            </div>
          </form>
        </section>
      )}
      {showTaskDialog && (
        <TaskDialog
          editing={Boolean(editingTaskId)}
          form={taskForm}
          onChange={setTaskForm}
          onClose={() => setShowTaskDialog(false)}
          onSubmit={saveTask}
        />
      )}
      {showMaterialDialog && (
        <MaterialDialog
          editing={Boolean(editingMaterial)}
          links={pendingLinks}
          linkName={linkName}
          linkURL={linkURL}
          materialTitle={materialTitle}
          materialType={materialType}
          onAddLink={addLink}
          onClose={() => setShowMaterialDialog(false)}
          onLinkNameChange={setLinkName}
          onLinkURLChange={setLinkURL}
          onLinksChange={setPendingLinks}
          onSubmit={saveMaterial}
          onTitleChange={setMaterialTitle}
          onTypeChange={setMaterialType}
          taskTitle={selectedTask?.title ?? ''}
        />
      )}
      {confirmTarget && (
        <ConfirmDialog
          actionLabel="删除"
          description={confirmDescription(confirmTarget)}
          onCancel={() => setConfirmTarget(undefined)}
          onConfirm={() => void confirmDelete()}
          title="确认删除？"
        />
      )}
    </div>
  )
}

function TaskDialog({
  editing,
  form,
  onChange,
  onClose,
  onSubmit,
}: {
  editing: boolean
  form: TaskInput
  onChange: (form: TaskInput) => void
  onClose: () => void
  onSubmit: (event: FormEvent<HTMLFormElement>) => void
}) {
  return (
    <Modal onClose={onClose} title={editing ? '管理学习任务' : '新建学习任务'}>
      <form onSubmit={onSubmit}>
        <label>
          任务名称
          <input
            autoFocus
            maxLength={200}
            onChange={(event) =>
              onChange({ ...form, title: event.target.value })
            }
            placeholder="例如：精读《设计数据密集型应用》"
            required
            value={form.title}
          />
        </label>
        <label>
          目标说明
          <textarea
            onChange={(event) =>
              onChange({ ...form, description: event.target.value })
            }
            placeholder="写下你想学会什么，或如何判断完成。"
            rows={4}
            value={form.description}
          />
        </label>
        <label>
          当前状态
          <select
            onChange={(event) =>
              onChange({ ...form, status: event.target.value as TaskStatus })
            }
            value={form.status}
          >
            <option value="in_progress">进行中</option>
            <option value="completed">已完成</option>
          </select>
        </label>
        <div className="c-form-actions">
          <Button type="submit" variant="primary">
            {editing ? '保存更改' : '创建任务'}
          </Button>
          <Button onClick={onClose} type="button">
            取消
          </Button>
        </div>
      </form>
    </Modal>
  )
}
function MaterialDialog({
  editing,
  links,
  linkName,
  linkURL,
  materialTitle,
  materialType,
  onAddLink,
  onClose,
  onLinkNameChange,
  onLinkURLChange,
  onLinksChange,
  onSubmit,
  onTitleChange,
  onTypeChange,
  taskTitle,
}: {
  editing: boolean
  links: Array<{ name: string; url: string }>
  linkName: string
  linkURL: string
  materialTitle: string
  materialType: MaterialType
  onAddLink: () => void
  onClose: () => void
  onLinkNameChange: (value: string) => void
  onLinkURLChange: (value: string) => void
  onLinksChange: (links: Array<{ name: string; url: string }>) => void
  onSubmit: (event: FormEvent<HTMLFormElement>) => void
  onTitleChange: (value: string) => void
  onTypeChange: (type: MaterialType) => void
  taskTitle: string
}) {
  return (
    <Modal
      onClose={onClose}
      title={`${editing ? '编辑教材' : '添加教材'} · ${taskTitle}`}
    >
      <form onSubmit={onSubmit}>
        <label>
          教材名称
          <input
            autoFocus
            onChange={(event) => onTitleChange(event.target.value)}
            placeholder="教材、课程或文章名称"
            required
            value={materialTitle}
          />
        </label>
        <label>
          教材类型
          <select
            onChange={(event) =>
              onTypeChange(event.target.value as MaterialType)
            }
            value={materialType}
          >
            {Object.entries(MATERIAL_LABEL).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </label>
        <div className="p-link-adder">
          <input
            onChange={(event) => onLinkNameChange(event.target.value)}
            placeholder="链接名称（例如：课程主页）"
            value={linkName}
          />
          <input
            onChange={(event) => onLinkURLChange(event.target.value)}
            placeholder="https://..."
            type="url"
            value={linkURL}
          />
          <Button onClick={onAddLink} type="button">
            添加链接
          </Button>
        </div>
        {links.length > 0 && (
          <div className="p-pending-links">
            {links.map((link, index) => (
              <button
                key={`${link.name}-${index}`}
                onClick={() =>
                  onLinksChange(
                    links.filter((_, linkIndex) => linkIndex !== index),
                  )
                }
                type="button"
              >
                {link.name} ×
              </button>
            ))}
          </div>
        )}
        <div className="c-form-actions">
          <Button type="submit" variant="primary">
            保存教材
          </Button>
          <Button onClick={onClose} type="button">
            取消
          </Button>
        </div>
      </form>
    </Modal>
  )
}
function WorkspaceSkeleton() {
  return (
    <section aria-label="正在加载任务" className="p-tasks__layout">
      <aside className="c-skeleton c-skeleton--sidebar" />
      <div className="c-skeleton c-skeleton--large" />
    </section>
  )
}
function MaterialsSkeleton() {
  return (
    <div className="p-material-grid">
      <div className="c-skeleton c-skeleton--card" />
      <div className="c-skeleton c-skeleton--card" />
    </div>
  )
}
function confirmDescription(target: ConfirmTarget) {
  if (target.kind === 'task')
    return `将删除「${target.task.title}」及其全部教材和笔记，此操作无法撤销。`
  if (target.kind === 'material')
    return `将删除教材「${target.material.title}」及其全部笔记，此操作无法撤销。`
  return `将删除笔记「${target.note.title}」，此操作无法撤销。`
}
function messageOf(error: unknown) {
  return error instanceof Error ? error.message : '发生未知错误，请稍后重试。'
}
