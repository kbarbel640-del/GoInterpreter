import { MessageSquare, Clock, Hash } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import type { Session } from '@/types'

const statusConfig: Record<string, { color: string; bg: string }> = {
  active: { color: 'text-gAccent-green', bg: 'bg-gAccent-green/10' },
  completed: { color: 'text-gAccent-blue', bg: 'bg-gAccent-blue/10' },
  error: { color: 'text-gAccent-red', bg: 'bg-gAccent-red/10' },
  paused: { color: 'text-gAccent-amber', bg: 'bg-gAccent-amber/10' },
}

interface SessionRowProps {
  session: Session
  onClick: (session: Session) => void
  isSelected?: boolean
}

export default function SessionRow({ session, onClick, isSelected = false }: SessionRowProps) {
  const status = statusConfig[session.status] || statusConfig.paused

  return (
    <button
      onClick={() => onClick(session)}
      className={`w-full text-left rounded-xl border p-4 transition-all ${
        isSelected
          ? 'border-gAccent-cyan bg-gAccent-cyan/5'
          : 'border-gBorder bg-gBg-surface hover:border-gBorder/80 hover:bg-gBg-elevated'
      }`}
    >
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3 min-w-0">
          <div className="rounded-lg bg-gBg-elevated p-2 text-gText-secondary flex-shrink-0">
            <MessageSquare size={16} />
          </div>
          <div className="min-w-0">
            <h3 className="text-sm font-medium text-gText-primary truncate">{session.title}</h3>
            <div className="flex items-center gap-2 mt-0.5">
              <span className="text-[11px] text-gAccent-cyan">{session.provider}</span>
              <span className="text-[11px] text-gText-muted">/</span>
              <span className="text-[11px] text-gText-muted">{session.project}</span>
            </div>
          </div>
        </div>
        <div className={`rounded-md px-2 py-0.5 text-[11px] font-medium ${status.color} ${status.bg} flex-shrink-0`}>
          {session.status}
        </div>
      </div>

      <div className="mt-3 flex items-center gap-4">
        <span className="flex items-center gap-1 text-[11px] text-gText-muted">
          <Hash size={10} />
          {session.turns} turns
        </span>
        <span className="flex items-center gap-1 text-[11px] text-gText-muted">
          <Clock size={10} />
          {new Date(session.startedAt).toLocaleDateString()}
        </span>
        <Badge variant="outline" className="text-[10px] border-gBorder text-gText-muted">
          {(session.tokensTotal / 1000).toFixed(1)}k tokens
        </Badge>
        <span className="text-[11px] text-gText-muted">
          ${session.cost.toFixed(2)}
        </span>
      </div>
    </button>
  )
}
