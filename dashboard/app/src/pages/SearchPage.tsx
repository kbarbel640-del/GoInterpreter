import { useState, useMemo, useEffect } from 'react'
import { Search, MessageSquare, GitBranch, Brain, Zap, X } from 'lucide-react'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import { search } from '@/lib/api'
import { sessions, turns, decisions as mockDecisions, learnings as mockLearnings, macros as mockMacros } from '@/lib/mockData'
import type { SearchResult as APISearchResult } from '@/lib/api'

type SearchTab = 'all' | 'sessions' | 'turns' | 'decisions' | 'learnings' | 'macros'

const tabs: { key: SearchTab; label: string; icon: typeof MessageSquare }[] = [
  { key: 'all', label: 'All', icon: Search },
  { key: 'sessions', label: 'Sessions', icon: MessageSquare },
  { key: 'turns', label: 'Turns', icon: MessageSquare },
  { key: 'decisions', label: 'Decisions', icon: GitBranch },
  { key: 'learnings', label: 'Learnings', icon: Brain },
  { key: 'macros', label: 'Macros', icon: Zap },
]

function highlight(text: string, query: string) {
  if (!query.trim()) return text
  const parts = text.split(new RegExp(`(${query.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')})`, 'gi'))
  return parts.map((part, i) =>
    part.toLowerCase() === query.toLowerCase() ? (
      <mark key={i} className="rounded bg-gAccent-cyan/20 text-gAccent-cyan px-0.5">{part}</mark>
    ) : (
      part
    )
  )
}

export default function SearchPage() {
  const [query, setQuery] = useState('')
  const [activeTab, setActiveTab] = useState<SearchTab>('all')
  const [apiResults, setApiResults] = useState<APISearchResult[]>([])
  const [apiLoading, setApiLoading] = useState(false)

  useEffect(() => {
    let cancelled = false
    const q = query.trim()
    if (!q) {
      setApiResults([])
      return
    }

    setApiLoading(true)
    search(q)
      .then((data) => {
        if (!cancelled) setApiResults(data.results)
      })
      .catch((err) => console.error('Search failed:', err))
      .finally(() => { if (!cancelled) setApiLoading(false) })

    return () => { cancelled = true }
  }, [query])

  const results = useMemo(() => {
    const q = query.toLowerCase().trim()
    if (!q) return null

    const matchedSessions = sessions.filter(
      (s) =>
        s.title.toLowerCase().includes(q) ||
        s.provider.toLowerCase().includes(q) ||
        s.project.toLowerCase().includes(q)
    )

    const matchedTurns = turns.filter((t) => t.content.toLowerCase().includes(q))

    const matchedDecisions = apiResults
      .filter((r) => r.type === 'decision')
      .map((r) => ({
        id: r.id,
        type: 'tool',
        reasoning: r.title || r.content,
        outcome: 'success' as const,
        timestamp: r.createdAt,
      }))

    const matchedLearnings = apiResults
      .filter((r) => r.type === 'learning')
      .map((r) => ({
        id: r.id,
        category: 'pattern',
        description: r.title || r.content,
        context: '',
        weight: Math.abs(r.score) || 1,
        validated: true,
      }))

    const matchedMacros = apiResults
      .filter((r) => r.type === 'macro')
      .map((r) => ({
        id: r.id,
        name: r.title,
        description: r.content,
        commands: [] as string[],
      }))

    return {
      matchedSessions,
      matchedTurns,
      matchedDecisions: matchedDecisions.length ? matchedDecisions : mockDecisions.filter(
        (d) =>
          d.reasoning.toLowerCase().includes(q) ||
          (d.toolUsed && d.toolUsed.toLowerCase().includes(q))
      ),
      matchedLearnings: matchedLearnings.length ? matchedLearnings : mockLearnings.filter(
        (l) =>
          l.description.toLowerCase().includes(q) ||
          l.context.toLowerCase().includes(q)
      ),
      matchedMacros: matchedMacros.length ? matchedMacros : mockMacros.filter(
        (m) =>
          m.name.toLowerCase().includes(q) ||
          m.description.toLowerCase().includes(q) ||
          m.commands.some((c) => c.toLowerCase().includes(q))
      ),
    }
  }, [query, apiResults])

  const totalCount = results
    ? results.matchedSessions.length +
      results.matchedTurns.length +
      results.matchedDecisions.length +
      results.matchedLearnings.length +
      results.matchedMacros.length
    : 0

  const showTab = (tab: SearchTab) => activeTab === 'all' || activeTab === tab

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold text-gText-primary">Search</h1>
        <p className="text-sm text-gText-muted mt-1">Search across sessions, turns, decisions, learnings, and macros</p>
      </div>

      <div className="relative">
        <Search size={16} className="absolute left-3 top-1/2 -translate-y-1/2 text-gText-muted" />
        <Input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search anything..."
          className="border-gBorder bg-gBg-surface pl-10 text-gText-primary placeholder:text-gText-muted"
        />
        {query && (
          <button
            onClick={() => setQuery('')}
            className="absolute right-3 top-1/2 -translate-y-1/2 text-gText-muted hover:text-gText-primary"
          >
            <X size={14} />
          </button>
        )}
      </div>

      {results && (
        <div className="flex items-center gap-1">
          <span className="text-xs text-gText-muted">{totalCount} results</span>
          {apiLoading && <span className="text-xs text-gText-muted ml-2">(searching...)</span>}
        </div>
      )}

      {/* Tab Filters */}
      <div className="flex items-center gap-2">
        {tabs.map((tab) => {
          const Icon = tab.icon
          return (
            <button
              key={tab.key}
              onClick={() => setActiveTab(tab.key)}
              className={`flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition-colors ${
                activeTab === tab.key
                  ? 'bg-gAccent-cyan/15 text-gAccent-cyan'
                  : 'text-gText-muted hover:bg-gBg-elevated hover:text-gText-secondary'
              }`}
            >
              <Icon size={12} />
              {tab.label}
              {results && tab.key !== 'all' && (
                <span className="ml-0.5 text-[10px] text-gText-muted">
                  {results[`matched${tab.key.charAt(0).toUpperCase() + tab.key.slice(1)}` as keyof typeof results].length}
                </span>
              )}
            </button>
          )
        })}
      </div>

      {!results && (
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-12 text-center">
          <Search size={32} className="mx-auto text-gText-muted mb-3" />
          <p className="text-sm text-gText-muted">Type to search across all your data</p>
        </div>
      )}

      {results && totalCount === 0 && (
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-8 text-center">
          <p className="text-sm text-gText-muted">No results found for &quot;{query}&quot;</p>
        </div>
      )}

      {results && (
        <div className="space-y-4">
          {/* Sessions */}
          {showTab('sessions') && results.matchedSessions.length > 0 && (
            <div>
              <h3 className="text-xs font-semibold text-gText-muted uppercase tracking-wide mb-2">Sessions</h3>
              <div className="space-y-2">
                {results.matchedSessions.map((s) => (
                  <div key={s.id} className="rounded-lg border border-gBorder bg-gBg-surface p-4">
                    <div className="flex items-center gap-2">
                      <span className={`h-2 w-2 rounded-full ${s.status === 'active' ? 'bg-gAccent-green' : s.status === 'error' ? 'bg-gAccent-red' : 'bg-gAccent-blue'}`} />
                      <span className="text-sm font-medium text-gText-primary">{highlight(s.title, query)}</span>
                      <Badge variant="outline" className="text-[10px] border-gBorder text-gText-muted">{s.provider}</Badge>
                    </div>
                    <p className="mt-1 text-xs text-gText-muted">{s.project} · {s.turns} turns · ${s.cost.toFixed(2)}</p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Turns */}
          {showTab('turns') && results.matchedTurns.length > 0 && (
            <div>
              <h3 className="text-xs font-semibold text-gText-muted uppercase tracking-wide mb-2">Turns</h3>
              <div className="space-y-2">
                {results.matchedTurns.map((t) => (
                  <div key={t.id} className="rounded-lg border border-gBorder bg-gBg-surface p-4">
                    <Badge variant="outline" className={`text-[10px] border-gBorder capitalize ${
                      t.type === 'input' ? 'text-gAccent-cyan' : t.type === 'output' ? 'text-gAccent-green' : t.type === 'error' ? 'text-gAccent-red' : 'text-gText-muted'
                    }`}>
                      {t.type}
                    </Badge>
                    <p className="mt-2 text-xs text-gText-primary leading-relaxed">{highlight(t.content, query)}</p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Decisions */}
          {showTab('decisions') && results.matchedDecisions.length > 0 && (
            <div>
              <h3 className="text-xs font-semibold text-gText-muted uppercase tracking-wide mb-2">Decisions</h3>
              <div className="space-y-2">
                {results.matchedDecisions.map((d) => (
                  <div key={d.id} className="rounded-lg border border-gBorder bg-gBg-surface p-4">
                    <div className="flex items-center gap-2">
                      <Badge variant="outline" className="text-[10px] border-gBorder text-gAccent-cyan capitalize">{d.type}</Badge>
                      <Badge variant="outline" className={`text-[10px] capitalize ${
                        d.outcome === 'success' ? 'border-gAccent-green/30 text-gAccent-green' : d.outcome === 'failure' ? 'border-gAccent-red/30 text-gAccent-red' : 'border-gAccent-amber/30 text-gAccent-amber'
                      }`}>
                        {d.outcome}
                      </Badge>
                    </div>
                    <p className="mt-2 text-xs text-gText-primary leading-relaxed">{highlight(d.reasoning, query)}</p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Learnings */}
          {showTab('learnings') && results.matchedLearnings.length > 0 && (
            <div>
              <h3 className="text-xs font-semibold text-gText-muted uppercase tracking-wide mb-2">Learnings</h3>
              <div className="space-y-2">
                {results.matchedLearnings.map((l) => (
                  <div key={l.id} className="rounded-lg border border-gBorder bg-gBg-surface p-4">
                    <div className="flex items-center gap-2">
                      <Badge variant="outline" className="text-[10px] border-gBorder text-gAccent-amber capitalize">{l.category}</Badge>
                      <span className="text-[10px] text-gText-muted">weight: {l.weight.toFixed(1)}</span>
                    </div>
                    <p className="mt-2 text-xs text-gText-primary leading-relaxed">{highlight(l.description, query)}</p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Macros */}
          {showTab('macros') && results.matchedMacros.length > 0 && (
            <div>
              <h3 className="text-xs font-semibold text-gText-muted uppercase tracking-wide mb-2">Macros</h3>
              <div className="space-y-2">
                {results.matchedMacros.map((m) => (
                  <div key={m.id} className="rounded-lg border border-gBorder bg-gBg-surface p-4">
                    <span className="text-sm font-medium text-gText-primary">{highlight(m.name, query)}</span>
                    <p className="text-xs text-gText-muted mt-1">{highlight(m.description, query)}</p>
                    {'commands' in m && m.commands && m.commands.some((c) => c.toLowerCase().includes(query.toLowerCase())) && (
                      <div className="mt-2 space-y-1">
                        {m.commands.filter((c) => c.toLowerCase().includes(query.toLowerCase())).map((c, i) => (
                          <code key={i} className="block rounded bg-gBg-elevated px-2 py-1 text-[10px] text-gText-secondary font-mono">
                            $ {highlight(c, query)}
                          </code>
                        ))}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
