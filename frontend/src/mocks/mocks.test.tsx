import { screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { request } from '@/api/client'
import type { StudentSummary } from '@/api/student.types'
import { i18n } from '@/i18n'
import { renderApp } from '@/test/renderApp'
import { demoUsers } from './data'
import { setSession } from './handlers/auth'

afterEach(() => vi.unstubAllEnvs())

describe('mock mode (VITE_MOCK=1)', () => {
  it('renders the login page without a backend', async () => {
    vi.stubEnv('VITE_MOCK', '1')
    renderApp('/login')
    expect(await screen.findByRole('heading', { name: i18n.t('auth:title') })).toBeInTheDocument()
  })

  it('shows the "Demo data" badge in the topbar', async () => {
    vi.stubEnv('VITE_MOCK', '1')
    renderApp('/student', { as: 'STUDENT' })
    expect(await screen.findByText(i18n.t('common:demoData'))).toBeInTheDocument()
  })

  it('has no badge when the mode is off', async () => {
    renderApp('/student', { as: 'STUDENT' })
    await screen.findByRole('heading', {
      name: i18n.t('student:dashboard.greeting', { name: 'Айгерим' }),
    })
    expect(screen.queryByText(i18n.t('common:demoData'))).toBeNull()
  })

  it('all four demo accounts can sign in', async () => {
    for (const user of Object.values(demoUsers)) {
      const res = await request<{ user: { role: string } }>('POST', '/api/v1/auth/login', {
        email: user.email,
        password: 'demo1234',
      })
      expect(res.user.role).toBe(user.role)
    }
  })
})

describe('golden numbers from /student/summary', () => {
  it('returns GPA 2.68, 12 credits, attendance 79%, risk MEDIUM, 30 points', async () => {
    setSession(demoUsers.STUDENT)
    const s = await request<StudentSummary>('GET', '/api/v1/student/summary')
    expect(s.gpa).toBe(2.68)
    expect(s.creditsEarned).toBe(12)
    expect(Math.round(s.attendanceRate ?? 0)).toBe(79)
    expect(s.risk.level).toBe('MEDIUM')
    expect(s.risk.score).toBe(3)
    expect(s.risk.reasons).toEqual(['ATTENDANCE_WARNING', 'DEBT:Discrete Mathematics'])
    expect(s.achievements).toEqual({ approved: 1, pending: 1, points: 30 })
  })

  it('is only for students', async () => {
    setSession(demoUsers.DEAN)
    await expect(request('GET', '/api/v1/student/summary')).rejects.toMatchObject({ status: 403 })
  })

  it('needs a session', async () => {
    await expect(
      request('GET', '/api/v1/student/summary', undefined, { skipUnauthorizedHandler: true }),
    ).rejects.toMatchObject({ status: 401 })
  })
})
