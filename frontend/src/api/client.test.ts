import { describe, expect, it, vi } from 'vitest'
import { http, HttpResponse } from 'msw'
import { server } from '@/mocks/server'
import { ApiError, request } from './client'

describe('request', () => {
  it('parses a success response', async () => {
    const res = await request<{ status: string }>('GET', '/api/v1/health')
    expect(res.status).toBe('ok')
  })

  it('sends a JSON body with credentials', async () => {
    let got: unknown
    server.use(
      http.post('*/api/v1/echo', async ({ request: r }) => {
        got = await r.json()
        return HttpResponse.json({ ok: true })
      }),
    )
    const spy = vi.spyOn(globalThis, 'fetch')
    await request('POST', '/api/v1/echo', { a: 1 })
    expect(spy.mock.calls[0]?.[1]?.credentials).toBe('include')
    spy.mockRestore()
    expect(got).toEqual({ a: 1 })
  })

  it('parses an error response into ApiError', async () => {
    server.use(
      http.get('*/api/v1/fail', () =>
        HttpResponse.json(
          { error: { code: 'validation', message: 'bad', fields: { email: 'required' } } },
          { status: 422 },
        ),
      ),
    )
    const err = await request('GET', '/api/v1/fail').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    const e = err as ApiError
    expect(e.status).toBe(422)
    expect(e.code).toBe('validation')
    expect(e.fields).toEqual({ email: 'required' })
  })

  it('falls back to internal for a non-JSON error', async () => {
    server.use(http.get('*/api/v1/boom', () => new HttpResponse('oops', { status: 500 })))
    const e = (await request('GET', '/api/v1/boom').catch((x: unknown) => x)) as ApiError
    expect(e.status).toBe(500)
    expect(e.code).toBe('internal')
  })

  it('returns undefined for 204', async () => {
    server.use(http.delete('*/api/v1/thing', () => new HttpResponse(null, { status: 204 })))
    expect(await request('DELETE', '/api/v1/thing')).toBeUndefined()
  })

  it('handles a JSON null error body', async () => {
    server.use(http.get('*/api/v1/nul', () => HttpResponse.json(null, { status: 500 })))
    const e = (await request('GET', '/api/v1/nul').catch((x: unknown) => x)) as ApiError
    expect(e).toBeInstanceOf(ApiError)
    expect(e.code).toBe('internal')
  })
})
