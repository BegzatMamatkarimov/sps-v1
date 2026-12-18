import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it } from 'vitest'
import type { EventInput } from '@/api/events.types'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

afterEach(() => server.events.removeAllListeners())

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)
const d = (key: string) => t(`events:dialog.${key}`)

async function openPage() {
  const view = renderApp('/dean/events', { as: 'DEAN' })
  await screen.findByRole('heading', { name: t('events:title') })
  await screen.findByText('Steppe Hack 2027')
  return view
}

const titles = () =>
  screen
    .getAllByRole('row')
    .slice(1)
    .map((r) => within(r).getAllByRole('cell')[0]!.textContent)
const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
const field = (label: string) => screen.getByLabelText(new RegExp(`^${escape(label)}( \\*)?$`))

async function openCreate(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole('button', { name: t('events:add') }))
  return screen.findByRole('dialog')
}

async function pickType(
  user: ReturnType<typeof userEvent.setup>,
  dialog: HTMLElement,
  type: string,
) {
  await user.click(within(dialog).getByRole('combobox', { name: new RegExp(`^${d('type')}`) }))
  await user.click(await screen.findByRole('option', { name: t(`enums:eventType.${type}`) }))
}

function captureCreate() {
  const sent: EventInput[] = []
  server.use(
    http.post('*/api/v1/events', async ({ request }) => {
      const body = (await request.json()) as EventInput
      sent.push(body)
      return HttpResponse.json(
        { ...body, id: 'new', description: body.description ?? '', tags: body.tags },
        { status: 201 },
      )
    }),
  )
  return sent
}

describe('dean events: list', () => {
  it('shows the upcoming events by default and the past ones on the other tab', async () => {
    const user = userEvent.setup()
    await openPage()
    expect(titles()).toHaveLength(6)
    expect(titles()[0]).toBe('Careers in IT: Open Day') // soonest first
    await user.click(screen.getByRole('button', { name: t('events:tabs.past') }))
    expect(await screen.findByText('Silk Road Data Challenge')).toBeInTheDocument()
    expect(titles()).toHaveLength(4)
  })

  it('the search narrows the list', async () => {
    const user = userEvent.setup()
    await openPage()
    await user.type(screen.getByRole('searchbox', { name: t('events:search') }), 'steppe')
    await waitFor(() => expect(titles()).toEqual(['Steppe Hack 2027']))
    await user.clear(screen.getByRole('searchbox', { name: t('events:search') }))
    await waitFor(() => expect(titles()).toHaveLength(6))
  })

  it('shows format (online or city) and the registration deadline', async () => {
    await openPage()
    const online = screen.getByText('Qazaq AI Sprint').closest('tr')!
    expect(within(online).getByText(t('events:format.online'))).toBeInTheDocument()
    const hack = screen.getByText('Steppe Hack 2027').closest('tr')!
    expect(within(hack).getByText('Astana')).toBeInTheDocument()
  })

  it('shows an empty state for a search without results', async () => {
    const user = userEvent.setup()
    await openPage()
    await user.type(screen.getByRole('searchbox', { name: t('events:search') }), 'zzzz-nothing')
    expect(await screen.findByText(t('events:empty'))).toBeInTheDocument()
  })
})

describe('event dialog: validation', () => {
  it('requires the type, title, organizer and dates', async () => {
    const user = userEvent.setup()
    await openPage()
    const dialog = await openCreate(user)
    await user.click(within(dialog).getByRole('button', { name: d('save') }))
    expect(await within(dialog).findAllByText(t('errors:fields.required'))).toHaveLength(5)
  })

  it('the online switch hides the city', async () => {
    const user = userEvent.setup()
    await openPage()
    const dialog = await openCreate(user)
    expect(within(dialog).getByLabelText(d('city'))).toBeInTheDocument()
    await user.click(within(dialog).getByRole('switch', { name: d('online') }))
    expect(within(dialog).queryByLabelText(d('city'))).toBeNull()
    await user.click(within(dialog).getByRole('switch', { name: d('online') }))
    expect(within(dialog).getByLabelText(d('city'))).toBeInTheDocument()
  })

  it('the end date cannot be before the start date', async () => {
    const user = userEvent.setup()
    await openPage()
    const dialog = await openCreate(user)
    fireEvent.change(field(d('startDate')), { target: { value: '2027-03-10' } })
    fireEvent.change(field(d('endDate')), { target: { value: '2027-03-09' } })
    await user.click(within(dialog).getByRole('button', { name: d('save') }))
    expect(await within(dialog).findByText(t('errors:fields.out_of_range'))).toBeInTheDocument()
  })

  it('the registration deadline cannot be after the start date', async () => {
    const user = userEvent.setup()
    await openPage()
    const dialog = await openCreate(user)
    fireEvent.change(field(d('startDate')), { target: { value: '2027-03-10' } })
    fireEvent.change(field(d('endDate')), { target: { value: '2027-03-11' } })
    fireEvent.change(field(d('deadline')), { target: { value: '2027-03-12' } })
    await user.click(within(dialog).getByRole('button', { name: d('save') }))
    const errs = await within(dialog).findAllByText(t('errors:fields.out_of_range'))
    expect(errs).toHaveLength(1)
  })

  it('the link must be https and at most 8 tags fit', async () => {
    const user = userEvent.setup()
    await openPage()
    const dialog = await openCreate(user)
    await user.type(field(d('url')), 'http://example.com')
    const tags = within(dialog).getByRole('textbox', { name: d('tags') })
    await user.type(
      tags,
      '1{Enter}2{Enter}3{Enter}4{Enter}5{Enter}6{Enter}7{Enter}8{Enter}9{Enter}',
    )
    expect(within(dialog).getAllByRole('listitem')).toHaveLength(8) // the ninth is refused
    expect(tags).toBeDisabled()
    await user.click(within(dialog).getByRole('button', { name: d('save') }))
    expect(await within(dialog).findByText(t('errors:fields.invalid'))).toBeInTheDocument()
  })
})

describe('event dialog: save', () => {
  it('sends the right payload for a new event and shows it afterwards', async () => {
    const sent = captureCreate()
    const user = userEvent.setup()
    await openPage()
    const dialog = await openCreate(user)
    await pickType(user, dialog, 'HACKATHON')
    await user.type(field(d('name')), '  New hack  ')
    await user.type(field(d('organizer')), 'Org')
    fireEvent.change(field(d('startDate')), { target: { value: '2027-03-10' } })
    fireEvent.change(field(d('endDate')), { target: { value: '2027-03-11' } })
    fireEvent.change(field(d('deadline')), { target: { value: '2027-03-01' } })
    await user.type(field(d('city')), 'Astana')
    await user.type(field(d('url')), 'https://hack.example.kz')
    await user.type(
      within(dialog).getByRole('textbox', { name: d('tags') }),
      'ai{Enter}teams{Enter}',
    )
    await user.click(within(dialog).getByRole('button', { name: d('save') }))
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]).toEqual({
      type: 'HACKATHON',
      title: 'New hack',
      organizer: 'Org',
      startDate: '2027-03-10',
      endDate: '2027-03-11',
      registrationDeadline: '2027-03-01',
      url: 'https://hack.example.kz',
      tags: ['ai', 'teams'],
      isOnline: false,
      city: 'Astana',
    })
    expect(await screen.findByText(t('events:created'))).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
  })

  it('an online event is sent without a city', async () => {
    const sent = captureCreate()
    const user = userEvent.setup()
    await openPage()
    const dialog = await openCreate(user)
    await pickType(user, dialog, 'CONFERENCE')
    await user.type(field(d('name')), 'Webinar')
    await user.type(field(d('organizer')), 'Org')
    await user.type(field(d('city')), 'Astana') // typed, then the switch hides it
    await user.click(within(dialog).getByRole('switch', { name: d('online') }))
    fireEvent.change(field(d('startDate')), { target: { value: '2027-03-10' } })
    fireEvent.change(field(d('endDate')), { target: { value: '2027-03-10' } })
    await user.click(within(dialog).getByRole('button', { name: d('save') }))
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]).toMatchObject({ isOnline: true })
    expect(sent[0]).not.toHaveProperty('city')
  })

  it('edits an existing event with the whole object', async () => {
    let patched: EventInput | undefined
    server.events.on('request:start', async ({ request }) => {
      if (request.method === 'PATCH') patched = (await request.clone().json()) as EventInput
    })
    const user = userEvent.setup()
    await openPage()
    await user.click(screen.getByRole('button', { name: new RegExp('Steppe Hack 2027') }))
    await user.click(await screen.findByRole('menuitem', { name: t('events:edit') }))
    const dialog = await screen.findByRole('dialog')
    expect(field(d('name'))).toHaveValue('Steppe Hack 2027')
    await user.clear(field(d('name')))
    await user.type(field(d('name')), 'Renamed')
    await user.click(within(dialog).getByRole('button', { name: d('save') }))
    await waitFor(() => expect(patched).toBeDefined())
    expect(patched).toMatchObject({
      title: 'Renamed',
      organizer: 'IT Union of Kazakhstan',
      city: 'Astana',
      type: 'HACKATHON',
    })
    expect(await screen.findByText('Renamed')).toBeInTheDocument()
  })

  it('shows the errors of the server (422) in the form', async () => {
    server.use(
      http.post('*/api/v1/events', () =>
        HttpResponse.json(
          { error: { code: 'validation', message: 'x', fields: { title: 'too_long' } } },
          { status: 422 },
        ),
      ),
    )
    const user = userEvent.setup()
    await openPage()
    const dialog = await openCreate(user)
    await pickType(user, dialog, 'OTHER')
    await user.type(field(d('name')), 'T')
    await user.type(field(d('organizer')), 'O')
    fireEvent.change(field(d('startDate')), { target: { value: '2027-03-10' } })
    fireEvent.change(field(d('endDate')), { target: { value: '2027-03-10' } })
    await user.click(within(dialog).getByRole('button', { name: d('save') }))
    expect(await within(dialog).findByText(t('errors:fields.too_long'))).toBeInTheDocument()
  })
})

describe('delete', () => {
  it('asks for a confirmation; cancel keeps the event, confirm removes it', async () => {
    const user = userEvent.setup()
    await openPage()
    const kebab = () => screen.getByRole('button', { name: new RegExp('Careers in IT') })
    await user.click(kebab())
    await user.click(await screen.findByRole('menuitem', { name: t('events:delete') }))
    await user.click(
      within(await screen.findByRole('alertdialog')).getByRole('button', {
        name: t('common:cancel'),
      }),
    )
    expect(titles()).toContain('Careers in IT: Open Day')

    await user.click(kebab())
    await user.click(await screen.findByRole('menuitem', { name: t('events:delete') }))
    await user.click(
      within(await screen.findByRole('alertdialog')).getByRole('button', {
        name: t('events:deleteConfirm.confirm'),
      }),
    )
    await waitFor(() => expect(titles()).not.toContain('Careers in IT: Open Day'))
    expect(await screen.findByText(t('events:deleted'))).toBeInTheDocument()
  })
})

describe('access', () => {
  it('a student gets the 403 page', async () => {
    renderApp('/dean/events', { as: 'STUDENT' })
    expect(
      await screen.findByRole('heading', { name: t('errors:page403.title') }),
    ).toBeInTheDocument()
  })
})
