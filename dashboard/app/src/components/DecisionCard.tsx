import { useState } from 'react'
import { ThumbsUp, ThumbsDown, GitBranch, Wrench, Code2, Shield, RefreshCw, Box } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { postDecisionFeedback } from '@/lib/api'
import type { Decision } from '@/types'

const typeConfig: Record<string, { icon: typeof Wrench; label: string; color: string }> = {
  tool: { icon: Wrench, label: 'Tool', color: 'text-gAccent-blue bg-gAccent-blue/10' },
  code: { icon: Code2, label: 'Code', color: 'text-gAccent-cyan bg-gAccent-cyan/10' },
  refactor: { icon: RefreshCw, label: 'Refactor', color: 'text-gAccent-amber bg-gAccent-amber/10' },
  fix: { icon: Box, label: 'Fix', color: 'text-gAccent-red bg-gAccent-red/10' },
  security: { icon: Shield, label: 'Security', color: 'text-gAccent-green bg-gAccent-green/10' },
  architecture: { icon: GitBranch, label: 'Architecture', color: 'text-gAccent-blue bg-gAccent-blue/10' },
}

const outcomeConfig: Record<string, string> = {
  success: 'bg-gAccent-green/15 text-gAccent-green border-gAccent-green/30',
  failure: 'bg-gAccent-red/15 text-gAccent-red border-gAccent-red/30',
  pending: 'bg-gAccent-amber/15 text-gAccent-amber border-gAccent-amber/30',
  partial: 'bg-gAccent-blue/15 text-gAccent-blue border-gAccent-blue/30',
}

interface DecisionCardProps {
  decision: Decision
}

export default function DecisionCard({ decision }: DecisionCardProps) {
  const [feedback, setFeedback] = useState(decision.feedback)
  const [submitting, setSubmitting] = useState(false)
  const typeInfo = typeConfig[decision.type] || typeConfig.code
  const TypeIcon = typeInfo.icon

  const handleFeedback = async (value: 'good' | 'bad') => {
    const next = feedback === value ? 'none' : value
    setFeedback(next as 'good' | 'bad' | 'none')
    if (next === 'none') return
    setSubmitting(true)
    try {
      await postDecisionFeedback(decision.id, next)
    } catch (err) {
      console.error('Failed to submit feedback:', err)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="rounded-xl border border-gBorder bg-gBg-surface p-5 transition-all hover:border-gBorder/80">
      <div className="flex items-start justify-between gap-3">
        <div className="flex items-center gap-2">
          <div className={`rounded-md p-1.5 ${typeInfo.color}`}>
            <TypeIcon size={14} />
          </div>
          <span className={`rounded-md px-2 py-0.5 text-[11px] font-medium ${typeInfo.color}`}>
            {typeInfo.label}
          </span>
          <Badge variant="outline" className={`text-[11px] ${outcomeConfig[decision.outcome]}`}>
            {decision.outcome}
          </Badge>
        </div>
        <div className="flex items-center gap-1">
          <button
            disabled={submitting}
            onClick={() => handleFeedback('good')}
            className={`rounded p-1 transition-colors ${feedback === 'good' ? 'bg-gAccent-green/20 text-gAccent-green' : 'text-gText-muted hover:text-gAccent-green'}`}
          >
            <ThumbsUp size={14} />
          </button>
          <button
            disabled={submitting}
            onClick={() => handleFeedback('bad')}
            className={`rounded p-1 transition-colors ${feedback === 'bad' ? 'bg-gAccent-red/20 text-gAccent-red' : 'text-gText-muted hover:text-gAccent-red'}`}
          >
            <ThumbsDown size={14} />
          </button>
        </div>
      </div>

      <p className="mt-3 text-sm leading-relaxed text-gText-primary">{decision.reasoning}</p>

      <div className="mt-3 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <span className="text-[11px] text-gText-muted">
            Confidence: <span className="text-gText-secondary">{Math.round(decision.confidence * 100)}%</span>
          </span>
          {decision.toolUsed && (
            <span className="text-[11px] text-gText-muted">
              Tool: <span className="text-gAccent-cyan">{decision.toolUsed}</span>
            </span>
          )}
        </div>
        <span className="text-[11px] text-gText-muted">
          {new Date(decision.timestamp).toLocaleTimeString()}
        </span>
      </div>
    </div>
  )
}
