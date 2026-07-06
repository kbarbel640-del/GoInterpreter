import { useEffect, useState } from 'react'
import { Brain, Filter } from 'lucide-react'
import LearningCard from '@/components/LearningCard'
import { getLearnings } from '@/lib/api'
import { learnings as mockLearnings } from '@/lib/mockData'
import type { Learning } from '@/types'

const categoryFilters = ['all', 'pattern', 'preference', 'tool', 'code', 'workflow'] as const

export default function LearningsPage() {
  const [filter, setFilter] = useState<string>('all')
  const [learnings, setLearnings] = useState<Learning[]>(mockLearnings)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    getLearnings()
      .then((data) => {
        if (!cancelled && data.learnings.length > 0) {
          setLearnings(data.learnings)
        }
      })
      .catch((err) => console.error('Failed to load learnings:', err))
      .finally(() => { if (!cancelled) setLoading(false) })
    return () => { cancelled = true }
  }, [])

  const filtered = filter === 'all' ? learnings : learnings.filter((l) => l.category === filter)

  const totalWeight = learnings.reduce((s, l) => s + l.weight, 0)
  const avgWeight = learnings.length > 0 ? totalWeight / learnings.length : 0
  const validatedCount = learnings.filter((l) => l.validated).length

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center text-sm text-gText-muted">
        Loading learnings...
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold text-gText-primary">Learnings</h1>
        <p className="text-sm text-gText-muted mt-1">Manage what the interpreter has learned about your preferences</p>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-4 text-center">
          <p className="text-lg font-semibold text-gText-primary">{learnings.length}</p>
          <p className="text-[11px] text-gText-muted">Total</p>
        </div>
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-4 text-center">
          <p className="text-lg font-semibold text-gAccent-green">{validatedCount}</p>
          <p className="text-[11px] text-gText-muted">Validated</p>
        </div>
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-4 text-center">
          <p className="text-lg font-semibold text-gAccent-amber">{learnings.length - validatedCount}</p>
          <p className="text-[11px] text-gText-muted">Unvalidated</p>
        </div>
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-4 text-center">
          <p className="text-lg font-semibold text-gAccent-cyan">{avgWeight.toFixed(1)}</p>
          <p className="text-[11px] text-gText-muted">Avg Weight</p>
        </div>
      </div>

      {/* Filters */}
      <div className="flex items-center gap-2">
        <Filter size={14} className="text-gText-muted" />
        {categoryFilters.map((c) => (
          <button
            key={c}
            onClick={() => setFilter(c)}
            className={`rounded-lg px-3 py-1.5 text-xs font-medium capitalize transition-colors ${
              filter === c
                ? 'bg-gAccent-cyan/15 text-gAccent-cyan'
                : 'text-gText-muted hover:bg-gBg-elevated hover:text-gText-secondary'
            }`}
          >
            {c}
          </button>
        ))}
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        {filtered.map((learning) => (
          <LearningCard key={learning.id} learning={learning} />
        ))}
      </div>

      {filtered.length === 0 && (
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-8 text-center">
          <Brain size={24} className="mx-auto text-gText-muted mb-2" />
          <p className="text-sm text-gText-muted">No learnings match the selected filter</p>
        </div>
      )}
    </div>
  )
}
