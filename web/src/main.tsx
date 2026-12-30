import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from './App'
import './styles/tokens.css'
import './styles/base.css'
import './styles/components.css'
import './styles/pages/dashboard.css'
import './styles/pages/settings.css'
import './styles/pages/tasks.css'
import './styles/pages/practice.css'
import './styles/pages/study.css'

const root = document.getElementById('root')

if (!root) {
  throw new Error('未找到应用挂载节点')
}

createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
