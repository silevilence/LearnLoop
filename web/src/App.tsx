import { HashRouter, Navigate, Route, Routes } from 'react-router-dom'
import { ToastProvider } from './components/ui/Toast'
import { AppShell } from './components/AppShell'
import { DashboardPage } from './pages/dashboard/DashboardPage'
import { SettingsPage } from './pages/settings/SettingsPage'
import { TasksPage } from './pages/tasks/TasksPage'
import { PracticePage } from './pages/practice/PracticePage'
import { PracticeSessionPage } from './pages/session/PracticeSessionPage'

export function App() {
  return (
    <HashRouter>
      <ToastProvider>
        <Routes>
          <Route path="/practice/:id/run" element={<PracticeSessionPage />} />
          <Route element={<AppShell />}>
            <Route path="/" element={<DashboardPage />} />
            <Route path="/tasks" element={<TasksPage />} />
            <Route path="/tasks/:taskId" element={<TasksPage />} />
            <Route path="/settings" element={<SettingsPage />} />
            <Route path="/practices/:id" element={<PracticePage />} />
            <Route path="*" element={<Navigate replace to="/" />} />
          </Route>
        </Routes>
      </ToastProvider>
    </HashRouter>
  )
}
