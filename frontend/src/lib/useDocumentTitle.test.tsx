import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)

describe('document title', () => {
  const cases: [string, 'STUDENT' | 'TEACHER' | 'ADVISOR' | 'DEAN', string][] = [
    ['/student', 'STUDENT', 'nav:dashboard'],
    ['/student/grades', 'STUDENT', 'nav:grades'],
    ['/teacher', 'TEACHER', 'nav:dashboard'],
    ['/advisor/reviews', 'ADVISOR', 'nav:reviews'],
    ['/dean/events', 'DEAN', 'nav:events'],
    ['/assistant', 'STUDENT', 'nav:assistant'],
    ['/profile', 'STUDENT', 'nav:profile'],
    ['/no/such/page', 'STUDENT', 'errors:page404.title'],
    ['/advisor/students/u-student', 'ADVISOR', 'staff:crumb'],
    ['/teacher/offerings/off-os', 'TEACHER', 'teacher:offering.crumb'],
  ]
  it.each(cases)('%s names the tab after the page', async (path, role, key) => {
    renderApp(path, { as: role })
    await screen.findByRole('main')
    await screen.findByRole('navigation', { name: t('nav:breadcrumb') })
    expect(document.title).toBe(`${t(key)} · SPS`)
  })

  it('the login page has its own title', async () => {
    renderApp('/login')
    await screen.findByRole('heading', { name: t('auth:title') })
    expect(document.title).toBe(`${t('auth:title')} · SPS`)
  })
})
