import { http, HttpResponse } from 'msw'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { User } from '@/api/common'
import { request } from '@/api/client'
import { Toaster } from '@/components/ui/sonner'
import { I18nSync } from '@/app/I18nSync'
import { i18n } from '@/i18n'
import { demoUsers } from '@/mocks/data'
import { setSession } from '@/mocks/handlers/auth'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'
import { renderUi } from '@/test/renderUi'
import { LanguageSwitcher } from './LanguageSwitcher'

async function choose(language: string) {
  const user = userEvent.setup()
  await user.click(screen.getByRole('button', { name: i18n.t('language.label') }))
  await user.click(await screen.findByRole('menuitemradio', { name: language }))
}

describe('LanguageSwitcher', () => {
  it('changes the language and remembers it locally', async () => {
    renderUi(<LanguageSwitcher />)
    await choose('English')
    await waitFor(() => expect(i18n.language).toBe('en'))
    expect(localStorage.getItem('sps-lang')).toBe('en')
  })

  it('keeps <html lang> in sync with the language', async () => {
    renderUi(<LanguageSwitcher />)
    await choose('English')
    await waitFor(() => expect(document.documentElement.lang).toBe('en'))
  })

  it('reports a failed profile update', async () => {
    server.use(
      http.patch('*/api/v1/me', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    setSession(demoUsers.STUDENT)
    renderUi(
      <>
        <I18nSync />
        <Toaster />
        <LanguageSwitcher />
      </>,
    )
    await choose('English')
    expect(await screen.findByText(i18n.t('errors:codes.internal'))).toBeInTheDocument()
  })

  it('a signed-in user also saves it in the profile (PATCH /me)', async () => {
    setSession(demoUsers.STUDENT)
    renderUi(
      <>
        <I18nSync />
        <LanguageSwitcher />
      </>,
    )
    await choose('Қазақша')
    await waitFor(() => expect(i18n.language).toBe('kk'))
    await waitFor(async () => {
      const res = await request<{ user: User }>('GET', '/api/v1/me')
      expect(res.user.locale).toBe('kk')
    })
  })
})

describe('I18nSync', () => {
  it('the interface language follows the locale of the signed-in user', async () => {
    setSession({ ...demoUsers.DEAN, locale: 'kk' })
    renderApp('/dean')
    await waitFor(() => expect(i18n.language).toBe('kk'))
  })
})
