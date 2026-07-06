import { useState } from 'react'
import { Check, X, TrendingUp, Lightbulb, Wrench, Code2, Workflow } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import type { Learning } from '@/types'

const categoryConfig: Record<string, { icon: typeof Lightbulb; label: string; color: string }> = {
  pattern: { icon: Lightbulb, label: 'Pattern', color: 'text-gAccent-amber bg-gAccent-amber/10' },
  preference: { icon: TrendingUp, label: 'Preference', color: 'text-gAccent-blue bg-gAccent-blue/10' },
  tool: { icon: Wrench, label: 'Tool', color: 'text-gAccent-cyan bg-gAccent-cyan/10' },
  code: { icon: Code2, label: 'Code', color: 'text-gAccent-green bg-gAccent-green/10' },
  workflow: { icon: Workflow, label: 'Workflow', color: 'text-gAccent-red bg-gAccent-red/10' },
}

function weightBarColor(weight: number): string {
  if (weight >= 2.5) return 'bg-gAccent-green'
  if (weight >= 1.5) return 'bg-gAccent-amber'
  return 'bg-gAccent-red'
}

interface LearningCardProps {
  learning: Learning
}

export default function LearningCard({ learning }: LearningCardProps) {
  const [weight, setWeight] = useState(learning.weight)
  const [validated, setValidated] = useState(learning.validated)
  const catInfo = categoryConfig[learning.category] || categoryConfig.pattern
  const CatIcon = catInfo.icon

  const handleValidate = () => {
    setValidated(true)
    setWeight((w) => Math.min(w + 0.5, 5.0))
  }

  const handleInvalidate = () => {
    setValidated(false)
    setWeight((w) => Math.max(w - 0.3, 0.1))
  }

  const maxWeight = 5.0
  const barWidth = `${(weight / maxWeight) * 100}%`

  return (
    <div className="rounded-xl border border-gBorder bg-gBg-surface p-5 transition-all hover:border-gBorder/80">
      <div className="flex items-start justify-between gap-3">
        <div className="flex items-center gap-2">
          <div className={`rounded-md p-1.5 ${catInfo.color}`}>
            <CatIcon size={14} />
          </div>
          <span className={`rounded-md px-2 py-0.5 text-[11px] font-medium ${catInfo.color}`}>
            {catInfo.label}
          </span>
          <Badge variant="outline" className="text-[11px] border-gBorder text-gText-muted">
            {learning.context}
          </Badge>
        </div>
        <div className="flex items-center gap-1">
          <button
            onClick={handleValidate}
            className={`rounded p-1 transition-colors ${validated ? 'bg-gAccent-green/20 text-gAccent-green' : 'text-gText-muted hover:text-gAccent-green'}`}
            title="Validate (+0.5)"
          >
            <Check size={14} />
          </button>
          <button
            onClick={handleInvalidate}
            className={`rounded p-1 transition-colors ${!validated ? 'bg-gAccent-red/20 text-gAccent-red' : 'text-gText-muted hover:text-gAccent-red'}`}
            title="Invalidate (-0.3)"
          >
            <X size={14} />
          </button>
        </div>
      </div>

      <p className="mt-3 text-sm leading-relaxed text-gText-primary">{learning.description}</p>

      <div className="mt-4">
        <div className="flex items-center justify-between mb-1.5">
          <span className="text-[11px] text-gText-muted">Weight</span>
          <span className="text-[11px] font-medium text-gText-primary">{weight.toFixed(1)}</span>
        </div>
        <div className="h-1.5 w-full rounded-full bg-gBg-elevated">
          <div
            className={`h-full rounded-full transition-all duration-300 ${weightBarColor(weight)}`}
            style={{ width: barWidth }}
          />
        </div>
      </div>

      <div className="mt-3 flex items-center gap-4">
        <span className="text-[11px] text-gText-muted">
          Applied: <span className="text-gText-secondary">{learning.timesApplied}x</span>
        </span>
        <span className="text-[11px] text-gText-muted">
          Status: <span className={validated ? 'text-gAccent-green' : 'text-gAccent-red'}>{validated ? 'Validated' : 'Unvalidated'}</span>
        </span>
      </div>
    </div>
  )
}
