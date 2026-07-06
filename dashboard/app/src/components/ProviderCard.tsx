import { useState } from 'react'
import { Eye, EyeOff, Activity, AlertCircle, CheckCircle, Clock } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { Provider } from '@/types'

const statusConfig: Record<string, { icon: typeof Activity; color: string; label: string }> = {
  active: { icon: CheckCircle, color: 'text-gAccent-green', label: 'Active' },
  inactive: { icon: Clock, color: 'text-gText-muted', label: 'Inactive' },
  error: { icon: AlertCircle, color: 'text-gAccent-red', label: 'Error' },
  limited: { icon: Clock, color: 'text-gAccent-amber', label: 'Limited' },
}

interface ProviderCardProps {
  provider: Provider
}

export default function ProviderCard({ provider }: ProviderCardProps) {
  const [showKey, setShowKey] = useState(false)
  const [selectedModel, setSelectedModel] = useState(provider.model)
  const status = statusConfig[provider.status] || statusConfig.inactive
  const StatusIcon = status.icon

  const quotaPercent = provider.quotaTotal > 0 ? (provider.quotaUsed / provider.quotaTotal) * 100 : 0
  const quotaColor = quotaPercent > 90 ? 'bg-gAccent-red' : quotaPercent > 70 ? 'bg-gAccent-amber' : 'bg-gAccent-green'

  return (
    <div className="rounded-xl border border-gBorder bg-gBg-surface p-5 transition-all hover:border-gBorder/80">
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <div className={`rounded-lg p-2 ${status.color} bg-gBg-elevated`}>
            <StatusIcon size={18} />
          </div>
          <div>
            <h3 className="text-sm font-semibold text-gText-primary">{provider.name}</h3>
            <div className="flex items-center gap-2 mt-0.5">
              <span className={`inline-block h-1.5 w-1.5 rounded-full ${provider.status === 'active' ? 'bg-gAccent-green' : provider.status === 'error' ? 'bg-gAccent-red' : provider.status === 'limited' ? 'bg-gAccent-amber' : 'bg-gText-muted'}`} />
              <span className={`text-[11px] ${status.color}`}>{status.label}</span>
            </div>
          </div>
        </div>
        {provider.responseTime > 0 && (
          <Badge variant="outline" className="text-[11px] border-gBorder text-gText-muted">
            {provider.responseTime}s
          </Badge>
        )}
      </div>

      <div className="mt-4 space-y-3">
        <div className="flex items-center justify-between">
          <span className="text-xs text-gText-muted">API Key</span>
          <button
            onClick={() => setShowKey(!showKey)}
            className="flex items-center gap-1 text-[11px] text-gAccent-cyan hover:text-gAccent-cyan/80 transition-colors"
          >
            {showKey ? <EyeOff size={12} /> : <Eye size={12} />}
            {showKey ? 'Hide' : 'Show'}
          </button>
        </div>
        <div className="rounded-md bg-gBg-elevated px-3 py-2">
          <code className="text-xs text-gText-secondary font-mono break-all">
            {showKey ? provider.apiKey : '••••••••••••••••••••••••'}
          </code>
        </div>

        <div>
          <span className="text-xs text-gText-muted">Model</span>
          <Select value={selectedModel} onValueChange={setSelectedModel}>
            <SelectTrigger className="mt-1 h-8 bg-gBg-elevated border-gBorder text-xs text-gText-primary">
              <SelectValue />
            </SelectTrigger>
            <SelectContent className="bg-gBg-elevated border-gBorder">
              {provider.availableModels.filter((m) => m.trim() !== '').map((m) => (
                <SelectItem key={m} value={m} className="text-xs text-gText-primary focus:bg-gBg-surface focus:text-gText-primary">
                  {m}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        {provider.quotaTotal > 0 && (
          <div>
            <div className="flex items-center justify-between mb-1">
              <span className="text-xs text-gText-muted">Quota</span>
              <span className="text-[11px] text-gText-secondary">{provider.quotaUsed} / {provider.quotaTotal}</span>
            </div>
            <div className="h-1.5 w-full rounded-full bg-gBg-elevated">
              <div className={`h-full rounded-full transition-all ${quotaColor}`} style={{ width: `${quotaPercent}%` }} />
            </div>
          </div>
        )}

        {provider.lastUsed && (
          <div className="flex items-center justify-between">
            <span className="text-xs text-gText-muted">Last Used</span>
            <span className="text-[11px] text-gText-secondary">
              {new Date(provider.lastUsed).toLocaleDateString()} {new Date(provider.lastUsed).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
            </span>
          </div>
        )}
      </div>
    </div>
  )
}
