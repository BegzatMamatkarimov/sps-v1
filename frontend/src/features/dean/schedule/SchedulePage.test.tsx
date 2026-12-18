import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { scheduleDb } from '@/mocks/schedule'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openGroup(user: ReturnType<typeof userEvent.setup>, name = 'IS-23-1') {
  renderApp('/dean/schedule', { as: 'DEAN' })
  await screen.findByText(t('schedule:dean.pickFirst'))
  await user.click(screen.getByRole('combobox', { name: t('schedule:dean.pick.group') }))
  await user.click(await screen.findByRole('option', { name }))
}

const day = (n: number) =>
  screen.getByRole('heading', { name: t(`schedule:weekdays.${n}`) }).closest('section')!

async function fillTimes(dialog: HTMLElement, from: string, to: string) {
  const user = userEvent.setup()
  await user.type(
    within(dialog).getByLabelText(new RegExp(`^${t('schedule:dean.dialog.startsAt')}`)),
    from,
  )
  await user.type(
    within(dialog).getByLabelText(new RegExp(`^${t('schedule:dean.dialog.endsAt')}`)),
    to,
  )
}

async function pickOffering(user: ReturnType<typeof userEvent.setup>, dialog: HTMLElement) {
  await user.click(
    within(dialog).getByRole('combobox', { name: t('schedule:dean.dialog.offering') }),
  )
  await user.click(await screen.findByRole('option', { name: /Algorithms/ }))
}

describe('dean schedule editor', () => {
  it('asks for a group or a teacher first, then shows the pattern of the group', async () => {
    const user = userEvent.setup()
    await openGroup(user)
    expect(await screen.findByText('09:00–10:30')).toBeInTheDocument()
    expect(within(day(3)).getByText('11:00–12:30')).toBeInTheDocument()
    // the other group's lesson is not part of this view
    expect(screen.queryByText('B-204')).toBeNull()
  })

  it('switches to the teacher view, which shows the lessons of every group', async () => {
    const user = userEvent.setup()
    renderApp('/dean/schedule', { as: 'DEAN' })
    await screen.findByText(t('schedule:dean.pickFirst'))
    await user.click(screen.getByRole('button', { name: t('schedule:dean.byTeacher') }))
    await user.click(screen.getByRole('combobox', { name: t('schedule:dean.pick.teacher') }))
    await user.click(
      await screen.findByRole('option', { name: /Нурлан|Teacher|Преподаватель|Demo/i }),
    )
    expect(await screen.findByText('B-204')).toBeInTheDocument()
    expect(screen.getAllByText('A-101')).toHaveLength(2)
  })

  it('adds a lesson to the chosen day and sends the typed payload', async () => {
    const user = userEvent.setup()
    await openGroup(user)
    await screen.findByText('09:00–10:30')
    await user.click(
      screen.getByRole('button', {
        name: t('schedule:dean.addTo', { day: t('schedule:weekdays.5') }),
      }),
    )
    const dialog = await screen.findByRole('dialog')
    await pickOffering(user, dialog)
    await fillTimes(dialog, '14:00', '15:30')
    await user.type(within(dialog).getByLabelText(t('schedule:dean.dialog.room')), 'C-301')
    await user.click(within(dialog).getByRole('button', { name: t('schedule:dean.save') }))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    expect(within(day(5)).getByText('14:00–15:30')).toBeInTheDocument()
    const added = scheduleDb.all().find((s) => s.room === 'C-301')
    expect(added).toMatchObject({
      weekday: 5,
      startsAt: '14:00',
      endsAt: '15:30',
      offeringId: 'off-alg',
    })
  })

  it('shows an overlap inside the dialog and keeps it open', async () => {
    const user = userEvent.setup()
    await openGroup(user)
    await screen.findByText('09:00–10:30')
    await user.click(
      screen.getByRole('button', {
        name: t('schedule:dean.addTo', { day: t('schedule:weekdays.1') }),
      }),
    )
    const dialog = await screen.findByRole('dialog')
    await pickOffering(user, dialog)
    await fillTimes(dialog, '10:00', '11:00') // overlaps 09:00–10:30 of the same group and teacher
    await user.type(within(dialog).getByLabelText(t('schedule:dean.dialog.room')), 'a-101') // same room, other case
    await user.click(within(dialog).getByRole('button', { name: t('schedule:dean.save') }))
    const alert = await within(dialog).findByRole('alert')
    for (const kind of ['group', 'teacher', 'room']) {
      expect(alert).toHaveTextContent(t(`schedule:dean.overlap.${kind}`))
    }
    expect(scheduleDb.all()).toHaveLength(3)
  })

  it('lets a lesson start where another one ends', async () => {
    const user = userEvent.setup()
    await openGroup(user)
    await screen.findByText('09:00–10:30')
    await user.click(
      screen.getByRole('button', {
        name: t('schedule:dean.addTo', { day: t('schedule:weekdays.1') }),
      }),
    )
    const dialog = await screen.findByRole('dialog')
    await pickOffering(user, dialog)
    await fillTimes(dialog, '10:30', '12:00')
    await user.click(within(dialog).getByRole('button', { name: t('schedule:dean.save') }))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    expect(within(day(1)).getByText('10:30–12:00')).toBeInTheDocument()
  })

  it('refuses an empty form and an end before the start without a request', async () => {
    const user = userEvent.setup()
    await openGroup(user)
    await screen.findByText('09:00–10:30')
    await user.click(
      screen.getByRole('button', {
        name: t('schedule:dean.addTo', { day: t('schedule:weekdays.4') }),
      }),
    )
    const dialog = await screen.findByRole('dialog')
    await user.click(within(dialog).getByRole('button', { name: t('schedule:dean.save') }))
    expect(
      (await within(dialog).findAllByText(t('errors:fields.required'))).length,
    ).toBeGreaterThanOrEqual(3)
    await pickOffering(user, dialog)
    await fillTimes(dialog, '12:00', '11:00')
    await user.click(within(dialog).getByRole('button', { name: t('schedule:dean.save') }))
    expect(await within(dialog).findByText(t('errors:fields.out_of_range'))).toBeInTheDocument()
    expect(scheduleDb.all()).toHaveLength(3)
  })

  it('deletes a lesson after a confirmation', async () => {
    const user = userEvent.setup()
    await openGroup(user)
    await screen.findByText('09:00–10:30')
    await user.click(
      screen.getByRole('button', {
        name: new RegExp(`${t('dean:structure.actions.rowMenu')}: .* 09:00`),
      }),
    )
    await user.click(
      await screen.findByRole('menuitem', { name: t('dean:structure.actions.delete') }),
    )
    const confirm = await screen.findByRole('alertdialog')
    await user.click(
      within(confirm).getByRole('button', { name: t('schedule:dean.confirm.confirm') }),
    )
    await waitFor(() => expect(scheduleDb.all().some((s) => s.id === 'slot-1')).toBe(false))
    await waitFor(() => expect(screen.queryByText('09:00–10:30')).toBeNull())
  })
})

describe('dean schedule: editing and failures', () => {
  const menuOf = (time: string) =>
    screen.getByRole('button', {
      name: new RegExp(`${t('dean:structure.actions.rowMenu')}: .* ${time}`),
    })

  it('edits a lesson: the lesson itself is not an overlap, the room can be cleared', async () => {
    const user = userEvent.setup()
    await openGroup(user)
    await screen.findByText('09:00–10:30')
    await user.click(menuOf('09:00'))
    await user.click(
      await screen.findByRole('menuitem', { name: t('dean:structure.actions.edit') }),
    )
    const dialog = await screen.findByRole('dialog')
    // the same time as before is fine: the slot is excluded from its own overlap check
    await user.clear(within(dialog).getByLabelText(t('schedule:dean.dialog.room')))
    await user.click(within(dialog).getByRole('button', { name: t('schedule:dean.save') }))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    expect(scheduleDb.all().find((s) => s.id === 'slot-1')?.room).toBeNull()
  })

  it('an edit into the time of another lesson shows the overlap in the dialog', async () => {
    const user = userEvent.setup()
    await openGroup(user)
    await screen.findByText('09:00–10:30')
    await user.click(menuOf('09:00'))
    await user.click(
      await screen.findByRole('menuitem', { name: t('dean:structure.actions.edit') }),
    )
    const dialog = await screen.findByRole('dialog')
    await user.click(
      within(dialog).getByRole('combobox', { name: t('schedule:dean.dialog.weekday') }),
    )
    await user.click(await screen.findByRole('option', { name: t('schedule:weekdays.3') })) // slot-2: Wed 11:00-12:30
    fireEvent.change(within(dialog).getByLabelText(/^Начало/), { target: { value: '12:00' } })
    fireEvent.change(within(dialog).getByLabelText(/^Конец/), { target: { value: '13:00' } })
    await user.click(within(dialog).getByRole('button', { name: t('schedule:dean.save') }))
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      t('schedule:dean.overlap.group'),
    )
    expect(scheduleDb.all().find((s) => s.id === 'slot-1')).toMatchObject({
      weekday: 1,
      startsAt: '09:00',
    })
  })

  it('shows an error state when a list fails and retries', async () => {
    let fail = true
    server.use(
      http.get('*/api/v1/dean/groups', () =>
        fail
          ? HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 })
          : HttpResponse.json({ items: [] }),
      ),
    )
    const user = userEvent.setup()
    renderApp('/dean/schedule', { as: 'DEAN' })
    const retry = await screen.findByRole('button', { name: t('common:retry') })
    fail = false
    await user.click(retry)
    expect(await screen.findByText(t('schedule:dean.pickFirst'))).toBeInTheDocument()
  })
})

describe('schedule admin access', () => {
  it('is closed to the other roles', async () => {
    renderApp('/dean/schedule', { as: 'TEACHER' })
    expect(await screen.findByText(t('errors:page403.title'))).toBeInTheDocument()
  })
})
