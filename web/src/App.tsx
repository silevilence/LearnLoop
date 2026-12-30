import { useLayoutEffect } from 'react'
import {
  HashRouter,
  Navigate,
  Route,
  Routes,
  useLocation,
} from 'react-router-dom'
import { ToastProvider, ToastViewport } from './components/ui/Toast'
import { AppShell } from './components/AppShell'
import { DashboardPage } from './pages/dashboard/DashboardPage'
import { SettingsPage } from './pages/settings/SettingsPage'
import { TasksPage } from './pages/tasks/TasksPage'
import { StudyPage } from './pages/study/StudyPage'
import { PracticePage } from './pages/practice/PracticePage'
import { PracticeSessionPage } from './pages/session/PracticeSessionPage'

function RoutePosition() {
  const { pathname } = useLocation()
  useLayoutEffect(() => {
    if (!pathname.startsWith('/tasks/')) document.documentElement.scrollTop = 0
  }, [pathname])
  return null
}
export function App() {
  return (
    <HashRouter>
      <ToastProvider>
        <RoutePosition />
        <Routes>
          <Route path="/practice/:id/run" element={<PracticeSessionPage />} />
          <Route element={<AppShell />}>
            <Route path="/" element={<DashboardPage />} />
            <Route path="/tasks" element={<TasksPage />} />
            <Route path="/tasks/:taskId" element={<TasksPage />} />
            <Route path="/tasks/:taskId/study" element={<StudyPage />} />
            <Route path="/settings" element={<SettingsPage />} />
            <Route path="/practices/:id" element={<PracticePage />} />
            <Route path="*" element={<Navigate replace to="/" />} />
          </Route>
        </Routes>
        <ToastViewport />
      </ToastProvider>
    </HashRouter>
  )
}
