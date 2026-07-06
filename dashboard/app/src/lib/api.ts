import type {
  Provider,
  Session,
  Decision,
  Learning,
  Macro,
  Settings,
  Turn,
} from '@/types'

const API_BASE = '/api'

async function fetchJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })
  if (!res.ok) {
    const text = await res.text().catch(() => 'unknown error')
    throw new Error(`API ${path} failed (${res.status}): ${text}`)
  }
  return res.json() as Promise<T>
}

// ---------------------------------------------------------------------------
// Providers
// ---------------------------------------------------------------------------
export async function getProviders(): Promise<{
  providers: Provider[]
  activeProvider: string
  activeModel: string
}> {
  return fetchJSON('/providers')
}

export async function setActiveProvider(
  provider: string,
  model: string
): Promise<{ provider: string; model: string }> {
  return fetchJSON('/providers/active', {
    method: 'PUT',
    body: JSON.stringify({ provider, model }),
  })
}

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------
export async function getSessions(): Promise<{ sessions: Session[] }> {
  return fetchJSON('/sessions')
}

export async function getSession(id: string): Promise<Session & { turns: Turn[] }> {
  return fetchJSON(`/sessions/${id}`)
}

// ---------------------------------------------------------------------------
// Decisions
// ---------------------------------------------------------------------------
export async function getDecisions(sessionId?: string): Promise<{ decisions: Decision[] }> {
  const query = sessionId ? `?session_id=${encodeURIComponent(sessionId)}` : ''
  return fetchJSON(`/decisions${query}`)
}

export async function postDecisionFeedback(
  id: string,
  feedback: 'good' | 'bad'
): Promise<{ status: string }> {
  const outcome = feedback === 'good' ? 'success' : 'failure'
  return fetchJSON(`/decisions/${id}/feedback`, {
    method: 'POST',
    body: JSON.stringify({ outcome, feedback }),
  })
}

// ---------------------------------------------------------------------------
// Learnings
// ---------------------------------------------------------------------------
export async function getLearnings(limit = 50): Promise<{ learnings: Learning[] }> {
  return fetchJSON(`/learnings?limit=${limit}`)
}

export async function validateLearning(id: string): Promise<{ status: string }> {
  return fetchJSON(`/learnings/${id}/validate`, { method: 'POST' })
}

export async function invalidateLearning(id: string): Promise<{ status: string }> {
  return fetchJSON(`/learnings/${id}/invalidate`, { method: 'POST' })
}

// ---------------------------------------------------------------------------
// Macros
// ---------------------------------------------------------------------------
export async function getMacros(): Promise<{ macros: Macro[] }> {
  return fetchJSON('/macros')
}

export async function createMacro(
  macro: Omit<Macro, 'id' | 'usage' | 'lastUsed' | 'createdAt'>
): Promise<Macro> {
  return fetchJSON('/macros', {
    method: 'POST',
    body: JSON.stringify({
      name: macro.name,
      description: macro.description,
      commands: macro.commands,
      trigger: macro.trigger,
    }),
  })
}

export async function runMacro(id: string): Promise<{ status: string }> {
  return fetchJSON(`/macros/${id}/run`, { method: 'POST' })
}

// ---------------------------------------------------------------------------
// Search
// ---------------------------------------------------------------------------
export type SearchResult = {
  type: 'session' | 'turn' | 'decision' | 'learning' | 'macro'
  id: string
  title: string
  content: string
  score: number
  createdAt: string
}

export async function search(query: string, limit = 20): Promise<{ results: SearchResult[] }> {
  return fetchJSON(`/search?q=${encodeURIComponent(query)}&limit=${limit}`)
}

// ---------------------------------------------------------------------------
// Stats
// ---------------------------------------------------------------------------
export type Stats = {
  activeSessions: number
  totalSessions: number
  totalDecisions: number
  successDecisions: number
  successRate: number
  totalLearnings: number
  validatedLearnings: number
  activeProviders: number
  totalProviders: number
  totalTurns: number
  totalTokens: number
  totalCost: number
}

export async function getStats(): Promise<Stats> {
  return fetchJSON('/stats')
}

// ---------------------------------------------------------------------------
// Settings
// ---------------------------------------------------------------------------
export async function getSettings(): Promise<Settings> {
  return fetchJSON('/settings')
}

export async function updateSettings(settings: Partial<Settings>): Promise<Settings> {
  return fetchJSON('/settings', {
    method: 'PUT',
    body: JSON.stringify(settings),
  })
}
