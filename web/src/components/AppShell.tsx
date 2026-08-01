import { NavLink, Outlet } from 'react-router-dom'
import { ToastViewport } from './ui/Toast'

export function AppShell() {
  return (
    <div className="app-shell">
      <header className="c-top-nav">
        <NavLink aria-label="返回看板" className="c-wordmark" to="/">
          LEARN<span>LOOP</span>
        </NavLink>
        <nav aria-label="主导航" className="c-primary-nav">
          <NavLink end to="/">
            看板
          </NavLink>
          <NavLink to="/tasks">任务</NavLink>
          <NavLink to="/settings">设置</NavLink>
        </nav>
      </header>
      <main className="app-shell__content">
        <Outlet />
      </main>
      <ToastViewport />
    </div>
  )
}
