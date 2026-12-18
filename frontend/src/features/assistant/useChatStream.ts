import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useRef, useState } from 'react'
import { sendMessage } from '@/api/ai'
import type { ChatSessionDetail } from '@/api/ai.types'
import { ApiError } from '@/api/client'

/** The reply being received: the question is shown at once, the answer grows delta by delta. */
export interface Pending {
  sessionId: string
  question: string
  text: string
  /** Name of the tool being run, while one is. */
  tool: string | null
  error: string | null
  /** How many messages the chat had when this reply started: the view hides the live copy once the saved one arrived. */
  savedBefore: number
}

/** Error text keys of the assistant namespace. */
function errorCode(e: unknown): string {
  if (e instanceof ApiError && e.status === 429) return 'rate_limited'
  return 'generic'
}

/**
 * Sends messages and keeps the reply being streamed. The finished conversation lives in the query
 * cache; this state exists only while a reply is on its way (or failed and waits for Retry).
 */
export function useChatStream() {
  const qc = useQueryClient()
  const [pending, setPending] = useState<Pending | null>(null)
  const abort = useRef<AbortController | null>(null)
  useEffect(() => () => abort.current?.abort(), [])

  const finish = useCallback(
    async (sessionId: string, controller: AbortController) => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: ['ai', 'session', sessionId] }),
        qc.invalidateQueries({ queryKey: ['ai', 'sessions'] }),
      ])
      if (abort.current === controller) setPending(null) // a newer reply may have started meanwhile
    },
    [qc],
  )

  const send = useCallback(
    async (sessionId: string, question: string, provider?: string) => {
      abort.current?.abort()
      const controller = new AbortController()
      abort.current = controller
      const savedBefore =
        qc.getQueryData<ChatSessionDetail>(['ai', 'session', sessionId])?.messages.length ?? 0
      setPending({ sessionId, question, text: '', tool: null, error: null, savedBefore })
      const fail = (code: string) => setPending((p) => (p ? { ...p, tool: null, error: code } : p))
      try {
        for await (const ev of sendMessage(sessionId, question, controller.signal, provider)) {
          if (ev.type === 'delta')
            setPending((p) => (p ? { ...p, text: p.text + ev.text, tool: null } : p))
          else if (ev.type === 'tool')
            setPending((p) => (p ? { ...p, tool: ev.name, text: '' } : p)) // text before a tool call is not the answer
          else if (ev.type === 'error') return fail(ev.code)
          else if (ev.type === 'done') return await finish(sessionId, controller)
        }
        fail('ai_unavailable') // the stream ended without done or error
      } catch (e) {
        if (controller.signal.aborted) return
        fail(errorCode(e))
      }
    },
    [finish, qc],
  )

  /** Stop: the unfinished answer is not stored by the server, so the view reloads the saved chat. */
  const stop = useCallback(async () => {
    const p = pending
    const controller = abort.current
    controller?.abort()
    if (p && controller) await finish(p.sessionId, controller)
  }, [pending, finish])

  return {
    pending,
    send,
    stop,
    streaming: !!pending && !pending.error,
    clearError: () => setPending(null),
  }
}
