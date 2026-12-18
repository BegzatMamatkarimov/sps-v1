import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeAll, describe, expect, it } from 'vitest'
import { request } from '@/api/client'
import type { User } from '@/api/common'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string) => i18n.t(key)

beforeAll(async () => {
  await i18n.loadNamespaces('profile')
})

async function openProfile(as: 'STUDENT' | 'DEAN' = 'STUDENT') {
  const view = renderApp('/profile', { as })
  await screen.findByRole('heading', { name: t('profile:title') })
  return view
}

const current = () => screen.getByLabelText(t('profile:password.current'))
const next = () => screen.getByLabelText(t('profile:password.new'))
const repeat = () => screen.getByLabelText(t('profile:password.repeat'))
const submit = () => screen.getByRole('button', { name: t('profile:password.submit') })

describe('account card', () => {
  it('shows group and student number to a student', async () => {
    await openProfile('STUDENT')
    expect(screen.getByText('IS-23-1')).toBeInTheDocument()
    expect(screen.getByText('2023-101')).toBeInTheDocument()
    expect(screen.getByText('student@demo.kz')).toBeInTheDocument()
  })

  it('does not show them to a dean', async () => {
    await openProfile('DEAN')
    expect(screen.queryByText(t('profile:account.group'))).toBeNull()
    expect(screen.queryByText(t('profile:account.studentNumber'))).toBeNull()
  })

  it('has the profile breadcrumb', async () => {
    await openProfile()
    expect(await screen.findAllByText(t('nav:profile'))).not.toHaveLength(0)
  })
})

describe('password form', () => {
  it('requires every field', async () => {
    await openProfile()
    await userEvent.click(submit())
    expect(await screen.findAllByText(t('errors:fields.required'))).toHaveLength(3)
  })

  it('requires at least 8 characters', async () => {
    const user = userEvent.setup()
    await openProfile()
    await user.type(current(), 'demo1234')
    await user.type(next(), 'short')
    await user.type(repeat(), 'short')
    await user.click(submit())
    expect(await screen.findByText(t('errors:fields.too_short'))).toBeInTheDocument()
  })

  it('requires the repeat to match', async () => {
    const user = userEvent.setup()
    await openProfile()
    await user.type(current(), 'demo1234')
    await user.type(next(), 'newpassword1')
    await user.type(repeat(), 'newpassword2')
    await user.click(submit())
    expect(await screen.findByText(t('errors:fields.mismatch'))).toBeInTheDocument()
  })

  it('success: sends the payload, shows a toast and clears the form', async () => {
    let body: unknown
    server.use(
      http.post('*/api/v1/me/password', async ({ request: r }) => {
        body = await r.json()
        return new HttpResponse(null, { status: 204 })
      }),
    )
    const user = userEvent.setup()
    await openProfile()
    await user.type(current(), 'demo1234')
    await user.type(next(), 'newpassword1')
    await user.type(repeat(), 'newpassword1')
    await user.click(submit())
    expect(await screen.findByText(t('profile:password.changed'))).toBeInTheDocument()
    expect(body).toEqual({ currentPassword: 'demo1234', newPassword: 'newpassword1' })
    await waitFor(() => expect(current()).toHaveValue(''))
    expect(next()).toHaveValue('')
    expect(repeat()).toHaveValue('')
  })

  it('a wrong current password is reported under that field', async () => {
    const user = userEvent.setup()
    await openProfile()
    await user.type(current(), 'not-the-password')
    await user.type(next(), 'newpassword1')
    await user.type(repeat(), 'newpassword1')
    await user.click(submit())
    expect(await screen.findByText(t('profile:password.wrongCurrent'))).toBeInTheDocument()
  })
})

describe('preferences', () => {
  it('changing the language saves it in the profile and shows a toast', async () => {
    const user = userEvent.setup()
    await openProfile()
    await user.click(screen.getByRole('combobox', { name: t('profile:preferences.language') }))
    await user.click(await screen.findByRole('option', { name: 'Қазақша' }))
    expect(await screen.findByText(t('common:saved'))).toBeInTheDocument()
    await waitFor(async () => {
      const res = await request<{ user: User }>('GET', '/api/v1/me')
      expect(res.user.locale).toBe('kk')
    })
  })

  it('changing the theme applies it', async () => {
    const user = userEvent.setup()
    await openProfile()
    await user.click(screen.getByRole('combobox', { name: t('profile:preferences.theme') }))
    await user.click(await screen.findByRole('option', { name: t('common:theme.dark') }))
    await waitFor(() => expect(document.documentElement.classList.contains('dark')).toBe(true))
    expect(localStorage.getItem('sps-theme')).toBe('dark')
  })
})
