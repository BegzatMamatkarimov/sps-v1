import { http, HttpResponse } from 'msw'
import type { User } from '@/api/common'
import { DEMO_PASSWORD, demoUsers } from '../data'

// The "cookie" of the mock mode: the signed-in user lives in memory.
let session: User | null = null

export function currentSession(): User | null {
  return session
}

export function setSession(user: User | null): void {
  session = user
}

function unauthorized() {
  return HttpResponse.json(
    { error: { code: 'unauthorized', message: 'unauthorized' } },
    { status: 401 },
  )
}

export const authHandlers = [
  http.post('*/api/v1/auth/login', async ({ request }) => {
    const body = (await request.json()) as { email?: string; password?: string }
    const user = Object.values(demoUsers).find((u) => u.email === body.email?.trim().toLowerCase())
    if (!user || body.password !== DEMO_PASSWORD) return unauthorized()
    session = user
    return HttpResponse.json({ user })
  }),
  http.post('*/api/v1/auth/logout', () => {
    if (!session) return unauthorized()
    session = null
    return new HttpResponse(null, { status: 204 })
  }),
  http.patch('*/api/v1/me', async ({ request }) => {
    if (!session) return unauthorized()
    const body = (await request.json()) as { locale?: User['locale'] }
    if (!body.locale || !['ru', 'kk', 'en'].includes(body.locale)) {
      return HttpResponse.json(
        { error: { code: 'validation', message: 'invalid', fields: { locale: 'invalid' } } },
        { status: 422 },
      )
    }
    session = { ...session, locale: body.locale }
    return HttpResponse.json({ user: session })
  }),
  http.post('*/api/v1/me/password', async ({ request }) => {
    if (!session) return unauthorized()
    const body = (await request.json()) as { currentPassword?: string; newPassword?: string }
    const fields: Record<string, string> = {}
    if (body.currentPassword !== DEMO_PASSWORD) fields.currentPassword = 'invalid'
    if (!body.newPassword || body.newPassword.length < 8) fields.newPassword = 'invalid'
    if (Object.keys(fields).length > 0) {
      return HttpResponse.json(
        { error: { code: 'validation', message: 'invalid', fields } },
        { status: 422 },
      )
    }
    return new HttpResponse(null, { status: 204 })
  }),
  http.get('*/api/v1/me', () => (session ? HttpResponse.json({ user: session }) : unauthorized())),
]
