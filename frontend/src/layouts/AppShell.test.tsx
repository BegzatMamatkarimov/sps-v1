import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { Role } from '@/api/common'
import { request } from '@/api/client'
import { navFor } from '@/app/nav'
import { i18n } from '@/i18n'
import { renderApp } from '@/test/renderApp'

describe('navigation per role', () => {
  const cases: [Role, string[]][] = [
    [
      'STUDENT',
      [
        '/student',
        '/student/grades',
        '/student/attendance',
        '/student/rating',
        '/student/achievements',
        '/student/events',
        '/schedule',
        '/assistant',
      ],
    ],
    ['TEACHER', ['/teacher', '/schedule', '/assistant']],
    ['ADVISOR', ['/advisor', '/advisor/students', '/advisor/reviews', '/advisor/rating']],
    [
      'DEAN',
      [
        '/dean',
        '/dean/students',
        '/dean/events',
        '/dean/users',
        '/dean/structure',
        '/dean/schedule',
        '/dean/import',
        '/dean/settings',
        '/dean/risk-model',
      ],
    ],
  ]

  it.each(cases)('%s gets the items of docs/screens.md#shell', (role, paths) => {
    expect(navFor(role).map((i) => i.to)).toEqual(paths)
  })

  it('every nav label exists in the nav namespace', () => {
    for (const role of ['STUDENT', 'TEACHER', 'ADVISOR', 'DEAN'] as const) {
      for (const item of navFor(role)) {
        expect(i18n.exists(`nav:${item.labelKey}`), item.labelKey).toBe(true)
      }
    }
  })

  it('the sidebar shows the items of the signed-in role', async () => {
    renderApp('/advisor', { as: 'ADVISOR' })
    const nav = await screen.findByRole('navigation', { name: i18n.t('nav:main') })
    for (const key of ['dashboard', 'students', 'reviews', 'rating']) {
      expect(within(nav).getByRole('link', { name: i18n.t(`nav:${key}`) })).toBeInTheDocument()
    }
    expect(within(nav).queryByRole('link', { name: i18n.t('nav:grades') })).toBeNull()
  })
})

describe('AppShell', () => {
  it('shows the breadcrumb of the current page', async () => {
    renderApp('/dean', { as: 'DEAN' })
    const crumbs = await screen.findByRole('navigation', { name: i18n.t('nav:breadcrumb') })
    expect(within(crumbs).getByText(i18n.t('nav:analytics'))).toHaveAttribute(
      'aria-current',
      'page',
    )
  })

  it('sign out calls the API and goes to /login', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/student', { as: 'STUDENT' })
    await user.click(await screen.findByRole('button', { name: i18n.t('nav:userMenu') }))
    expect(await screen.findByText(i18n.t('common:roles.STUDENT'))).toBeInTheDocument()
    await user.click(await screen.findByRole('menuitem', { name: i18n.t('nav:signOut') }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/login'))
    await expect(
      request('GET', '/api/v1/me', undefined, { skipUnauthorizedHandler: true }),
    ).rejects.toMatchObject({
      status: 401,
    })
  })

  it('the profile item leads to /profile', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/student', { as: 'STUDENT' })
    await user.click(await screen.findByRole('button', { name: i18n.t('nav:userMenu') }))
    await user.click(await screen.findByRole('menuitem', { name: i18n.t('nav:profile') }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/profile'))
  })

  it('collapsing the sidebar keeps icons only and is remembered', async () => {
    const user = userEvent.setup()
    renderApp('/student', { as: 'STUDENT' })
    const nav = await screen.findByRole('navigation', { name: i18n.t('nav:main') })
    expect(within(nav).getByText(i18n.t('nav:grades'))).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: i18n.t('nav:collapse') }))
    expect(localStorage.getItem('sps-sidebar')).toBe('collapsed')
    expect(within(nav).queryByText(i18n.t('nav:grades'))).toBeNull()
    expect(within(nav).getByRole('link', { name: i18n.t('nav:grades') })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: i18n.t('nav:expand') })).toHaveAttribute(
      'aria-expanded',
      'false',
    )
  })

  it('the menu button opens the drawer, and choosing an item closes it', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/student', { as: 'STUDENT' })
    await user.click(await screen.findByRole('button', { name: i18n.t('nav:menu') }))
    const drawer = await screen.findByRole('dialog')
    await user.click(within(drawer).getByRole('link', { name: i18n.t('nav:grades') }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/student/grades'))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
  })
})
