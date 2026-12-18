import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AdminUserCreate, AdminUserUpdate } from '@/api/admin.types'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

afterEach(() => {
  server.events.removeAllListeners()
  vi.restoreAllMocks()
})

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openPage() {
  const view = renderApp('/dean/users', { as: 'DEAN' })
  await screen.findByRole('heading', { name: t('dean:users.title') })
  await screen.findByText('Айбек Серикович Омаров')
  return view
}

const names = () =>
  screen
    .getAllByRole('row')
    .slice(1)
    .map((r) => within(r).getAllByRole('cell')[0]!.textContent)

async function openMenu(user: ReturnType<typeof userEvent.setup>, name: string) {
  await user.click(
    screen.getByRole('button', { name: `${t('dean:users.columns.actions')}: ${name}` }),
  )
}

describe('dean users', () => {
  it('lists the accounts and filters by role, search and status', async () => {
    const user = userEvent.setup()
    await openPage()
    expect(names()).toHaveLength(6)

    await user.click(screen.getByRole('combobox', { name: t('dean:users.roleLabel') }))
    await user.click(await screen.findByRole('option', { name: t('common:roles.STUDENT') }))
    await waitFor(() => expect(names()).toHaveLength(2))

    await user.click(screen.getByRole('combobox', { name: t('dean:users.roleLabel') }))
    await user.click(await screen.findByRole('option', { name: t('dean:users.roleAll') }))
    await user.click(screen.getByRole('combobox', { name: t('dean:users.statusLabel') }))
    await user.click(await screen.findByRole('option', { name: t('dean:users.statusInactive') }))
    await waitFor(() => expect(names()).toEqual(['Рустем Болатович Касенов']))
    expect(screen.getByText(t('dean:users.status.inactive'))).toBeInTheDocument()

    await user.type(screen.getByLabelText(t('dean:users.searchLabel')), 'nobody')
    expect(await screen.findByText(t('dean:users.empty'))).toBeInTheDocument()
  })

  it('creates a student and shows the one-time password', async () => {
    const user = userEvent.setup()
    const sent: AdminUserCreate[] = []
    server.use(
      http.post('*/api/v1/dean/users', async ({ request }) => {
        const body = (await request.json()) as AdminUserCreate
        sent.push(body)
        return HttpResponse.json(
          { user: { id: 'new', isActive: true, ...body }, password: 'Abc123-Xyz789' },
          { status: 201 },
        )
      }),
    )
    await openPage()
    await user.click(screen.getByRole('button', { name: t('dean:users.add') }))
    const dialog = await screen.findByRole('dialog')
    // the group fields appear only for a student
    expect(within(dialog).queryByLabelText(/^Номер студента/)).not.toBeInTheDocument()
    await user.click(within(dialog).getByRole('combobox', { name: /^Роль/ }))
    await user.click(await screen.findByRole('option', { name: t('common:roles.STUDENT') }))
    await user.type(within(dialog).getByLabelText(/^ФИО/), 'Новый Студент')
    await user.type(within(dialog).getByLabelText(/^Email/), 'New.Student@demo.kz')

    // a student without a group is refused by the form, nothing is sent
    await user.click(within(dialog).getByRole('button', { name: t('dean:users.dialog.create') }))
    expect(await within(dialog).findAllByText(t('errors:fields.required'))).toHaveLength(2)
    expect(sent).toHaveLength(0)

    await user.click(within(dialog).getByRole('combobox', { name: /^Группа/ }))
    await user.click(await screen.findByRole('option', { name: 'IS-23-1' }))
    await user.type(within(dialog).getByLabelText(/^Номер студента/), 'S-900')
    await user.click(within(dialog).getByRole('button', { name: t('dean:users.dialog.create') }))

    const pw = await screen.findByRole('dialog', { name: t('dean:users.password.title') })
    expect(within(pw).getByText('Abc123-Xyz789')).toBeInTheDocument()
    expect(sent).toEqual([
      {
        email: 'new.student@demo.kz',
        fullName: 'Новый Студент',
        role: 'STUDENT',
        groupId: 'g-is-23-1',
        studentNumber: 'S-900',
      },
    ])
    await user.click(within(pw).getByRole('button', { name: t('dean:users.password.close') }))
    expect(screen.queryByText('Abc123-Xyz789')).not.toBeInTheDocument()
  })

  it('shows a duplicate email as a toast and keeps the dialog', async () => {
    const user = userEvent.setup()
    await openPage()
    await user.click(screen.getByRole('button', { name: t('dean:users.add') }))
    const dialog = await screen.findByRole('dialog')
    await user.click(within(dialog).getByRole('combobox', { name: /^Роль/ }))
    await user.click(await screen.findByRole('option', { name: t('common:roles.TEACHER') }))
    await user.type(within(dialog).getByLabelText(/^ФИО/), 'Дубликат')
    await user.type(within(dialog).getByLabelText(/^Email/), 'teacher@demo.kz')
    await user.click(within(dialog).getByRole('button', { name: t('dean:users.dialog.create') }))
    expect(await screen.findByText(t('errors:codes.conflict'))).toBeInTheDocument()
    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })

  it('edits the name without a role in the body', async () => {
    const user = userEvent.setup()
    const sent: AdminUserUpdate[] = []
    server.use(
      http.patch('*/api/v1/dean/users/:id', async ({ request }) => {
        sent.push((await request.json()) as AdminUserUpdate)
        return HttpResponse.json({ id: 'x' })
      }),
    )
    await openPage()
    await openMenu(user, 'Айбек Серикович Омаров')
    await user.click(await screen.findByRole('menuitem', { name: t('dean:users.actions.edit') }))
    const dialog = await screen.findByRole('dialog')
    expect(within(dialog).getByRole('combobox', { name: /^Роль/ })).toBeDisabled()
    const name = within(dialog).getByLabelText(/^ФИО/)
    await user.clear(name)
    await user.type(name, 'Айбек Омаров')
    await user.click(within(dialog).getByRole('button', { name: t('dean:users.dialog.save') }))
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]).toEqual({
      email: 'aibek@demo.kz',
      fullName: 'Айбек Омаров',
      isActive: true,
      groupId: 'g-is-23-1',
      studentNumber: '2023-102',
    })
  })

  it('deactivates after a confirmation, and not oneself', async () => {
    const user = userEvent.setup()
    await openPage()
    await openMenu(user, 'Ержан Муратович Бекмухамедов')
    expect(
      await screen.findByRole('menuitem', { name: t('dean:users.actions.deactivate') }),
    ).toHaveAttribute('aria-disabled', 'true')
    await user.keyboard('{Escape}')

    await openMenu(user, 'Айбек Серикович Омаров')
    await user.click(
      await screen.findByRole('menuitem', { name: t('dean:users.actions.deactivate') }),
    )
    const confirm = await screen.findByRole('alertdialog')
    await user.click(
      within(confirm).getByRole('button', { name: t('dean:users.confirm.deactivate.confirm') }),
    )
    const row = (await screen.findByText('Айбек Серикович Омаров')).closest('tr')!
    await waitFor(() =>
      expect(within(row).getByText(t('dean:users.status.inactive'))).toBeInTheDocument(),
    )
  })

  it('a password reset shows the new password once and can copy it', async () => {
    const user = userEvent.setup()
    const write = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText: write },
      configurable: true,
    })
    await openPage()
    await openMenu(user, 'Данияр Нурланович Ахметов')
    await user.click(
      await screen.findByRole('menuitem', { name: t('dean:users.actions.resetPassword') }),
    )
    const confirm = await screen.findByRole('alertdialog')
    await user.click(
      within(confirm).getByRole('button', { name: t('dean:users.confirm.reset.confirm') }),
    )
    const pw = await screen.findByRole('dialog', { name: t('dean:users.password.title') })
    expect(within(pw).getByText('Reset-pass-2027')).toBeInTheDocument()
    await user.click(within(pw).getByRole('button', { name: t('dean:users.password.copy') }))
    expect(write).toHaveBeenCalledWith('Reset-pass-2027')
    expect(await within(pw).findByText(t('dean:users.password.copied'))).toBeInTheDocument()
  })
})
