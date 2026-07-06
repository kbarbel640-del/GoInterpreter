import { useEffect, useState } from 'react'
import { Cpu, Plus, RefreshCw } from 'lucide-react'
import ProviderCard from '@/components/ProviderCard'
import { getProviders, setActiveProvider } from '@/lib/api'
import { providers as mockProviders } from '@/lib/mockData'
import type { Provider } from '@/types'

export default function ProviderPage() {
  const [providers, setProviders] = useState<Provider[]>(mockProviders)
  const [activeProvider, setActiveProviderName] = useState('')
  const [activeModel, setActiveModel] = useState('')
  const [loading, setLoading] = useState(true)

  const loadProviders = async () => {
    try {
      const data = await getProviders()
      if (data.providers.length > 0) {
        setProviders(data.providers)
      }
      setActiveProviderName(data.activeProvider)
      setActiveModel(data.activeModel)
    } catch (err) {
      console.error('Failed to load providers:', err)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadProviders()
  }, [])

  const activate = async (provider: string, model: string) => {
    try {
      await setActiveProvider(provider, model)
      await loadProviders()
    } catch (err) {
      console.error('Failed to set active provider:', err)
    }
  }

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center text-sm text-gText-muted">
        Loading providers...
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold text-gText-primary">Providers</h1>
          <p className="text-sm text-gText-muted mt-1">Manage your AI model providers and API keys</p>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={loadProviders}
            className="flex items-center gap-2 rounded-lg border border-gBorder px-4 py-2 text-xs font-medium text-gText-secondary hover:bg-gBg-elevated transition-colors"
          >
            <RefreshCw size={14} />
            Refresh
          </button>
          <button className="flex items-center gap-2 rounded-lg bg-gAccent-cyan px-4 py-2 text-xs font-medium text-gBg-primary hover:bg-gAccent-cyan/90 transition-colors">
            <Plus size={14} />
            Add Provider
          </button>
        </div>
      </div>

      {activeProvider && (
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-4">
          <p className="text-xs text-gText-muted">
            Active: <span className="text-gAccent-cyan font-medium">{activeProvider}</span>
            {activeModel && <span className="text-gText-secondary"> · {activeModel}</span>}
          </p>
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
        {providers.map((provider) => (
          <div key={provider.id} className="relative group">
            <ProviderCard provider={provider} />
            {!provider.isActive && (
              <button
                onClick={() => activate(provider.name.toLowerCase(), provider.model)}
                className="absolute top-5 right-5 rounded-md bg-gAccent-cyan px-2 py-1 text-[10px] font-medium text-gBg-primary opacity-0 hover:bg-gAccent-cyan/90 group-hover:opacity-100 transition-opacity"
              >
                Activate
              </button>
            )}
          </div>
        ))}
      </div>

      <div className="rounded-xl border border-gBorder bg-gBg-surface p-5">
        <div className="flex items-center gap-2 mb-3">
          <Cpu size={16} className="text-gAccent-cyan" />
          <h2 className="text-sm font-semibold text-gText-primary">Provider Tips</h2>
        </div>
        <ul className="space-y-2 text-xs text-gText-secondary">
          <li className="flex items-start gap-2">
            <span className="mt-1 h-1 w-1 rounded-full bg-gAccent-cyan flex-shrink-0" />
            Groq and Cerebras offer the fastest response times for local inference
          </li>
          <li className="flex items-start gap-2">
            <span className="mt-1 h-1 w-1 rounded-full bg-gAccent-cyan flex-shrink-0" />
            Ollama runs locally with no API costs but requires more GPU memory
          </li>
          <li className="flex items-start gap-2">
            <span className="mt-1 h-1 w-1 rounded-full bg-gAccent-cyan flex-shrink-0" />
            BigPickle and Anthropic are recommended for complex reasoning tasks
          </li>
        </ul>
      </div>
    </div>
  )
}
