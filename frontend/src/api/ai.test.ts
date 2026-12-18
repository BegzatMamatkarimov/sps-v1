import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { server } from '@/mocks/server'
import { ApiError } from './client'
import { parseBlock, readEvents, sendMessage } from './ai'
import type { StreamEvent } from './ai.types'

const enc = new TextEncoder()

function streamOf(...parts: string[]): ReadableStream<Uint8Array> {
  return new ReadableStream({
    start(c) {
      for (const p of parts) c.enqueue(enc.encode(p))
      c.close()
    },
  })
}

async function collect(gen: AsyncGenerator<StreamEvent>): Promise<StreamEvent[]> {
  const out: StreamEvent[] = []
  for await (const e of gen) out.push(e)
  return out
}

const block = (event: string, data: unknown) => `event: ${event}\ndata: ${JSON.stringify(data)}\n\n`

describe('SSE reader', () => {
  it('parses delta, tool, done and error events', async () => {
    const events = await collect(
      readEvents(
        streamOf(
          block('tool', { name: 'get_my_risk' }),
          block('delta', { text: 'Привет' }),
          block('done', { messageId: 'm1', provider: 'mock', model: 'mock' }),
          block('error', { code: 'rate_limited' }),
        ),
      ),
    )
    expect(events).toEqual([
      { type: 'tool', name: 'get_my_risk' },
      { type: 'delta', text: 'Привет' },
      { type: 'done', messageId: 'm1', provider: 'mock', model: 'mock' },
      { type: 'error', code: 'rate_limited' },
    ])
  })

  it('reassembles an event split across network chunks, even inside a multibyte character', async () => {
    const bytes = enc.encode(block('delta', { text: 'Жұлдыз ★' }))
    const cut = bytes.indexOf(0xe2) + 1 // inside the 3-byte star
    const body = new ReadableStream<Uint8Array>({
      start(c) {
        c.enqueue(bytes.slice(0, 7))
        c.enqueue(bytes.slice(7, cut))
        c.enqueue(bytes.slice(cut))
        c.close()
      },
    })
    expect(await collect(readEvents(body))).toEqual([{ type: 'delta', text: 'Жұлдыз ★' }])
  })

  it('accepts CRLF line endings and a last event without the closing blank line', async () => {
    const crlf = 'event: delta\r\ndata: {"text":"a"}\r\n\r\nevent: delta\r\ndata: {"text":"b"}'
    expect(await collect(readEvents(streamOf(crlf)))).toEqual([
      { type: 'delta', text: 'a' },
      { type: 'delta', text: 'b' },
    ])
  })

  it('joins a CRLF that is cut between two chunks', async () => {
    const body = new ReadableStream<Uint8Array>({
      start(c) {
        c.enqueue(enc.encode('event: delta\r\ndata: {"text":"a"}\r\n\r'))
        c.enqueue(enc.encode('\nevent: delta\r\ndata: {"text":"b"}\r\n\r\n'))
        c.close()
      },
    })
    expect(await collect(readEvents(body))).toEqual([
      { type: 'delta', text: 'a' },
      { type: 'delta', text: 'b' },
    ])
  })

  it('cancels the connection when the consumer stops early', async () => {
    let cancelled = false
    const body = new ReadableStream<Uint8Array>({
      pull(c) {
        c.enqueue(enc.encode(block('delta', { text: 'x' })))
      },
      cancel() {
        cancelled = true
      },
    })
    for await (const e of readEvents(body)) {
      expect(e.type).toBe('delta')
      break
    }
    expect(cancelled).toBe(true)
  })

  it('drops a stream whose event never ends', async () => {
    const body = new ReadableStream<Uint8Array>({
      pull(c) {
        c.enqueue(enc.encode('data: ' + 'x'.repeat(200_000)))
      },
    })
    await expect(collect(readEvents(body))).rejects.toBeInstanceOf(TypeError)
  })

  it('skips unknown events, comments and malformed data', () => {
    expect(parseBlock(': keep-alive')).toBeNull()
    expect(parseBlock('event: mystery\ndata: {}')).toBeNull()
    expect(parseBlock('event: delta\ndata: {broken')).toBeNull()
    expect(parseBlock('event: delta')).toBeNull()
  })
})

describe('sendMessage', () => {
  it('turns an HTTP failure before the stream into an ApiError', async () => {
    server.use(
      http.post('*/api/v1/ai/sessions/:id/messages', () =>
        HttpResponse.json(
          { error: { code: 'validation', message: 'x', fields: { content: 'too_long' } } },
          { status: 422 },
        ),
      ),
    )
    const err = await collect(sendMessage('s1', 'hi')).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).status).toBe(422)
    expect((err as ApiError).fields).toEqual({ content: 'too_long' })
  })

  it('posts the content as JSON and yields the events', async () => {
    let body: unknown
    server.use(
      http.post('*/api/v1/ai/sessions/:id/messages', async ({ request }) => {
        body = await request.json()
        return new HttpResponse(streamOf(block('delta', { text: 'ok' })), {
          headers: { 'Content-Type': 'text/event-stream' },
        })
      }),
    )
    expect(await collect(sendMessage('s1', 'hello'))).toEqual([{ type: 'delta', text: 'ok' }])
    expect(body).toEqual({ content: 'hello' })
  })
})
