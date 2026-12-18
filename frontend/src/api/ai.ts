import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { API, ApiError, notifyUnauthorized, request } from './client'
import type {
  AiModel,
  ChatSession,
  ChatSessionDetail,
  ProviderStatus,
  StreamEvent,
} from './ai.types'

export function useChatSessions() {
  return useQuery({
    queryKey: ['ai', 'sessions'],
    queryFn: async () =>
      (await request<{ items: ChatSession[] }>('GET', `${API}/ai/sessions`)).items,
  })
}

/** The providers the server has keys for; "Auto" in the composer sends no provider. */
export function useAiModels() {
  return useQuery({
    queryKey: ['ai', 'models'],
    queryFn: async () => (await request<{ items: AiModel[] }>('GET', `${API}/ai/models`)).items,
    staleTime: 5 * 60_000,
  })
}

/** Dean: which providers are configured and how they did in the last hour. */
export function useAiStatus() {
  return useQuery({
    queryKey: ['dean', 'ai-status'],
    queryFn: async () =>
      (await request<{ items: ProviderStatus[] }>('GET', `${API}/dean/ai/status`)).items,
  })
}

export function useChatSession(id: string | undefined) {
  return useQuery({
    queryKey: ['ai', 'session', id],
    queryFn: () => request<ChatSessionDetail>('GET', `${API}/ai/sessions/${id}`),
    enabled: !!id,
  })
}

export function useCreateChatSession() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => request<{ id: string; title: string }>('POST', `${API}/ai/sessions`, {}),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['ai', 'sessions'] }),
  })
}

export function useDeleteChatSession() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => request<void>('DELETE', `${API}/ai/sessions/${id}`),
    onSuccess: (_, id) => {
      qc.removeQueries({ queryKey: ['ai', 'session', id] })
      return qc.invalidateQueries({ queryKey: ['ai', 'sessions'] })
    },
  })
}

/** Parses one SSE block (`event: x` / `data: {...}` lines) into a typed event; unknown events are skipped. */
export function parseBlock(block: string): StreamEvent | null {
  let name = ''
  const data: string[] = []
  for (const raw of block.split('\n')) {
    const line = raw.replace(/\r$/, '')
    if (line.startsWith('event:')) name = line.slice(6).trim()
    else if (line.startsWith('data:')) data.push(line.slice(5).trimStart())
  }
  if (!name || data.length === 0) return null
  let payload: Record<string, string>
  try {
    payload = JSON.parse(data.join('\n')) as Record<string, string>
  } catch {
    return null
  }
  switch (name) {
    case 'delta':
      return { type: 'delta', text: payload.text ?? '' }
    case 'tool':
      return { type: 'tool', name: payload.name ?? '' }
    case 'done':
      return {
        type: 'done',
        messageId: payload.messageId ?? '',
        provider: payload.provider ?? '',
        model: payload.model ?? '',
      }
    case 'error':
      return { type: 'error', code: payload.code ?? 'ai_unavailable' }
    default:
      return null
  }
}

/** An event larger than this is not a reply of ours: the stream is dropped. */
const MAX_BUFFER = 1 << 20

/** Splits a byte stream into SSE events (blocks end with a blank line). */
export async function* readEvents(body: ReadableStream<Uint8Array>): AsyncGenerator<StreamEvent> {
  const reader = body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  try {
    for (;;) {
      const { value, done } = await reader.read()
      // normalise the whole buffer: a "\r" at the end of one chunk and a "\n" at the start of the next meet here
      buffer = (buffer + decoder.decode(value, { stream: !done })).replace(/\r\n/g, '\n')
      if (buffer.length > MAX_BUFFER) throw new TypeError('stream event is too large')
      let end: number
      while ((end = buffer.indexOf('\n\n')) >= 0) {
        const event = parseBlock(buffer.slice(0, end))
        buffer = buffer.slice(end + 2)
        if (event) yield event
      }
      if (done) break
    }
    const rest = parseBlock(buffer) // a last block without the closing blank line
    if (rest) yield rest
  } finally {
    await reader.cancel().catch(() => undefined) // an early return must not leave the connection open
    reader.releaseLock()
  }
}

/**
 * Sends a message and yields the reply events. Failures before the stream starts (validation, a
 * foreign session, 401) throw an ApiError like every other request; the `signal` aborts the call.
 */
export async function* sendMessage(
  sessionId: string,
  content: string,
  signal?: AbortSignal,
  /** Put this provider first; the rest of the chain still follows. Omit for "Auto". */
  provider?: string,
): AsyncGenerator<StreamEvent> {
  const res = await fetch(`${API}/ai/sessions/${sessionId}/messages`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', Accept: 'text/event-stream' },
    body: JSON.stringify(provider ? { content, provider } : { content }),
    signal,
  })
  if (!res.ok || !res.body) {
    if (res.status === 401) notifyUnauthorized()
    let code = 'internal'
    let message = res.statusText
    let fields: Record<string, string> | undefined
    try {
      const b = (await res.json()) as {
        error?: { code?: string; message?: string; fields?: Record<string, string> }
      }
      code = b.error?.code ?? code
      message = b.error?.message ?? message
      fields = b.error?.fields
    } catch {
      // not JSON
    }
    throw new ApiError(res.status, code, message, fields)
  }
  yield* readEvents(res.body)
}
