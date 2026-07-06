import { useEffect, useState } from 'react'
import { Settings, AlertTriangle, RotateCcw, Trash2 } from 'lucide-react'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { Slider } from '@/components/ui/slider'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { getSettings, updateSettings, getProviders } from '@/lib/api'
import { providers as mockProviders, defaultSettings } from '@/lib/mockData'

type RawSettings = Omit<typeof defaultSettings, 'safeMode'> & { safeMode: boolean | string }

function normalizeSafeMode(value: boolean | string): boolean {
  return value === true || value === 'ask' || value === 'auto'
}

export default function SettingsPage() {
  const [settings, setSettings] = useState(defaultSettings)
  const [showDanger, setShowDanger] = useState(false)
  const [providers, setProviders] = useState(mockProviders)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    let cancelled = false
    Promise.all([
      getSettings().catch(() => defaultSettings as unknown as RawSettings),
      getProviders().then((r) => r.providers).catch(() => mockProviders),
    ])
      .then(([settingsData, providerData]) => {
        if (cancelled) return
        setSettings({
          ...settingsData,
          safeMode: normalizeSafeMode(settingsData.safeMode),
        })
        if (providerData.length) setProviders(providerData)
      })
      .catch((err) => console.error('Failed to load settings:', err))
      .finally(() => { if (!cancelled) setLoading(false) })
    return () => { cancelled = true }
  }, [])

  const allModels = providers
    .flatMap((p) => p.availableModels.map((m) => ({ model: m, provider: p.name })))
    .filter(({ model }) => model.trim() !== '')

  const toAPISettings = (local: typeof settings): RawSettings => ({
    ...local,
    safeMode: local.safeMode ? 'ask' : 'off',
  })

  const updateSetting = <K extends keyof typeof settings>(key: K, value: (typeof settings)[K]) => {
    const next = { ...settings, [key]: value }
    setSettings(next)
    // Debounce save.
    window.clearTimeout((updateSetting as unknown as { _timer?: number })._timer)
    ;(updateSetting as unknown as { _timer?: number })._timer = window.setTimeout(() => {
      setSaving(true)
      updateSettings(toAPISettings(next) as unknown as Partial<typeof settings>)
        .then((saved) => setSettings({
          ...saved,
          safeMode: normalizeSafeMode(saved.safeMode as boolean | string),
        }))
        .catch((err) => console.error('Failed to save settings:', err))
        .finally(() => setSaving(false))
    }, 500)
  }

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center text-sm text-gText-muted">
        Loading settings...
      </div>
    )
  }

  return (
    <div className="max-w-2xl space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold text-gText-primary">Settings</h1>
          <p className="text-sm text-gText-muted mt-1">Configure your GoInterpreter preferences</p>
        </div>
        {saving && <span className="text-xs text-gText-muted">Saving...</span>}
      </div>

      {/* Provider Defaults */}
      <div className="rounded-xl border border-gBorder bg-gBg-surface p-5 space-y-5">
        <div className="flex items-center gap-2">
          <Settings size={16} className="text-gAccent-cyan" />
          <h2 className="text-sm font-semibold text-gText-primary">Provider Defaults</h2>
        </div>

        <div>
          <Label className="text-xs text-gText-muted">Default Provider</Label>
          <Select value={settings.defaultProvider} onValueChange={(v) => updateSetting('defaultProvider', v)}>
            <SelectTrigger className="mt-1.5 border-gBorder bg-gBg-elevated text-sm text-gText-primary">
              <SelectValue />
            </SelectTrigger>
            <SelectContent className="bg-gBg-elevated border-gBorder">
              {providers.map((p) => (
                <SelectItem key={p.id} value={p.name} className="text-sm text-gText-primary focus:bg-gBg-surface">
                  {p.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <div>
          <Label className="text-xs text-gText-muted">Default Model</Label>
          <Select value={settings.defaultModel} onValueChange={(v) => updateSetting('defaultModel', v)}>
            <SelectTrigger className="mt-1.5 border-gBorder bg-gBg-elevated text-sm text-gText-primary">
              <SelectValue />
            </SelectTrigger>
            <SelectContent className="bg-gBg-elevated border-gBorder max-h-60">
              {allModels.map(({ model, provider }) => (
                <SelectItem key={`${provider}-${model}`} value={model} className="text-sm text-gText-primary focus:bg-gBg-surface">
                  {model} <span className="text-gText-muted">({provider})</span>
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>

      {/* Behavior */}
      <div className="rounded-xl border border-gBorder bg-gBg-surface p-5 space-y-5">
        <h2 className="text-sm font-semibold text-gText-primary">Behavior</h2>

        <div className="flex items-center justify-between">
          <div>
            <Label className="text-sm text-gText-primary">Safe Mode</Label>
            <p className="text-xs text-gText-muted">Confirm destructive actions before executing</p>
          </div>
          <Switch
            checked={settings.safeMode}
            onCheckedChange={(v) => updateSetting('safeMode', v)}
          />
        </div>

        <div className="flex items-center justify-between">
          <div>
            <Label className="text-sm text-gText-primary">Auto-Commit</Label>
            <p className="text-xs text-gText-muted">Automatically commit changes after successful operations</p>
          </div>
          <Switch
            checked={settings.autoCommit}
            onCheckedChange={(v) => updateSetting('autoCommit', v)}
          />
        </div>

        <div className="flex items-center justify-between">
          <div>
            <Label className="text-sm text-gText-primary">Voice Output</Label>
            <p className="text-xs text-gText-muted">Read responses aloud using text-to-speech</p>
          </div>
          <Switch
            checked={settings.voiceEnabled}
            onCheckedChange={(v) => updateSetting('voiceEnabled', v)}
          />
        </div>
      </div>

      {/* Token Limits */}
      <div className="rounded-xl border border-gBorder bg-gBg-surface p-5 space-y-5">
        <h2 className="text-sm font-semibold text-gText-primary">Token Limits</h2>

        <div>
          <div className="flex items-center justify-between mb-2">
            <Label className="text-xs text-gText-muted">Max Tokens</Label>
            <span className="text-xs font-medium text-gAccent-cyan">{settings.maxTokens.toLocaleString()}</span>
          </div>
          <Slider
            value={[settings.maxTokens]}
            onValueChange={([v]) => updateSetting('maxTokens', v)}
            min={256}
            max={32768}
            step={256}
            className="py-1"
          />
          <div className="flex justify-between mt-1">
            <span className="text-[10px] text-gText-muted">256</span>
            <span className="text-[10px] text-gText-muted">32,768</span>
          </div>
        </div>

        <div>
          <div className="flex items-center justify-between mb-2">
            <Label className="text-xs text-gText-muted">Context Window</Label>
            <span className="text-xs font-medium text-gAccent-cyan">{settings.contextWindow.toLocaleString()}</span>
          </div>
          <Slider
            value={[settings.contextWindow]}
            onValueChange={([v]) => updateSetting('contextWindow', v)}
            min={1024}
            max={128000}
            step={1024}
            className="py-1"
          />
          <div className="flex justify-between mt-1">
            <span className="text-[10px] text-gText-muted">1,024</span>
            <span className="text-[10px] text-gText-muted">128,000</span>
          </div>
        </div>
      </div>

      {/* Danger Zone */}
      <div className="rounded-xl border border-gAccent-red/30 bg-gAccent-red/5 p-5 space-y-4">
        <div className="flex items-center gap-2">
          <AlertTriangle size={16} className="text-gAccent-red" />
          <h2 className="text-sm font-semibold text-gAccent-red">Danger Zone</h2>
        </div>
        <p className="text-xs text-gText-secondary">These actions are irreversible. Proceed with caution.</p>

        <div className="flex flex-wrap gap-3">
          <button
            onClick={() => setShowDanger(true)}
            className="flex items-center gap-2 rounded-lg border border-gAccent-red/30 px-4 py-2 text-xs font-medium text-gAccent-red hover:bg-gAccent-red/10 transition-colors"
          >
            <RotateCcw size={14} />
            Reset All Settings
          </button>
          <button
            onClick={() => setShowDanger(true)}
            className="flex items-center gap-2 rounded-lg border border-gAccent-red/30 px-4 py-2 text-xs font-medium text-gAccent-red hover:bg-gAccent-red/10 transition-colors"
          >
            <Trash2 size={14} />
            Clear All Data
          </button>
        </div>

        {showDanger && (
          <div className="rounded-lg border border-gAccent-red/30 bg-gBg-surface p-4">
            <p className="text-xs text-gAccent-red mb-3">This action cannot be undone. Are you sure?</p>
            <div className="flex gap-2">
              <button
                onClick={() => setShowDanger(false)}
                className="rounded-md bg-gAccent-red px-3 py-1.5 text-xs font-medium text-white hover:bg-gAccent-red/90 transition-colors"
              >
                Yes, Reset Everything
              </button>
              <button
                onClick={() => setShowDanger(false)}
                className="rounded-md border border-gBorder px-3 py-1.5 text-xs text-gText-muted hover:bg-gBg-elevated transition-colors"
              >
                Cancel
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
