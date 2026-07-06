import { useLocation, useNavigate } from 'react-router'
import {
  LayoutDashboard,
  Cpu,
  MessageSquare,
  GitBranch,
  Brain,
  Zap,
  Search,
  Settings,
} from 'lucide-react'

const navItems = [
  { path: '/', icon: LayoutDashboard, label: 'Dashboard' },
  { path: '/providers', icon: Cpu, label: 'Providers' },
  { path: '/sessions', icon: MessageSquare, label: 'Sessions' },
  { path: '/decisions', icon: GitBranch, label: 'Decisions' },
  { path: '/learnings', icon: Brain, label: 'Learnings' },
  { path: '/macros', icon: Zap, label: 'Macros' },
  { path: '/search', icon: Search, label: 'Search' },
  { path: '/settings', icon: Settings, label: 'Settings' },
]

export default function Sidebar() {
  const location = useLocation()
  const navigate = useNavigate()

  return (
    <aside className="flex h-full w-[260px] flex-shrink-0 flex-col border-r border-gBorder bg-gBg-surface">
      <div className="flex items-center gap-3 px-5 py-5">
        <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-gAccent-cyan">
          <span className="text-sm font-bold text-gBg-primary">GI</span>
        </div>
        <div>
          <h1 className="text-sm font-semibold text-gText-primary">GoInterpreter</h1>
          <p className="text-[11px] text-gText-muted">Admin Dashboard</p>
        </div>
      </div>

      <nav className="flex flex-1 flex-col gap-1 px-3 py-2">
        {navItems.map((item) => {
          const isActive = location.pathname === item.path
          const Icon = item.icon
          return (
            <button
              key={item.path}
              onClick={() => navigate(item.path)}
              className={`flex items-center gap-3 rounded-lg px-3 py-2.5 text-left text-sm transition-all duration-150 ${
                isActive
                  ? 'border-l-2 border-gAccent-cyan bg-gBg-elevated text-gText-primary'
                  : 'border-l-2 border-transparent text-gText-secondary hover:bg-gBg-elevated hover:text-gText-primary'
              }`}
            >
              <Icon size={18} className={isActive ? 'text-gAccent-cyan' : ''} />
              <span>{item.label}</span>
            </button>
          )
        })}
      </nav>

      <div className="border-t border-gBorder px-5 py-4">
        <div className="flex items-center gap-3">
          <div className="h-8 w-8 rounded-full bg-gAccent-green/20 flex items-center justify-center">
            <span className="text-xs font-medium text-gAccent-green">A</span>
          </div>
          <div>
            <p className="text-sm font-medium text-gText-primary">Admin</p>
            <p className="text-[11px] text-gText-muted">Online</p>
          </div>
        </div>
      </div>
    </aside>
  )
}
