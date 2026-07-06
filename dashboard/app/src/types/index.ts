export interface Provider {
  id: string
  name: string
  status: 'active' | 'limited' | 'error' | 'inactive'
  apiKey: string
  model: string
  availableModels: string[]
  quotaUsed: number
  quotaTotal: number
  lastUsed: string
  responseTime: number
  isActive?: boolean
}

export interface Session {
  id: string
  name?: string
  title: string
  provider: string
  model?: string
  project: string
  status: 'active' | 'ended' | 'completed' | 'error' | 'paused'
  startedAt: string
  endedAt?: string
  turns: number
  tokens?: number
  tokensTotal: number
  cost: number
}

export interface Turn {
  id: string
  sessionId: string
  type: string
  role?: 'user' | 'assistant' | 'system' | 'tool'
  content: string
  timestamp: string
  tokens?: number
  tokensIn?: number
  tokensOut?: number
}

export interface Decision {
  id: string
  sessionId: string
  type: 'tool' | 'code' | 'refactor' | 'fix' | 'security' | 'architecture'
  action?: string
  reasoning: string
  outcome: 'success' | 'failure' | 'pending' | 'partial'
  score?: number
  confidence: number
  feedback?: 'good' | 'bad' | 'none'
  timestamp: string
  toolUsed?: string
}

export interface Learning {
  id: string
  decisionId?: string
  pattern?: string
  category: string
  description: string
  context: string
  weight: number
  validated: boolean
  invalidated?: boolean
  timesApplied: number
  createdAt: string
  updatedAt?: string
}

export interface Macro {
  id: string
  name: string
  description: string
  commands: string[]
  trigger?: string
  usageCount?: number
  usage: number
  lastUsed: string
  createdAt: string
}

export interface Settings {
  defaultProvider: string
  defaultModel: string
  safeMode: boolean
  maxTokens: number
  maxContextTokens?: number
  contextWindow: number
  voiceMode?: boolean
  voiceEnabled: boolean
  voiceInputDevice?: string
  voiceOutputDevice?: string
  inputVolume?: number
  outputVolume?: number
  autoCommit: boolean
  theme: string
}
