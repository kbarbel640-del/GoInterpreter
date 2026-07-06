import { Play, Clock, Terminal, Edit3, Trash2 } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import type { Macro } from '@/types'

interface MacroCardProps {
  macro: Macro
  onEdit: (macro: Macro) => void
  onDelete: (id: string) => void
}

export default function MacroCard({ macro, onEdit, onDelete }: MacroCardProps) {
  return (
    <div className="rounded-xl border border-gBorder bg-gBg-surface p-5 transition-all hover:border-gBorder/80">
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <div className="rounded-lg bg-gAccent-cyan/10 p-2 text-gAccent-cyan">
            <Terminal size={18} />
          </div>
          <div>
            <h3 className="text-sm font-semibold text-gText-primary">{macro.name}</h3>
            <p className="text-[11px] text-gText-muted mt-0.5">{macro.description}</p>
          </div>
        </div>
        <div className="flex items-center gap-1">
          <button
            onClick={() => onEdit(macro)}
            className="rounded p-1.5 text-gText-muted hover:bg-gBg-elevated hover:text-gAccent-cyan transition-colors"
            title="Edit"
          >
            <Edit3 size={14} />
          </button>
          <button
            onClick={() => onDelete(macro.id)}
            className="rounded p-1.5 text-gText-muted hover:bg-gBg-elevated hover:text-gAccent-red transition-colors"
            title="Delete"
          >
            <Trash2 size={14} />
          </button>
        </div>
      </div>

      <div className="mt-4 space-y-1.5">
        {macro.commands.map((cmd, i) => (
          <div key={i} className="flex items-center gap-2 rounded-md bg-gBg-elevated px-3 py-2">
            <span className="text-[10px] text-gText-muted font-mono">$</span>
            <code className="text-xs text-gText-secondary font-mono break-all">{cmd}</code>
          </div>
        ))}
      </div>

      <div className="mt-4 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <Badge variant="outline" className="text-[11px] border-gBorder text-gText-muted">
            <Play size={10} className="mr-1" />
            {macro.usage} runs
          </Badge>
          <span className="flex items-center gap-1 text-[11px] text-gText-muted">
            <Clock size={10} />
            {new Date(macro.lastUsed).toLocaleDateString()}
          </span>
        </div>
      </div>
    </div>
  )
}
