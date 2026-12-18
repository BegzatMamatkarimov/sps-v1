import { http, HttpResponse } from 'msw'
import { aiDb, mockAnswer, mockModels, mockStatus } from '../ai'
import { isMockMode } from '../mode'
import { currentSession } from './auth'

const error = (code: string, status: number) =>
  HttpResponse.json({ error: { code, message: code } }, { status })

const encoder = new TextEncoder()

function block(event: string, data: unknown): Uint8Array {
  return encoder.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`)
}

const chunks = (text: string, size = 18) => text.match(new RegExp(`[\\s\\S]{1,${size}}`, 'g')) ?? []

export const aiHandlers = [
  http.get('*/api/v1/ai/models', () => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'STUDENT' && user.role !== 'TEACHER') return error('forbidden', 403)
    return HttpResponse.json({ items: mockModels })
  }),
  http.get('*/api/v1/dean/ai/status', () => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'DEAN') return error('forbidden', 403)
    return HttpResponse.json({ items: mockStatus })
  }),
  http.get('*/api/v1/ai/sessions', () => {
    if (!currentSession()) return error('unauthorized', 401)
    return HttpResponse.json({ items: aiDb.list() })
  }),
  http.post('*/api/v1/ai/sessions', () => {
    if (!currentSession()) return error('unauthorized', 401)
    return HttpResponse.json(aiDb.create(), { status: 201 })
  }),
  http.get('*/api/v1/ai/sessions/:id', ({ params }) => {
    if (!currentSession()) return error('unauthorized', 401)
    const s = aiDb.get(String(params.id))
    return s ? HttpResponse.json(s) : error('not_found', 404)
  }),
  http.delete('*/api/v1/ai/sessions/:id', ({ params }) => {
    if (!currentSession()) return error('unauthorized', 401)
    return aiDb.remove(String(params.id))
      ? new HttpResponse(null, { status: 204 })
      : error('not_found', 404)
  }),
  http.post('*/api/v1/ai/sessions/:id/messages', async ({ params, request }) => {
    if (!currentSession()) return error('unauthorized', 401)
    const id = String(params.id)
    if (!aiDb.get(id)) return error('not_found', 404)
    const { content, provider } = (await request.json()) as { content?: string; provider?: string }
    if (provider !== undefined && !mockModels.some((m) => m.provider === provider)) {
      return HttpResponse.json(
        { error: { code: 'validation', message: 'validation', fields: { provider: 'invalid' } } },
        { status: 422 },
      )
    }
    if (!content?.trim()) {
      return HttpResponse.json(
        { error: { code: 'validation', message: 'validation', fields: { content: 'required' } } },
        { status: 422 },
      )
    }
    aiDb.add(id, 'user', content.trim())
    const { tool, text } = mockAnswer(content)
    const stream = new ReadableStream<Uint8Array>({
      async start(controller) {
        // the browser demo streams visibly; tests do not wait
        const pause = () =>
          isMockMode() ? new Promise((r) => setTimeout(r, 40)) : Promise.resolve()
        controller.enqueue(block('tool', { name: tool }))
        await pause()
        for (const part of chunks(text)) {
          controller.enqueue(block('delta', { text: part }))
          await pause()
        }
        const saved = aiDb.add(id, 'assistant', text, 'mock')
        controller.enqueue(
          block('done', {
            messageId: saved?.id ?? '',
            provider: provider ?? 'mock',
            model: 'mock',
          }),
        )
        controller.close()
      },
    })
    return new HttpResponse(stream, { headers: { 'Content-Type': 'text/event-stream' } })
  }),
]
