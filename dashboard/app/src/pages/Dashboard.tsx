import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router'
import {
  Activity,
  GitBranch,
  Brain,
  Cpu,
  ArrowRight,
  MessageSquare,
  TrendingUp,
  DollarSign,
} from 'lucide-react'
import StatCard from '@/components/StatCard'
import { Badge } from '@/components/ui/badge'
import { getStats, getDecisions, getLearnings, getProviders } from '@/lib/api'
import { decisions as mockDecisions, learnings as mockLearnings, providers as mockProviders } from '@/lib/mockData'
import type { Decision, Learning, Provider } from '@/types'

export default function Dashboard() {
  const navigate = useNavigate()
  const [stats, setStats] = useState({
    activeSessions: 0,
    totalSessions: 0,
    totalDecisions: 0,
    successDecisions: 0,
    totalLearnings: 0,
    validatedLearnings: 0,
    activeProviders: 0,
    totalProviders: 0,
    totalTurns: 0,
    totalTokens: 0,
    totalCost: 0,
  })
  const [decisions, setDecisions] = useState<Decision[]>(mockDecisions)
  const [learnings, setLearnings] = useState<Learning[]>(mockLearnings)
  const [providers, setProviders] = useState<Provider[]>(mockProviders)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false

    async function load() {
      try {
        const [statsData, decisionsData, learningsData, providersData] = await Promise.all([
          getStats(),
          getDecisions().then((r) => r.decisions).catch(() => [] as Decision[]),
          getLearnings().then((r) => r.learnings).catch(() => [] as Learning[]),
          getProviders().then((r) => r.providers).catch(() => [] as Provider[]),
        ])
        if (cancelled) return
        setStats(statsData)
        if (decisionsData.length) setDecisions(decisionsData)
        if (learningsData.length) setLearnings(learningsData)
        if (providersData.length) setProviders(providersData)
      } catch (e) {
        console.error('Dashboard load failed:', e)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }

    load()
    return () => { cancelled = true }
  }, [])

  const activeSessions = stats.activeSessions
  const totalDecisions = stats.totalDecisions || decisions.length
  const validatedLearnings = stats.validatedLearnings || learnings.filter((l) => l.validated).length
  const activeProviders = stats.activeProviders || providers.filter((p) => p.status === 'active').length
  const totalCost = stats.totalCost

  const recentDecisions = [...decisions].sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()).slice(0, 5)
  const topLearnings = [...learnings].sort((a, b) => b.weight - a.weight).slice(0, 4)
  const providerList = [...providers].sort((a, b) => {
    const order = { active: 0, limited: 1, error: 2, inactive: 3 }
    return order[a.status] - order[b.status]
  })

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center text-sm text-gText-muted">
        Loading dashboard...
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold text-gText-primary">Dashboard</h1>
        <p className="text-sm text-gText-muted mt-1">Overview of your GoInterpreter activity</p>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          title="Active Sessions"
          value={activeSessions}
          change={`${stats.totalSessions} total sessions`}
          changeType="neutral"
          icon={Activity}
          iconColor="text-gAccent-cyan"
        />
        <StatCard
          title="Decisions Made"
          value={totalDecisions}
          change={`${stats.successDecisions} successful`}
          changeType="positive"
          icon={GitBranch}
          iconColor="text-gAccent-blue"
        />
        <StatCard
          title="Learnings"
          value={validatedLearnings}
          change={`${stats.totalLearnings - stats.validatedLearnings} unvalidated`}
          changeType="neutral"
          icon={Brain}
          iconColor="text-gAccent-green"
        />
        <StatCard
          title="Active Providers"
          value={activeProviders}
          change={`${stats.totalProviders || providers.length} configured`}
          changeType="positive"
          icon={Cpu}
          iconColor="text-gAccent-amber"
        />
      </div>

      {/* Cost and Activity Row */}
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
          <div className="flex items-center gap-2">
            <DollarSign size={16} className="text-gAccent-green" />
            <span className="text-sm font-medium text-gText-primary">Total Cost</span>
          </div>
          <p className="mt-2 text-3xl font-semibold text-gText-primary">${totalCost.toFixed(2)}</p>
          <p className="mt-1 text-xs text-gText-muted">Across all sessions this month</p>
        </div>
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
          <div className="flex items-center gap-2">
            <MessageSquare size={16} className="text-gAccent-cyan" />
            <span className="text-sm font-medium text-gText-primary">Total Turns</span>
          </div>
          <p className="mt-2 text-3xl font-semibold text-gText-primary">{stats.totalTurns}</p>
          <p className="mt-1 text-xs text-gText-muted">{stats.totalTokens.toLocaleString()} tokens processed</p>
        </div>
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
          <div className="flex items-center gap-2">
            <TrendingUp size={16} className="text-gAccent-blue" />
            <span className="text-sm font-medium text-gText-primary">Avg. Success Rate</span>
          </div>
          <p className="mt-2 text-3xl font-semibold text-gText-primary">
            {totalDecisions > 0 ? Math.round((stats.successDecisions / totalDecisions) * 100) : 0}%
          </p>
          <p className="mt-1 text-xs text-gText-muted">Decision outcomes</p>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        {/* Recent Decisions */}
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-sm font-semibold text-gText-primary">Recent Decisions</h2>
            <button
              onClick={() => navigate('/decisions')}
              className="flex items-center gap-1 text-xs text-gAccent-cyan hover:underline"
            >
              View all <ArrowRight size={12} />
            </button>
          </div>
          <div className="space-y-3">
            {recentDecisions.map((d) => (
              <div key={d.id} className="flex items-start gap-3 rounded-lg bg-gBg-elevated p-3">
                <div className={`mt-0.5 h-2 w-2 rounded-full ${d.outcome === 'success' ? 'bg-gAccent-green' : d.outcome === 'failure' ? 'bg-gAccent-red' : 'bg-gAccent-amber'}`} />
                <div className="flex-1 min-w-0">
                  <p className="text-xs text-gText-primary leading-relaxed line-clamp-2">{d.reasoning}</p>
                  <div className="flex items-center gap-2 mt-1.5">
                    <Badge variant="outline" className="text-[10px] border-gBorder text-gText-muted capitalize">{d.type}</Badge>
                    <span className="text-[10px] text-gText-muted">{new Date(d.timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</span>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Top Learnings */}
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-sm font-semibold text-gText-primary">Top Learnings</h2>
            <button
              onClick={() => navigate('/learnings')}
              className="flex items-center gap-1 text-xs text-gAccent-cyan hover:underline"
            >
              View all <ArrowRight size={12} />
            </button>
          </div>
          <div className="space-y-3">
            {topLearnings.map((l) => (
              <div key={l.id} className="rounded-lg bg-gBg-elevated p-3">
                <p className="text-xs text-gText-primary leading-relaxed">{l.description}</p>
                <div className="flex items-center gap-3 mt-2">
                  <div className="flex-1 h-1 rounded-full bg-gBg-primary">
                    <div
                      className={`h-full rounded-full ${l.weight >= 2.5 ? 'bg-gAccent-green' : l.weight >= 1.5 ? 'bg-gAccent-amber' : 'bg-gAccent-red'}`}
                      style={{ width: `${(l.weight / 5) * 100}%` }}
                    />
                  </div>
                  <span className="text-[10px] text-gText-muted w-8 text-right">{l.weight.toFixed(1)}</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Provider Status */}
      <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-sm font-semibold text-gText-primary">Provider Status</h2>
          <button
            onClick={() => navigate('/providers')}
            className="flex items-center gap-1 text-xs text-gAccent-cyan hover:underline"
          >
            Manage <ArrowRight size={12} />
          </button>
        </div>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {providerList.map((p) => (
            <div key={p.id} className="flex items-center justify-between rounded-lg bg-gBg-elevated px-3 py-2.5">
              <div className="flex items-center gap-2">
                <span className={`h-2 w-2 rounded-full ${p.status === 'active' ? 'bg-gAccent-green' : p.status === 'error' ? 'bg-gAccent-red' : p.status === 'limited' ? 'bg-gAccent-amber' : 'bg-gText-muted'}`} />
                <span className="text-xs text-gText-primary">{p.name}</span>
              </div>
              <span className={`text-[10px] ${p.status === 'active' ? 'text-gAccent-green' : p.status === 'error' ? 'text-gAccent-red' : p.status === 'limited' ? 'text-gAccent-amber' : 'text-gText-muted'}`}>
                {p.status}
              </span>
            </div>
          ))}
        </div>
      </div>

      {/* Quick Actions */}
      <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
        <h2 className="text-sm font-semibold text-gText-primary mb-4">Quick Actions</h2>
        <div className="flex flex-wrap gap-3">
          <button
            onClick={() => navigate('/sessions')}
            className="flex items-center gap-2 rounded-lg bg-gAccent-cyan/10 px-4 py-2 text-xs font-medium text-gAccent-cyan hover:bg-gAccent-cyan/20 transition-colors"
          >
            <MessageSquare size={14} />
            New Session
          </button>
          <button
            onClick={() => navigate('/macros')}
            className="flex items-center gap-2 rounded-lg bg-gAccent-amber/10 px-4 py-2 text-xs font-medium text-gAccent-amber hover:bg-gAccent-amber/20 transition-colors"
          >
            <TrendingUp size={14} />
            Run Macro
          </button>
          <button
            onClick={() => navigate('/search')}
            className="flex items-center gap-2 rounded-lg bg-gAccent-blue/10 px-4 py-2 text-xs font-medium text-gAccent-blue hover:bg-gAccent-blue/20 transition-colors"
          >
            <Activity size={14} />
            Search History
          </button>
          <button
            onClick={() => navigate('/settings')}
            className="flex items-center gap-2 rounded-lg bg-gBg-elevated px-4 py-2 text-xs font-medium text-gText-secondary hover:text-gText-primary transition-colors"
          >
            <Cpu size={14} />
            Settings
          </button>
        </div>
      </div>
    </div>
  )
}
