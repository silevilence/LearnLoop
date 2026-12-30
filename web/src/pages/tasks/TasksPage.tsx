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
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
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
import { Icon } from '../../components/ui/Icon'
import { Button } from '../../components/ui/Button'
import { ConfirmDialog } from '../../components/ui/ConfirmDialog'
import { EmptyState } from '../../components/ui/EmptyState'
import { ErrorBanner } from '../../components/ui/ErrorBanner'
import { Modal } from '../../components/ui/Modal'
import { useToast } from '../../components/ui/useToast'
import { TaskPractices } from '../../components/practice/TaskPractices'
import { TaskTemplate } from './TaskTemplate'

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
  const [params] = useSearchParams()
  const [showTaskDialog, setShowTaskDialog] = useState(() => params.has('new'))
  const [busy, setBusy] = useState(false)
  const [discard, setDiscard] = useState(false)
  const [query, setQuery] = useState('')
  const [linkError, setLinkError] = useState('')
  const visibleTasks = tasks
    .filter((t) => t.title.toLowerCase().includes(query.trim().toLowerCase()))
    .sort(
      (a, b) =>
        Number(a.status === 'completed') - Number(b.status === 'completed'),
    )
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
        ? tasks
            .filter((t) => selectedCheckIns.has(t.id) && !t.checkedInToday)
            .map((t) => t.id)
        : selectedTask && !selectedTask.checkedInToday
          ? [selectedTask.id]
          : [],
    [selectedCheckIns, selectedTask, tasks],
  )

  const refreshTasks = useCallback(
    async (preferredTaskId?: string) => {
      try {
        if (!taskId && !preferredTaskId) setLoading(true)
        setError(undefined)
        const loadedTasks = await learningApi.listTasks()
        setTasks(loadedTasks)
        if (loadedTasks.length <= 4) setQuery('')
        setSelectedCheckIns(
          (previous) =>
            new Set(
              loadedTasks
                .filter((t) => previous.has(t.id) && !t.checkedInToday)
                .map((t) => t.id),
            ),
        )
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
      setMaterials([])
      setNotes({})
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
      if (requestId === workspaceRequest.current) setError(messageOf(caught))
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
      setBusy(true)
      const task = editingTaskId
        ? await learningApi.updateTask(editingTaskId, taskForm)
        : await learningApi.createTask(taskForm)
      setShowTaskDialog(false)
      setQuery('')
      if (!editingTaskId && taskForm.template === 'analyst') {
        navigate('/tasks/' + task.id + '/study')
        pushToast('已创建系统分析师备考任务', 'success')
        return
      }
      await refreshTasks(task.id)
      pushToast(editingTaskId ? '已保存任务更改' : '已创建学习任务', 'success')
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
    } finally {
      setBusy(false)
    }
  }
  async function checkIn() {
    if (!selectedForCheckIn.length) return
    try {
      setBusy(true)
      await learningApi.checkIn(selectedForCheckIn)
      setSelectedCheckIns(new Set())
      await refreshTasks(selectedTask?.id)
      pushToast('已完成今日打卡', 'success')
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
    } finally {
      setBusy(false)
    }
  }
  function openMaterialDialog(material?: Material) {
    if (!selectedTask) {
      pushToast('请先创建或选择一个学习任务。', 'error')
      return
    }
    setLinkError('')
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
    const link = readLink()
    if (link === false) return
    const input: MaterialInput = {
      title: materialTitle,
      type: materialType,
      links: link ? [...pendingLinks, link] : pendingLinks,
    }
    try {
      setBusy(true)
      if (editingMaterial)
        await learningApi.updateMaterial(editingMaterial.id, input)
      else await learningApi.createMaterial(selectedTask.id, input)
      setShowMaterialDialog(false)
      await loadTaskWorkspace(selectedTask.id)
      pushToast(editingMaterial ? '已更新教材' : '已添加教材', 'success')
    } catch (caught) {
      pushToast(messageOf(caught), 'error')
    } finally {
      setBusy(false)
    }
  }
  function readLink() {
    const name = linkName.trim(),
      url = linkURL.trim()
    if (!name && !url) return
    if (!name || !URL.canParse(url) || !/^https?:\/\//i.test(url)) {
      setLinkError('请填写链接名称和以 http:// 或 https:// 开头的完整网址。')
      return false
    }
    return { name, url }
  }
  function addLink() {
    const link = readLink()
    if (!link) {
      if (link === undefined) setLinkError('请先填写链接名称和网址。')
      return
    }
    setLinkError('')
    setPendingLinks((links) => [...links, link])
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
      setBusy(true)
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
    } finally {
      setBusy(false)
    }
  }
  async function confirmDelete() {
    if (!confirmTarget) return
    try {
      setBusy(true)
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
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="p-tasks">
      <header className="p-page-heading p-tasks__page-heading">
        <h1>学习任务</h1>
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
          {tasks.length > 0 && (
            <aside aria-label="学习任务" className="p-task-sidebar c-panel">
              <div className="p-task-sidebar__heading">
                <h2>任务列表</h2>
                <span className="c-tag">{tasks.length}</span>
              </div>
              {tasks.length > 4 && (
                <input
                  aria-label="搜索任务"
                  type="search"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="搜索任务"
                />
              )}
              <div className="p-task-list">
                {!visibleTasks.length && <p>没有匹配的任务</p>}
                {visibleTasks.map((task) => (
                  <article
                    className={`p-task-row ${task.id === selectedTask?.id ? 'is-selected' : ''}`}
                    key={task.id}
                  >
                    <label
                      className="p-task-check"
                      title="选择后可与其他任务一起打卡"
                    >
                      <input
                        aria-label={'选择打卡：' + task.title}
                        disabled={task.checkedInToday}
                        checked={
                          task.checkedInToday || selectedCheckIns.has(task.id)
                        }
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
                      aria-current={
                        task.id === selectedTask?.id ? 'true' : undefined
                      }
                      onClick={() => navigate(`/tasks/${task.id}`)}
                      type="button"
                    >
                      <strong>{task.title}</strong>
                      <small>
                        {task.status === 'completed'
                          ? '已完成'
                          : task.checkedInToday
                            ? '今日已打卡'
                            : '待打卡'}
                      </small>
                    </button>
                  </article>
                ))}
              </div>
              <small>勾选多个任务可以一起打卡</small>
              <Button
                disabled={!selectedForCheckIn.length}
                loading={busy}
                onClick={() => void checkIn()}
                variant="primary"
              >
                <Icon name="check" />
                {selectedCheckIns.size
                  ? '为 ' + selectedForCheckIn.length + ' 个任务打卡'
                  : selectedTask.checkedInToday
                    ? '今日已打卡'
                    : '为当前任务打卡'}
              </Button>
            </aside>
          )}
          <section className="p-task-content c-panel">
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
                    {selectedTask.description && (
                      <p>{selectedTask.description}</p>
                    )}
                  </div>
                  <div className="p-task-hero__actions">
                    <Button onClick={() => openTaskEditor(selectedTask)}>
                      <Icon name="pen" size={16} />
                      编辑任务
                    </Button>
                    <button
                      className="c-icon-button c-icon-button--danger"
                      aria-label="删除任务"
                      title="删除任务"
                      onClick={() =>
                        setConfirmTarget({ kind: 'task', task: selectedTask })
                      }
                    >
                      <Icon name="trash" />
                    </button>
                  </div>
                </header>
                {selectedTask.studyEnabled && (
                  <Link
                    className="c-button c-button--start"
                    to={'/tasks/' + selectedTask.id + '/study'}
                  >
                    <Icon name="book" size={16} /> 互动学习与错题复习
                  </Link>
                )}
                <TaskPractices key={selectedTask.id} taskId={selectedTask.id} />
                <div className="p-section-heading">
                  <h2>
                    <Icon name="book" size={20} />
                    教材与笔记
                  </h2>
                  <Button onClick={() => openMaterialDialog()}>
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
                            <Icon name="trash" size={16} />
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
                                <Icon name="note" size={16} />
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
                    icon={<Icon name="book" size={24} />}
                    message="添加书籍、视频或文章后，可以在教材下写笔记。"
                    title="还没有教材"
                  />
                )}
              </>
            ) : (
              <EmptyState
                message="点击右上角的新建学习任务，开始安排练习和整理教材。"
                title="还没有学习任务"
              />
            )}
          </section>
        </section>
      )}
      {noteMaterialId && (
        <Modal
          className="p-note-studio"
          title={
            (editingNoteId ? '编辑笔记' : '写笔记') +
            ' · ' +
            (materials.find((m) => m.id === noteMaterialId)?.title ?? '')
          }
          onClose={() => {
            const old =
              notes[noteMaterialId]?.find((n) => n.id === editingNoteId) ??
              EMPTY_NOTE
            if (
              old.title !== noteForm.title ||
              old.content !== noteForm.content
            )
              setDiscard(true)
            else setNoteMaterialId(undefined)
          }}
        >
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
              <Button loading={busy} type="submit" variant="primary">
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
        </Modal>
      )}
      {discard && (
        <ConfirmDialog
          title="放弃修改？"
          description="关闭后，这次没保存的笔记内容会丢失。"
          actionLabel="放弃修改"
          onCancel={() => setDiscard(false)}
          onConfirm={() => {
            setDiscard(false)
            setNoteMaterialId(undefined)
          }}
        />
      )}
      {showTaskDialog && (
        <TaskDialog
          busy={busy}
          editing={Boolean(editingTaskId)}
          form={taskForm}
          onChange={setTaskForm}
          onClose={() => setShowTaskDialog(false)}
          onSubmit={saveTask}
        />
      )}
      {showMaterialDialog && (
        <MaterialDialog
          linkError={linkError}
          busy={busy}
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
          loading={busy}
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
  busy,
  editing,
  form,
  onChange,
  onClose,
  onSubmit,
}: {
  editing: boolean
  busy: boolean
  form: TaskInput
  onChange: (form: TaskInput) => void
  onClose: () => void
  onSubmit: (event: FormEvent<HTMLFormElement>) => void
}) {
  return (
    <Modal onClose={onClose} title={editing ? '管理学习任务' : '新建学习任务'}>
      <form onSubmit={onSubmit}>
        {!editing && <TaskTemplate form={form} onChange={onChange} />}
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
          <Button loading={busy} type="submit" variant="primary">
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
  busy,
  linkError,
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
  busy: boolean
  linkError: string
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
        <p>教材链接（可选）</p>
        <div className="p-link-adder">
          <input
            onChange={(event) => onLinkNameChange(event.target.value)}
            aria-label="链接名称"
            placeholder="链接名称（例如：课程主页）"
            value={linkName}
          />
          <input
            onChange={(event) => onLinkURLChange(event.target.value)}
            aria-label="链接网址"
            placeholder="https://..."
            type="url"
            value={linkURL}
          />
          <Button onClick={onAddLink} type="button">
            添加链接
          </Button>
        </div>
        {linkError && (
          <p role="alert" className="c-field-error">
            {linkError}
          </p>
        )}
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
          <Button loading={busy} type="submit" variant="primary">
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
    return `将删除「${target.task.title}」及其练习、教材和笔记，以及课程进度、答卷和复习记录。此操作无法撤销。`
  if (target.kind === 'material')
    return `将删除教材「${target.material.title}」及其全部笔记，此操作无法撤销。`
  return `将删除笔记「${target.note.title}」，此操作无法撤销。`
}
function messageOf(error: unknown) {
  return error instanceof Error ? error.message : '发生未知错误，请稍后重试。'
}
