import type { LucideIcon } from 'lucide-react'

interface StatCardProps {
  title: string
  value: string | number
  change?: string
  changeType?: 'positive' | 'negative' | 'neutral'
  icon: LucideIcon
  iconColor?: string
}

export default function StatCard({ title, value, change, changeType = 'neutral', icon: Icon, iconColor = 'text-gAccent-cyan' }: StatCardProps) {
  const changeColor = {
    positive: 'text-gAccent-green',
    negative: 'text-gAccent-red',
    neutral: 'text-gText-muted',
  }[changeType]

  return (
    <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
      <div className="flex items-start justify-between">
        <div>
          <p className="text-xs font-medium uppercase tracking-wide text-gText-muted">{title}</p>
          <p className="mt-2 text-2xl font-semibold text-gText-primary">{value}</p>
          {change && (
            <p className={`mt-1 text-xs font-medium ${changeColor}`}>{change}</p>
          )}
        </div>
        <div className={`rounded-lg bg-gBg-elevated p-2.5 ${iconColor}`}>
          <Icon size={20} />
        </div>
      </div>
    </div>
  )
}
