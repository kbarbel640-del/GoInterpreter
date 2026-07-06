import { useEffect, useState } from 'react'
import { MessageSquare, Clock, Hash, Filter, ArrowLeft } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import SessionRow from '@/components/SessionRow'
import { getSessions } from '@/lib/api'
import { sessions as mockSessions, turns as mockTurns } from '@/lib/mockData'
import type { Session, Turn } from '@/types'

const statusFilter = ['all', 'active', 'completed', 'error', 'paused'] as const

export default function SessionsPage() {
  const [filter, setFilter] = useState<string>('all')
  const [selectedSession, setSelectedSession] = useState<Session | null>(null)
  const [sessions, setSessions] = useState<Session[]>(mockSessions)
  const [turns] = useState<Turn[]>(mockTurns)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    getSessions()
      .then((data) => {
        if (!cancelled && data.sessions.length > 0) {
          setSessions(data.sessions)
        }
      })
      .catch((err) => console.error('Failed to load sessions:', err))
      .finally(() => { if (!cancelled) setLoading(false) })
    return () => { cancelled = true }
  }, [])

  const filtered = filter === 'all' ? sessions : sessions.filter((s) => s.status === filter)

  const sessionTurns = selectedSession
    ? turns.filter((t) => t.sessionId === selectedSession.id).sort((a, b) => new Date(a.timestamp).getTime() - new Date(b.timestamp).getTime())
    : []

  const turnTypeConfig: Record<string, { color: string; bg: string; label: string }> = {
    input: { color: 'text-gAccent-cyan', bg: 'bg-gAccent-cyan/10', label: 'User' },
    output: { color: 'text-gAccent-green', bg: 'bg-gAccent-green/10', label: 'AI' },
    error: { color: 'text-gAccent-red', bg: 'bg-gAccent-red/10', label: 'Error' },
    system: { color: 'text-gText-muted', bg: 'bg-gBg-elevated', label: 'System' },
  }

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center text-sm text-gText-muted">
        Loading sessions...
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold text-gText-primary">Sessions</h1>
        <p className="text-sm text-gText-muted mt-1">View and manage your interpreter sessions</p>
      </div>

      {!selectedSession ? (
        <>
          {/* Filters */}
          <div className="flex items-center gap-2">
            <Filter size={14} className="text-gText-muted" />
            {statusFilter.map((s) => (
              <button
                key={s}
                onClick={() => setFilter(s)}
                className={`rounded-lg px-3 py-1.5 text-xs font-medium capitalize transition-colors ${
                  filter === s
                    ? 'bg-gAccent-cyan/15 text-gAccent-cyan'
                    : 'text-gText-muted hover:bg-gBg-elevated hover:text-gText-secondary'
                }`}
              >
                {s}
              </button>
            ))}
          </div>

          <div className="space-y-3">
            {filtered.map((session) => (
              <SessionRow
                key={session.id}
                session={session}
                onClick={setSelectedSession}
              />
            ))}
            {filtered.length === 0 && (
              <div className="rounded-xl border border-gBorder bg-gBg-surface p-8 text-center">
                <MessageSquare size={24} className="mx-auto text-gText-muted mb-2" />
                <p className="text-sm text-gText-muted">No sessions found</p>
              </div>
            )}
          </div>
        </>
      ) : (
        <div className="space-y-4">
          <button
            onClick={() => setSelectedSession(null)}
            className="flex items-center gap-2 text-xs text-gAccent-cyan hover:underline"
          >
            <ArrowLeft size={14} />
            Back to sessions
          </button>

          <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
            <div className="flex items-center justify-between">
              <div>
                <h2 className="text-lg font-semibold text-gText-primary">{selectedSession.title}</h2>
                <div className="flex items-center gap-3 mt-1">
                  <span className="text-xs text-gAccent-cyan">{selectedSession.provider}</span>
                  <span className="text-xs text-gText-muted">{selectedSession.project}</span>
                </div>
              </div>
              <Badge
                variant="outline"
                className={`text-xs capitalize border-gBorder ${
                  selectedSession.status === 'active'
                    ? 'text-gAccent-green'
                    : selectedSession.status === 'error'
                      ? 'text-gAccent-red'
                      : selectedSession.status === 'completed'
                        ? 'text-gAccent-blue'
                        : 'text-gAccent-amber'
                }`}
              >
                {selectedSession.status}
              </Badge>
            </div>
            <div className="mt-4 flex items-center gap-4">
              <span className="flex items-center gap-1 text-xs text-gText-muted">
                <Hash size={12} />
                {selectedSession.turns} turns
              </span>
              <span className="flex items-center gap-1 text-xs text-gText-muted">
                <Clock size={12} />
                {new Date(selectedSession.startedAt).toLocaleString()}
              </span>
              <span className="text-xs text-gText-muted">${selectedSession.cost.toFixed(2)}</span>
            </div>
          </div>

          {/* Turn Timeline */}
          <div className="space-y-3">
            <h3 className="text-sm font-semibold text-gText-primary">Turn Timeline</h3>
            {sessionTurns.map((turn, idx) => {
              const config = turnTypeConfig[turn.type] || turnTypeConfig.output
              return (
                <div key={turn.id} className="flex gap-3">
                  <div className="flex flex-col items-center">
                    <div className={`rounded-full p-1.5 ${config.bg}`}>
                      <span className={`text-[10px] font-medium ${config.color}`}>{config.label}</span>
                    </div>
                    {idx < sessionTurns.length - 1 && (
                      <div className="mt-1 h-full w-px bg-gBorder" />
                    )}
                  </div>
                  <div className="flex-1 rounded-xl border border-gBorder bg-gBg-surface p-4 mb-3">
                    <p className="text-xs text-gText-primary leading-relaxed whitespace-pre-wrap">{turn.content}</p>
                    <div className="mt-2 flex items-center gap-3">
                      <span className="text-[10px] text-gText-muted">
                        {new Date(turn.timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })}
                      </span>
                      {((turn.tokensIn ?? 0) > 0 || (turn.tokensOut ?? 0) > 0) && (
                        <span className="text-[10px] text-gText-muted">
                          {(turn.tokensIn ?? 0) > 0 && `in: ${turn.tokensIn ?? 0}`}
                          {(turn.tokensIn ?? 0) > 0 && (turn.tokensOut ?? 0) > 0 && ' / '}
                          {(turn.tokensOut ?? 0) > 0 && `out: ${turn.tokensOut ?? 0}`}
                        </span>
                      )}
                    </div>
                  </div>
                </div>
              )
            })}
          </div>
        </div>
      )}
    </div>
  )
}
