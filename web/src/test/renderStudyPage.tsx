import { render } from '@testing-library/react'
import { MemoryRouter, Routes, Route } from 'react-router-dom'
import { ToastProvider } from '../components/ui/Toast'
import { studyApi } from '../api/study'
import type { Study } from '../types/study'
import { StudyPage } from '../pages/study/StudyPage'

export function renderStudyPage(initial: Study, query = '') {
  const load = vi.spyOn(studyApi, 'load').mockResolvedValue(initial)
  const save = vi.spyOn(studyApi, 'save').mockResolvedValue(initial)
  return {
    load,
    save,
    ...renderStudyRoute('/tasks/' + initial.taskId + '/study' + query),
  }
}

export function renderStudyRoute(path = '/tasks/t/study') {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <ToastProvider>
        <Routes>
          <Route path="/tasks/:taskId/study" element={<StudyPage />} />
        </Routes>
      </ToastProvider>
    </MemoryRouter>,
  )
}
