import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

afterEach(() => server.events.removeAllListeners())

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openPage(tab = '') {
  const view = renderApp(`/dean/structure${tab}`, { as: 'DEAN' })
  await screen.findByRole('heading', { name: t('dean:structure.title') })
  return view
}

const firstCells = () =>
  screen
    .getAllByRole('row')
    .slice(1)
    .map((r) => within(r).getAllByRole('cell')[0]!.textContent)

async function openMenu(user: ReturnType<typeof userEvent.setup>, name: string) {
  await user.click(
    await screen.findByRole('button', { name: `${t('dean:structure.actions.rowMenu')}: ${name}` }),
  )
}

async function confirmDelete(user: ReturnType<typeof userEvent.setup>, kind: string) {
  await user.click(
    await screen.findByRole('menuitem', { name: t('dean:structure.actions.delete') }),
  )
  const dialog = await screen.findByRole('alertdialog')
  await user.click(
    within(dialog).getByRole('button', { name: t(`dean:structure.${kind}.confirm.confirm`) }),
  )
}

describe('structure: groups', () => {
  it('creates a group with a course and an advisor', async () => {
    const user = userEvent.setup()
    await openPage()
    await screen.findByText('IS-23-1')
    await user.click(screen.getByRole('button', { name: t('dean:structure.groups.add') }))
    const dialog = await screen.findByRole('dialog')
    // an empty form is refused client-side
    await user.click(within(dialog).getByRole('button', { name: t('dean:structure.create') }))
    expect(await within(dialog).findAllByText(t('errors:fields.required'))).toHaveLength(2)

    await user.type(within(dialog).getByLabelText(/^Название/), 'IS-24-1')
    await user.click(within(dialog).getByRole('combobox', { name: /^Курс/ }))
    await user.click(await screen.findByRole('option', { name: '1' }))
    await user.click(within(dialog).getByRole('combobox', { name: /^Эдвайзер/ }))
    await user.click(await screen.findByRole('option', { name: /Абдрахманова/ }))
    await user.click(within(dialog).getByRole('button', { name: t('dean:structure.create') }))
    expect(await screen.findByText('IS-24-1')).toBeInTheDocument()
  })

  it('a duplicate name is a conflict toast and the dialog stays', async () => {
    const user = userEvent.setup()
    await openPage()
    await user.click(await screen.findByRole('button', { name: t('dean:structure.groups.add') }))
    const dialog = await screen.findByRole('dialog')
    await user.type(within(dialog).getByLabelText(/^Название/), 'IS-23-1')
    await user.click(within(dialog).getByRole('combobox', { name: /^Курс/ }))
    await user.click(await screen.findByRole('option', { name: '2' }))
    await user.click(within(dialog).getByRole('button', { name: t('dean:structure.create') }))
    expect(await screen.findByText(t('errors:codes.conflict'))).toBeInTheDocument()
    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })

  it('deleting a group with students names the blockers in a toast', async () => {
    const user = userEvent.setup()
    await openPage()
    await screen.findByText('IS-23-1')
    await openMenu(user, 'IS-23-1')
    await confirmDelete(user, 'groups')
    const toast = (await screen.findAllByText(/Удаление невозможно/))[0]!
    expect(toast.textContent).toContain(t('dean:structure.blockers.students'))
    expect(toast.textContent).toContain(t('dean:structure.blockers.offerings'))
    expect(screen.getByText('IS-23-1')).toBeInTheDocument()
  })
})

describe('structure: subjects', () => {
  it('deletes a subject without offerings and refuses one that is used', async () => {
    const user = userEvent.setup()
    await openPage('?tab=subjects')
    await screen.findByText('ETH')
    expect(firstCells()).toEqual(['ALG', 'DB', 'ETH'])

    await openMenu(user, 'ALG')
    await confirmDelete(user, 'subjects')
    expect((await screen.findAllByText(/Удаление невозможно/))[0]).toBeInTheDocument()
    expect(firstCells()).toContain('ALG')

    await openMenu(user, 'ETH')
    await confirmDelete(user, 'subjects')
    await waitFor(() => expect(firstCells()).toEqual(['ALG', 'DB']))
  })

  it('the credits field takes 1–10 only', async () => {
    const user = userEvent.setup()
    await openPage('?tab=subjects')
    await user.click(await screen.findByRole('button', { name: t('dean:structure.subjects.add') }))
    const dialog = await screen.findByRole('dialog')
    await user.type(within(dialog).getByLabelText(/^Код/), 'NEW')
    await user.type(within(dialog).getByLabelText(/^Название/), 'New subject')
    await user.type(within(dialog).getByLabelText(/^Кредиты/), '11')
    await user.click(within(dialog).getByRole('button', { name: t('dean:structure.create') }))
    expect(await within(dialog).findByText(t('errors:fields.out_of_range'))).toBeInTheDocument()
  })
})

describe('structure: semesters', () => {
  it('moves the current flag to another semester', async () => {
    const user = userEvent.setup()
    await openPage('?tab=semesters')
    await screen.findByText('2026 Spring')
    expect(screen.getAllByText(t('dean:structure.semesters.current'))).toHaveLength(1)
    await user.click(
      screen.getByRole('button', { name: t('dean:structure.semesters.makeCurrent') }),
    )
    // the badge moves: the old current semester now offers the switch
    await waitFor(() =>
      expect(
        within(screen.getByText('2026 Spring').closest('tr')!).getByText(
          t('dean:structure.semesters.current'),
        ),
      ).toBeInTheDocument(),
    )
    expect(screen.getAllByText(t('dean:structure.semesters.current'))).toHaveLength(1)
  })

  it('refuses to delete the current semester and names why', async () => {
    const user = userEvent.setup()
    await openPage('?tab=semesters')
    await screen.findByText('2026 Autumn')
    await openMenu(user, '2026 Autumn')
    await confirmDelete(user, 'semesters')
    const toast = (await screen.findAllByText(/Удаление невозможно/))[0]!
    expect(toast.textContent).toContain(t('dean:structure.blockers.current'))
  })

  it('an end date before the start is refused by the form', async () => {
    const user = userEvent.setup()
    await openPage('?tab=semesters')
    await user.click(await screen.findByRole('button', { name: t('dean:structure.semesters.add') }))
    const dialog = await screen.findByRole('dialog')
    await user.type(within(dialog).getByLabelText(/^Название/), '2027 Spring')
    await user.type(within(dialog).getByLabelText(/^Начало/), '2027-02-01')
    await user.type(within(dialog).getByLabelText(/^Конец/), '2027-01-01')
    await user.click(within(dialog).getByRole('button', { name: t('dean:structure.create') }))
    expect(await within(dialog).findByText(t('errors:fields.out_of_range'))).toBeInTheDocument()
  })
})

describe('structure: offerings', () => {
  const rows = () =>
    screen
      .getAllByRole('row')
      .slice(1)
      .map((r) => within(r).getAllByRole('cell')[1]!.textContent)

  it('filters by group', async () => {
    const user = userEvent.setup()
    await openPage('?tab=offerings')
    await screen.findByText('Databases')
    expect(rows()).toEqual(['IS-23-1', 'IS-23-2'])
    await user.click(
      screen.getByRole('combobox', { name: t('dean:structure.offerings.groupLabel') }),
    )
    await user.click(await screen.findByRole('option', { name: 'IS-23-2' }))
    await waitFor(() => expect(rows()).toEqual(['IS-23-2']))
  })

  it('creates an offering with the chosen references', async () => {
    const user = userEvent.setup()
    await openPage('?tab=offerings')
    await user.click(await screen.findByRole('button', { name: t('dean:structure.offerings.add') }))
    const dialog = await screen.findByRole('dialog')
    await user.click(within(dialog).getByRole('button', { name: t('dean:structure.create') }))
    expect(await within(dialog).findAllByText(t('errors:fields.required'))).toHaveLength(4)

    const pick = async (label: RegExp, option: RegExp) => {
      await user.click(within(dialog).getByRole('combobox', { name: label }))
      await user.click(await screen.findByRole('option', { name: option }))
    }
    await pick(/^Предмет/, /ETH/)
    await pick(/^Группа/, /IS-23-2/)
    await pick(/^Преподаватель/, /Ахметов/)
    await pick(/^Семестр/, /2026 Spring/)
    await user.click(within(dialog).getByRole('button', { name: t('dean:structure.create') }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(await screen.findByText('IT Ethics')).toBeInTheDocument()
  })

  it('a duplicate is a conflict, and grades block a delete', async () => {
    const user = userEvent.setup()
    await openPage('?tab=offerings')
    await user.click(await screen.findByRole('button', { name: t('dean:structure.offerings.add') }))
    const dialog = await screen.findByRole('dialog')
    const pick = async (label: RegExp, option: RegExp) => {
      await user.click(within(dialog).getByRole('combobox', { name: label }))
      await user.click(await screen.findByRole('option', { name: option }))
    }
    await pick(/^Предмет/, /ALG/)
    await pick(/^Группа/, /IS-23-1/)
    await pick(/^Преподаватель/, /Ахметов/)
    await pick(/^Семестр/, /2026 Autumn/)
    await user.click(within(dialog).getByRole('button', { name: t('dean:structure.create') }))
    expect((await screen.findAllByText(t('errors:codes.conflict')))[0]).toBeInTheDocument()
    await user.click(within(dialog).getByRole('button', { name: t('dean:structure.cancel') }))

    await openMenu(user, 'ALG · IS-23-1')
    await confirmDelete(user, 'offerings')
    const toast = (await screen.findAllByText(/Удаление невозможно/))[0]!
    expect(toast.textContent).toContain(t('dean:structure.blockers.grades'))
  })
})
