import { useEffect, useState } from 'react'
import { GitBranch, Filter } from 'lucide-react'
import DecisionCard from '@/components/DecisionCard'
import { getDecisions } from '@/lib/api'
import { decisions as mockDecisions } from '@/lib/mockData'
import type { Decision } from '@/types'

const typeFilters = ['all', 'tool', 'code', 'refactor', 'fix', 'security', 'architecture'] as const
const outcomeFilters = ['all', 'success', 'failure', 'pending', 'partial'] as const

export default function DecisionsPage() {
  const [typeFilter, setTypeFilter] = useState<string>('all')
  const [outcomeFilter, setOutcomeFilter] = useState<string>('all')
  const [decisions, setDecisions] = useState<Decision[]>(mockDecisions)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    getDecisions()
      .then((data) => {
        if (!cancelled && data.decisions.length > 0) {
          setDecisions(data.decisions)
        }
      })
      .catch((err) => console.error('Failed to load decisions:', err))
      .finally(() => { if (!cancelled) setLoading(false) })
    return () => { cancelled = true }
  }, [])

  const filtered = decisions.filter((d) => {
    const typeMatch = typeFilter === 'all' || d.type === typeFilter
    const outcomeMatch = outcomeFilter === 'all' || d.outcome === outcomeFilter
    return typeMatch && outcomeMatch
  })

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center text-sm text-gText-muted">
        Loading decisions...
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold text-gText-primary">Decisions</h1>
        <p className="text-sm text-gText-muted mt-1">Review decisions made by the interpreter and provide feedback</p>
      </div>

      {/* Filters */}
      <div className="flex flex-wrap items-center gap-4">
        <div className="flex items-center gap-2">
          <Filter size={14} className="text-gText-muted" />
          <span className="text-xs text-gText-muted">Type:</span>
          {typeFilters.map((t) => (
            <button
              key={t}
              onClick={() => setTypeFilter(t)}
              className={`rounded-lg px-2.5 py-1 text-xs font-medium capitalize transition-colors ${
                typeFilter === t
                  ? 'bg-gAccent-cyan/15 text-gAccent-cyan'
                  : 'text-gText-muted hover:bg-gBg-elevated hover:text-gText-secondary'
              }`}
            >
              {t}
            </button>
          ))}
        </div>
        <div className="h-4 w-px bg-gBorder" />
        <div className="flex items-center gap-2">
          <span className="text-xs text-gText-muted">Outcome:</span>
          {outcomeFilters.map((o) => (
            <button
              key={o}
              onClick={() => setOutcomeFilter(o)}
              className={`rounded-lg px-2.5 py-1 text-xs font-medium capitalize transition-colors ${
                outcomeFilter === o
                  ? 'bg-gAccent-blue/15 text-gAccent-blue'
                  : 'text-gText-muted hover:bg-gBg-elevated hover:text-gText-secondary'
              }`}
            >
              {o}
            </button>
          ))}
        </div>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-4 text-center">
          <p className="text-lg font-semibold text-gText-primary">{decisions.length}</p>
          <p className="text-[11px] text-gText-muted">Total</p>
        </div>
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-4 text-center">
          <p className="text-lg font-semibold text-gAccent-green">{decisions.filter((d) => d.outcome === 'success').length}</p>
          <p className="text-[11px] text-gText-muted">Success</p>
        </div>
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-4 text-center">
          <p className="text-lg font-semibold text-gAccent-red">{decisions.filter((d) => d.outcome === 'failure').length}</p>
          <p className="text-[11px] text-gText-muted">Failed</p>
        </div>
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-4 text-center">
          <p className="text-lg font-semibold text-gAccent-amber">{decisions.filter((d) => d.feedback === 'good').length}</p>
          <p className="text-[11px] text-gText-muted">Good Feedback</p>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        {filtered.map((decision) => (
          <DecisionCard key={decision.id} decision={decision} />
        ))}
      </div>

      {filtered.length === 0 && (
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-8 text-center">
          <GitBranch size={24} className="mx-auto text-gText-muted mb-2" />
          <p className="text-sm text-gText-muted">No decisions match the selected filters</p>
        </div>
      )}
    </div>
  )
}
