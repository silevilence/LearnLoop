import { Link, NavLink, Outlet, useLocation } from 'react-router-dom'
import { Icon } from './ui/Icon'
import { StudyTimerLink } from './study/StudyTimerLink'
import { runLink, useElapsed, usePendingPractices } from './practice/useTodos'
export function AppShell() {
  const state = usePendingPractices()
  const active = state.todos.find(
    (todo) => todo.instance.timerStatus === 'running',
  )
  const elapsed = useElapsed(active?.instance)
  const { pathname, key } = useLocation()
  return (
    <div className="app-shell">
      <header className="c-top-nav">
        <div className="c-top-nav__inner">
          <NavLink aria-label="返回看板" className="c-wordmark" to="/">
            <svg width="36" height="36" viewBox="0 0 36 36" aria-hidden="true">
              <rect
                width="36"
                height="36"
                rx="11"
                fill="var(--color-primary)"
              />
              <path
                d="M7 10q7 0 10 4v14q-4-4-10-4zm22 0q-7 0-10 4v14q4-4 10-4z"
                fill="white"
              />
              <circle cx="18" cy="8" r="3" fill="#ffd47a" />
            </svg>
            LearnLoop
          </NavLink>
          <nav className="c-primary-nav" aria-label="主导航">
            <NavLink end to="/">
              <Icon name="dashboard" />
              看板
            </NavLink>
            <NavLink
              className={({ isActive }) =>
                isActive || pathname.startsWith('/practices/') ? 'active' : ''
              }
              to="/tasks"
            >
              <Icon name="tasks" />
              任务
            </NavLink>
            <NavLink to="/settings">
              <Icon name="settings" />
              设置
            </NavLink>
          </nav>
          <StudyTimerLink key={key} />
          {active && (
            <Link to={runLink(active)} className="c-timer-link">
              <Icon name="clock" />
              <span>{active.practice.title}</span>
              {elapsed} · 返回练习
            </Link>
          )}
        </div>
      </header>
      <main className="app-shell__content">
        <Outlet context={state} />
      </main>
    </div>
  )
}
