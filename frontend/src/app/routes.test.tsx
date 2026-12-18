import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it } from 'vitest'
import { request, setUnauthorizedHandler } from '@/api/client'
import { i18n } from '@/i18n'
import type { Role } from '@/api/common'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

afterEach(() => setUnauthorizedHandler(null))

const homeTitle = (role: Role) =>
  role === 'STUDENT'
    ? i18n.t('student:dashboard.greeting', { name: 'Айгерим' })
    : role === 'TEACHER'
      ? i18n.t('teacher:dashboard.title')
      : role === 'ADVISOR'
        ? i18n.t('advisor:dashboard.title', { group: 'IS-23-1' })
        : i18n.t('dean:analytics.title')

describe('route guards', () => {
  it('redirects an anonymous visitor to /login', async () => {
    const { router } = renderApp('/student')
    expect(await screen.findByRole('heading', { name: i18n.t('auth:title') })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/login')
  })

  it('shows the 403 page to a user with another role', async () => {
    const { router } = renderApp('/teacher', { as: 'STUDENT' })
    expect(
      await screen.findByRole('heading', { name: i18n.t('errors:page403.title') }),
    ).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/teacher')
  })

  it.each<[Role, string]>([
    ['STUDENT', '/student'],
    ['TEACHER', '/teacher'],
    ['ADVISOR', '/advisor'],
    ['DEAN', '/dean'],
  ])('/ leads %s to %s', async (role, path) => {
    const title = homeTitle(role)
    const { router } = renderApp('/', { as: role })
    expect(await screen.findByRole('heading', { name: title })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe(path)
  })

  it('shows 404 for an unknown route', async () => {
    renderApp('/nowhere', { as: 'DEAN' })
    expect(
      await screen.findByRole('heading', { name: i18n.t('errors:page404.title') }),
    ).toBeInTheDocument()
  })

  it('sends a signed-in user away from /login to their home', async () => {
    const { router } = renderApp('/login', { as: 'ADVISOR' })
    expect(await screen.findByRole('heading', { name: homeTitle('ADVISOR') })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/advisor')
  })
})

describe('login form', () => {
  it('signs in and opens the role home', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/login')
    await user.type(await screen.findByLabelText(i18n.t('auth:email')), 'dean@demo.kz')
    await user.type(screen.getByLabelText(i18n.t('auth:password')), 'demo1234')
    await user.click(screen.getByRole('button', { name: i18n.t('auth:signIn') }))
    expect(await screen.findByRole('heading', { name: homeTitle('DEAN') })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/dean')
  })

  it('returns to the page the visitor asked for', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/student')
    await user.type(await screen.findByLabelText(i18n.t('auth:email')), 'student@demo.kz')
    await user.type(screen.getByLabelText(i18n.t('auth:password')), 'demo1234')
    await user.click(screen.getByRole('button', { name: i18n.t('auth:signIn') }))
    expect(await screen.findByRole('heading', { name: homeTitle('STUDENT') })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/student')
  })

  it('shows the error code on wrong credentials and stays on /login', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/login')
    await user.type(await screen.findByLabelText(i18n.t('auth:email')), 'dean@demo.kz')
    await user.type(screen.getByLabelText(i18n.t('auth:password')), 'wrong')
    await user.click(screen.getByRole('button', { name: i18n.t('auth:signIn') }))
    expect(await screen.findByRole('alert')).toHaveTextContent(i18n.t('errors:codes.unauthorized'))
    expect(router.state.location.pathname).toBe('/login')
  })
})

describe('401 handling', () => {
  it('any 401 sends the user to /login', async () => {
    const { router } = renderApp('/student', { as: 'STUDENT' })
    expect(await screen.findByRole('heading', { name: homeTitle('STUDENT') })).toBeInTheDocument()
    server.use(
      http.get('*/api/v1/anything', () =>
        HttpResponse.json({ error: { code: 'unauthorized', message: 'x' } }, { status: 401 }),
      ),
    )
    await request('GET', '/api/v1/anything').catch(() => undefined)
    await waitFor(() => expect(router.state.location.pathname).toBe('/login'))
  })

  it('does not fire the handler when asked to skip it', async () => {
    let called = false
    setUnauthorizedHandler(() => {
      called = true
    })
    server.use(
      http.get('*/api/v1/probe', () =>
        HttpResponse.json({ error: { code: 'unauthorized', message: 'x' } }, { status: 401 }),
      ),
    )
    await request('GET', '/api/v1/probe', undefined, { skipUnauthorizedHandler: true }).catch(
      () => undefined,
    )
    expect(called).toBe(false)
  })
})
