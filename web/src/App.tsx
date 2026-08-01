import { FormEvent, lazy, ReactNode, Suspense, useEffect, useRef, useState } from 'react'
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
} from './api/learning'

const EMPTY_TASK: TaskInput = { title: '', description: '', status: 'in_progress' }
const EMPTY_NOTE: NoteInput = { title: '', content: '' }
const MATERIAL_LABEL: Record<MaterialType, string> = { book: '书籍', video: '视频', article: '文章' }
const MarkdownEditor = lazy(async () => {
  const module = await import('./components/MarkdownEditor')
  return { default: module.MarkdownEditor }
})

export function App() {
  const [tasks, setTasks] = useState<StudyTask[]>([])
  const [selectedTaskId, setSelectedTaskId] = useState<string>()
  const [materials, setMaterials] = useState<Material[]>([])
  const [notes, setNotes] = useState<Record<string, StudyNote[]>>({})
  const [selectedCheckIns, setSelectedCheckIns] = useState<Set<string>>(new Set())
  const [taskForm, setTaskForm] = useState<TaskInput>(EMPTY_TASK)
  const [editingTaskId, setEditingTaskId] = useState<string>()
  const [showTaskDialog, setShowTaskDialog] = useState(false)
  const [showMaterialDialog, setShowMaterialDialog] = useState(false)
  const [editingMaterial, setEditingMaterial] = useState<Material>()
  const [materialTitle, setMaterialTitle] = useState('')
  const [materialType, setMaterialType] = useState<MaterialType>('book')
  const [pendingLinks, setPendingLinks] = useState<Array<{ name: string; url: string }>>([])
  const [linkName, setLinkName] = useState('')
  const [linkURL, setLinkURL] = useState('')
  const [noteMaterialId, setNoteMaterialId] = useState<string>()
  const [noteForm, setNoteForm] = useState<NoteInput>(EMPTY_NOTE)
  const [editingNoteId, setEditingNoteId] = useState<string>()
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string>()
  const workspaceRequest = useRef(0)

  const selectedTask = tasks.find((task) => task.id === selectedTaskId)
  const checkedCount = tasks.filter((task) => task.checkedInToday).length
  const selectedForCheckIn = selectedCheckIns.size ? [...selectedCheckIns] : selectedTaskId ? [selectedTaskId] : []

  useEffect(() => {
    void refreshTasks()
  }, [])

  useEffect(() => {
    if (!selectedTaskId) {
      workspaceRequest.current += 1
      setMaterials([])
      setNotes({})
      return
    }
    void loadTaskWorkspace(selectedTaskId)
  }, [selectedTaskId])

  async function refreshTasks(preferredTaskId?: string) {
    try {
      setLoading(true)
      const loadedTasks = await learningApi.listTasks()
      setTasks(loadedTasks)
      setSelectedTaskId((current) => {
        if (preferredTaskId) return preferredTaskId
        return loadedTasks.some((task) => task.id === current) ? current : loadedTasks[0]?.id
      })
      return loadedTasks
    } catch (caught) {
      setError(messageOf(caught))
      return undefined
    } finally {
      setLoading(false)
    }
  }

  async function loadTaskWorkspace(taskId: string) {
    const requestID = ++workspaceRequest.current
    try {
      setError(undefined)
      const loadedMaterials = await learningApi.listMaterials(taskId)
      if (requestID !== workspaceRequest.current) return
      setMaterials(loadedMaterials)
      const notesByMaterial = await Promise.all(
        loadedMaterials.map(async (material) => [material.id, await learningApi.listNotes(material.id)] as const),
      )
      if (requestID !== workspaceRequest.current) return
      setNotes(Object.fromEntries(notesByMaterial))
    } catch (caught) {
      setError(messageOf(caught))
    }
  }

  function openNewTask() {
    setEditingTaskId(undefined)
    setTaskForm(EMPTY_TASK)
    setShowTaskDialog(true)
  }

  function openTaskEditor(task: StudyTask) {
    setEditingTaskId(task.id)
    setTaskForm({ title: task.title, description: task.description, status: task.status })
    setShowTaskDialog(true)
  }

  async function saveTask(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    try {
      const task = editingTaskId
        ? await learningApi.updateTask(editingTaskId, taskForm)
        : await learningApi.createTask(taskForm)
      await refreshTasks(task.id)
      setShowTaskDialog(false)
      setTaskForm(EMPTY_TASK)
      setEditingTaskId(undefined)
    } catch (caught) {
      setError(messageOf(caught))
    }
  }

  async function removeTask(task: StudyTask) {
    if (!window.confirm(`删除「${task.title}」及其全部教材和笔记？`)) return
    try {
      await learningApi.deleteTask(task.id)
      await refreshTasks()
    } catch (caught) {
      setError(messageOf(caught))
    }
  }

  async function checkIn() {
    if (!selectedForCheckIn.length) return
    try {
      await learningApi.checkIn(selectedForCheckIn)
      setSelectedCheckIns(new Set())
      await refreshTasks()
    } catch (caught) {
      setError(messageOf(caught))
    }
  }

  function openMaterialDialog(material?: Material) {
    if (!selectedTask) {
      setError('请先选择一个学习任务，再添加教材。')
      return
    }
    setEditingMaterial(material)
    setMaterialTitle(material?.title ?? '')
    setMaterialType(material?.type ?? 'book')
    setPendingLinks(material?.links.map((link) => ({ name: link.name, url: link.url })) ?? [])
    setLinkName('')
    setLinkURL('')
    setShowMaterialDialog(true)
  }

  async function saveMaterial(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!selectedTask) {
      setError('教材需要归属到一个学习任务。')
      return
    }
    const input: MaterialInput = { title: materialTitle, type: materialType, links: pendingLinks }
    try {
      if (editingMaterial) await learningApi.updateMaterial(editingMaterial.id, input)
      else await learningApi.createMaterial(selectedTask.id, input)
      setShowMaterialDialog(false)
      setEditingMaterial(undefined)
      await loadTaskWorkspace(selectedTask.id)
    } catch (caught) {
      setError(messageOf(caught))
    }
  }

  function addLink() {
    if (!linkName.trim() || !linkURL.trim()) return
    setPendingLinks((links) => [...links, { name: linkName.trim(), url: linkURL.trim() }])
    setLinkName('')
    setLinkURL('')
  }

  async function removeMaterial(material: Material) {
    if (!window.confirm(`删除教材「${material.title}」及其笔记？`)) return
    try {
      await learningApi.deleteMaterial(material.id)
      if (selectedTask) await loadTaskWorkspace(selectedTask.id)
    } catch (caught) {
      setError(messageOf(caught))
    }
  }

  function startNote(materialId: string, note?: StudyNote) {
    setNoteMaterialId(materialId)
    setEditingNoteId(note?.id)
    setNoteForm(note ? { title: note.title, content: note.content } : EMPTY_NOTE)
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
      if (selectedTask) await loadTaskWorkspace(selectedTask.id)
      await refreshTasks()
    } catch (caught) {
      setError(messageOf(caught))
    }
  }

  async function removeNote(note: StudyNote) {
    if (!window.confirm(`删除笔记「${note.title}」？`)) return
    try {
      await learningApi.deleteNote(note.id)
      if (selectedTask) await loadTaskWorkspace(selectedTask.id)
      setNoteMaterialId(undefined)
      setEditingNoteId(undefined)
    } catch (caught) {
      setError(messageOf(caught))
    }
  }

  return (
    <main className="learn-shell">
      <header className="masthead">
        <div><p className="wordmark">LEARN<span>LOOP</span></p><h1>学习，不该淹没在管理里。</h1></div>
        <div className="header-actions"><div className="day-stamp"><span>今日打卡</span><strong>{checkedCount}<small> / {tasks.length}</small></strong></div><button className="primary-button" onClick={openNewTask}>+ 新建学习任务</button></div>
      </header>

      {error && <div className="notice" role="alert">{error}<button onClick={() => setError(undefined)}>关闭</button></div>}

      <section className="learning-layout">
        <aside className="task-sidebar" aria-label="学习任务">
          <div className="sidebar-heading"><div><p>学习任务</p><span>{tasks.filter((task) => task.status === 'in_progress').length} 个正在进行</span></div><button className="icon-button" title="新建学习任务" onClick={openNewTask}>+</button></div>
          <div className="task-list">
            {tasks.map((task) => <article key={task.id} className={`task-row ${task.id === selectedTaskId ? 'is-selected' : ''}`}>
              <label className="task-check" title="选择后可与其他任务一起打卡"><input type="checkbox" checked={selectedCheckIns.has(task.id)} onChange={() => setSelectedCheckIns((current) => {
                const next = new Set(current)
                if (next.has(task.id)) next.delete(task.id)
                else next.add(task.id)
                return next
              })} /></label>
              <button className="task-row-main" onClick={() => setSelectedTaskId(task.id)}><span className={`status-dot ${task.status}`}></span><strong>{task.title}</strong><small>{task.status === 'completed' ? '已完成' : task.checkedInToday ? '今日已打卡' : '等待开始'}</small></button>
              {task.checkedInToday && <span className="done-mark">✓</span>}
            </article>)}
            {!loading && !tasks.length && <div className="sidebar-empty"><p>还没有学习任务。</p><button className="secondary-button" onClick={openNewTask}>建立第一个任务</button></div>}
          </div>
          <button className="check-in-button" disabled={!selectedForCheckIn.length} onClick={() => void checkIn()}>● 为 {selectedForCheckIn.length || '—'} 个任务打卡</button>
        </aside>

        <section className="task-content">
          {selectedTask ? <>
            <header className="task-hero"><div><span className={`status-badge ${selectedTask.status}`}>{selectedTask.status === 'completed' ? '已完成' : '进行中'}</span><h2>{selectedTask.title}</h2><p>{selectedTask.description || '还没有目标说明。点击“管理任务”补充这一阶段的学习目标。'}</p></div><div className="hero-actions"><button className="secondary-button" onClick={() => openTaskEditor(selectedTask)}>管理任务</button><button className="danger-button" onClick={() => void removeTask(selectedTask)}>删除任务</button></div></header>

            <div className="content-heading"><div><p className="section-label">这个任务的学习资料</p><h2>教材与笔记</h2></div><button className="primary-button" onClick={() => openMaterialDialog()}>+ 添加教材</button></div>
            {materials.length ? <div className="material-grid">{materials.map((material) => <article className="material-card" key={material.id}>
              <div className="material-card-top"><span className="type-label">{MATERIAL_LABEL[material.type]}</span><button className="delete-icon" aria-label={`删除 ${material.title}`} onClick={() => void removeMaterial(material)}>×</button></div>
              <h3>{material.title}</h3>
              {material.links.length > 0 && <div className="resource-links">{material.links.map((link) => <a key={link.id} href={link.url} target="_blank" rel="noreferrer">↗ {link.name}</a>)}</div>}
              <div className="material-card-footer"><span>{(notes[material.id] ?? []).length} 篇笔记</span><div className="material-actions"><button className="secondary-button" onClick={() => openMaterialDialog(material)}>编辑教材</button><button className="secondary-button" onClick={() => startNote(material.id)}>写笔记</button></div></div>
              {(notes[material.id] ?? []).length > 0 && <div className="note-list">{(notes[material.id] ?? []).map((note) => <button className="note-row" key={note.id} onClick={() => startNote(material.id, note)}><span>MD</span><strong>{note.title}</strong><small>编辑</small></button>)}</div>}
            </article>)}</div> : <div className="empty-materials"><div>↗</div><h3>给这个任务放上第一份教材</h3><p>书籍、视频和网络文章都会以链接形式保存，内容不被复制进系统。</p><button className="primary-button" onClick={() => openMaterialDialog()}>添加教材</button></div>}
          </> : <div className="task-blank"><p className="section-label">从一个清晰的目标开始</p><h2>选择任务，进入它的教材和笔记。</h2><p>任务是这个系统的主体。每个任务拥有自己的学习材料、笔记与打卡记录。</p><button className="primary-button" onClick={openNewTask}>新建学习任务</button></div>}
        </section>
      </section>

      {noteMaterialId && <section className="note-studio"><div className="studio-heading"><div><p className="section-label">学习笔记 · 保存后自动打卡</p><h2>{editingNoteId ? '继续打磨这页笔记' : '记下刚刚想通的事'}</h2><p className="editor-hint">支持 GitHub Flavored Markdown：表格、任务清单、代码块、引用、图片与链接；右上角可切换预览或全屏。</p></div><button className="secondary-button" onClick={() => setNoteMaterialId(undefined)}>收起编辑器</button></div><form onSubmit={saveNote}><input className="note-title" required maxLength={200} value={noteForm.title} onChange={(event) => setNoteForm({ ...noteForm, title: event.target.value })} placeholder="给这页笔记一个标题" /><div className="note-editor"><Suspense fallback={<div className="editor-loading">正在载入 Markdown 编辑器…</div>}><MarkdownEditor value={noteForm.content} onChange={(content) => setNoteForm((current) => ({ ...current, content }))} /></Suspense></div><div className="form-actions"><button className="primary-button" type="submit">保存笔记并打卡</button>{editingNoteId && <button type="button" className="danger-button" onClick={() => { const note = Object.values(notes).flat().find((item) => item.id === editingNoteId); if (note) void removeNote(note) }}>删除笔记</button>}</div></form></section>}

      {showTaskDialog && <Modal title={editingTaskId ? '管理学习任务' : '新建学习任务'} onClose={() => setShowTaskDialog(false)}><form onSubmit={saveTask}><label>任务名称<input required maxLength={200} autoFocus value={taskForm.title} onChange={(event) => setTaskForm({ ...taskForm, title: event.target.value })} placeholder="例如：精读《设计数据密集型应用》" /></label><label>目标说明<textarea value={taskForm.description} onChange={(event) => setTaskForm({ ...taskForm, description: event.target.value })} placeholder="写下你想学会什么，或如何判断完成。" rows={4} /></label><label>当前状态<select value={taskForm.status} onChange={(event) => setTaskForm({ ...taskForm, status: event.target.value as TaskStatus })}><option value="in_progress">进行中</option><option value="completed">已完成</option></select></label><div className="form-actions"><button className="primary-button" type="submit">{editingTaskId ? '保存更改' : '创建任务'}</button><button className="secondary-button" type="button" onClick={() => setShowTaskDialog(false)}>取消</button></div></form></Modal>}

      {showMaterialDialog && <Modal title={`${editingMaterial ? '编辑教材' : '添加教材'} · ${selectedTask?.title ?? ''}`} onClose={() => setShowMaterialDialog(false)}><form onSubmit={saveMaterial}><label>教材名称<input required autoFocus value={materialTitle} onChange={(event) => setMaterialTitle(event.target.value)} placeholder="教材、课程或文章名称" /></label><label>教材类型<select value={materialType} onChange={(event) => setMaterialType(event.target.value as MaterialType)}>{Object.entries(MATERIAL_LABEL).map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select></label><div className="link-adder"><input value={linkName} onChange={(event) => setLinkName(event.target.value)} placeholder="链接名称（例如：课程主页）" /><input type="url" value={linkURL} onChange={(event) => setLinkURL(event.target.value)} placeholder="https://..." /><button className="secondary-button" type="button" onClick={addLink}>添加链接</button></div>{pendingLinks.length > 0 && <div className="pending-links">{pendingLinks.map((link, index) => <button type="button" key={`${link.name}-${index}`} onClick={() => setPendingLinks((links) => links.filter((_, linkIndex) => linkIndex !== index))}>{link.name} ×</button>)}</div>}<div className="form-actions"><button className="primary-button" type="submit">保存教材</button><button className="secondary-button" type="button" onClick={() => setShowMaterialDialog(false)}>取消</button></div></form></Modal>}
    </main>
  )
}

function Modal({ children, onClose, title }: { children: ReactNode; onClose: () => void; title: string }) {
  return <div className="modal-backdrop" role="presentation" onMouseDown={onClose}><section className="modal" role="dialog" aria-modal="true" aria-label={title} onMouseDown={(event) => event.stopPropagation()}><header><h2>{title}</h2><button className="icon-button" aria-label="关闭" onClick={onClose}>×</button></header>{children}</section></div>
}

function messageOf(error: unknown) {
  return error instanceof Error ? error.message : '发生未知错误，请稍后重试'
}
