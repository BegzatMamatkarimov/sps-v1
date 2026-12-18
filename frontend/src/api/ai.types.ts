// Mirrors docs/api.md#ai.

export interface ChatSession {
  id: string
  /** Empty until the first message names the session. */
  title: string
  updatedAt: string
}

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  createdAt: string
  model?: string
}

export interface ChatSessionDetail {
  id: string
  title: string
  messages: ChatMessage[]
}

export type StreamErrorCode = 'ai_unavailable' | 'rate_limited'

/** One event of `POST /ai/sessions/{id}/messages`. */
export type StreamEvent =
  | { type: 'delta'; text: string }
  | { type: 'tool'; name: string }
  | { type: 'done'; messageId: string; provider: string; model: string }
  | { type: 'error'; code: string }

/** One configured provider of GET /ai/models. */
export interface AiModel {
  provider: string
  model: string
}

/** One row of GET /dean/ai/status (in-memory counters of the last hour). */
export interface ProviderStatus {
  provider: string
  model: string
  configured: boolean
  lastOkAt?: string
  lastError?: 'rate_limited' | 'unavailable' | 'error'
  okLastHour: number
  failLastHour: number
}
