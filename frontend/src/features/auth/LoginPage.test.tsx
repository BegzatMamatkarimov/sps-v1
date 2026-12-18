import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string) => i18n.t(key)
const email = () => screen.findByLabelText(t('auth:email'))
const password = () => screen.getByLabelText(t('auth:password'))
const submit = () => screen.getByRole('button', { name: t('auth:signIn') })

describe('login page', () => {
  afterEach(() => vi.unstubAllEnvs())

  it('shows the demo account chips by default', async () => {
    vi.stubEnv('VITE_DEMO_ACCOUNTS', '')
    renderApp('/login')
    await email()
    expect(screen.getByText(t('auth:demoAccounts'))).toBeInTheDocument()
  })

  it('hides the demo account chips when VITE_DEMO_ACCOUNTS=false', async () => {
    vi.stubEnv('VITE_DEMO_ACCOUNTS', 'false')
    renderApp('/login')
    await email()
    expect(screen.queryByText(t('auth:demoAccounts'))).not.toBeInTheDocument()
  })

  it('shows required messages for empty fields and does not call the API', async () => {
    let called = false
    server.use(
      http.post('*/api/v1/auth/login', () => {
        called = true
        return HttpResponse.json({})
      }),
    )
    renderApp('/login')
    await email()
    await userEvent.click(submit())
    const messages = await screen.findAllByText(t('errors:fields.required'))
    expect(messages).toHaveLength(2)
    expect(called).toBe(false)
  })

  it('validates the email format', async () => {
    const user = userEvent.setup()
    renderApp('/login')
    await user.type(await email(), 'not-an-email')
    await user.type(password(), 'secret')
    await user.click(submit())
    expect(await screen.findByText(t('errors:fields.invalid'))).toBeInTheDocument()
    expect(await email()).toHaveAttribute('aria-invalid', 'true')
  })

  it('the demo chips fill email and password', async () => {
    const user = userEvent.setup()
    renderApp('/login')
    await email()
    await user.click(screen.getByRole('button', { name: t('common:roles.ADVISOR') }))
    expect(await email()).toHaveValue('advisor@demo.kz')
    expect(password()).toHaveValue('demo1234')
  })

  it('a demo chip and Enter sign in and open the role home', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/login')
    await email()
    await user.click(screen.getByRole('button', { name: t('common:roles.TEACHER') }))
    await user.type(password(), '{Enter}') // Enter submits
    await waitFor(() => expect(router.state.location.pathname).toBe('/teacher'))
  })

  it('wrong credentials show the error above the button', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/login')
    await user.type(await email(), 'dean@demo.kz')
    await user.type(password(), 'wrong-password')
    await user.click(submit())
    expect(await screen.findByRole('alert')).toHaveTextContent(t('errors:codes.unauthorized'))
    expect(router.state.location.pathname).toBe('/login')
  })

  it('the rate limit shows its own text', async () => {
    server.use(
      http.post('*/api/v1/auth/login', () =>
        HttpResponse.json({ error: { code: 'rate_limited', message: 'x' } }, { status: 429 }),
      ),
    )
    const user = userEvent.setup()
    renderApp('/login')
    await user.type(await email(), 'dean@demo.kz')
    await user.type(password(), 'whatever')
    await user.click(submit())
    expect(await screen.findByRole('alert')).toHaveTextContent(t('errors:codes.rate_limited'))
  })

  it('server field errors (422) appear under the fields', async () => {
    server.use(
      http.post('*/api/v1/auth/login', () =>
        HttpResponse.json(
          { error: { code: 'validation', message: 'x', fields: { password: 'too_long' } } },
          { status: 422 },
        ),
      ),
    )
    const user = userEvent.setup()
    renderApp('/login')
    await user.type(await email(), 'dean@demo.kz')
    await user.type(password(), 'x')
    await user.click(submit())
    expect(await screen.findByText(t('errors:fields.too_long'))).toBeInTheDocument()
  })

  it('the eye button toggles password visibility', async () => {
    const user = userEvent.setup()
    renderApp('/login')
    await email()
    expect(password()).toHaveAttribute('type', 'password')
    await user.click(screen.getByRole('button', { name: t('auth:showPassword') }))
    expect(password()).toHaveAttribute('type', 'text')
    await user.click(screen.getByRole('button', { name: t('auth:hidePassword') }))
    expect(password()).toHaveAttribute('type', 'password')
  })

  it('the submit button is disabled while the request is pending', async () => {
    server.use(http.post('*/api/v1/auth/login', () => new Promise(() => {})))
    const user = userEvent.setup()
    renderApp('/login')
    await user.type(await email(), 'dean@demo.kz')
    await user.type(password(), 'demo1234')
    await user.click(submit())
    await waitFor(() => expect(submit()).toBeDisabled())
  })

  it('after signing in goes back to a page of the own role', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/student/grades') // not built yet: the route is a 404, but the intent is kept
    await email()
    await user.click(screen.getByRole('button', { name: t('common:roles.STUDENT') }))
    await user.click(submit())
    await waitFor(() => expect(router.state.location.pathname).toBe('/student/grades'))
  })

  it('does not return to a page of another role (that would be a 403)', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/teacher')
    await email()
    await user.click(screen.getByRole('button', { name: t('common:roles.STUDENT') }))
    await user.click(submit())
    await waitFor(() => expect(router.state.location.pathname).toBe('/student'))
  })
})
