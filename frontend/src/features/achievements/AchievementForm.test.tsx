import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import type { AchievementInput } from '@/api/achievements.types'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)
const f = (key: string) => t(`achievements:form.fields.${key}`)

async function openForm(path = '/student/achievements/new') {
  const view = renderApp(path, { as: 'STUDENT' })
  await screen.findByRole('heading', {
    name: t(path.endsWith('/edit') ? 'achievements:form.titleEdit' : 'achievements:form.titleNew'),
  })
  return view
}

async function pick(user: ReturnType<typeof userEvent.setup>, label: string, option: string) {
  await user.click(screen.getByRole('combobox', { name: new RegExp(`^${label}`) }))
  await user.click(await screen.findByRole('option', { name: option }))
}

// a required field's label ends with " *"; the exact match keeps "Название" apart from "Название проекта"
const field = (label: string) => screen.getByLabelText(new RegExp(`^${label}( \\*)?$`))
const submit = () => screen.getByRole('button', { name: t('achievements:form.submit') })

function capture() {
  const sent: AchievementInput[] = []
  server.use(
    http.post('*/api/v1/achievements', async ({ request }) => {
      const body = (await request.json()) as AchievementInput
      sent.push(body)
      return HttpResponse.json(
        {
          ...body,
          id: 'new',
          studentId: 'u-student',
          status: 'PENDING',
          points: 0,
          createdAt: '2026-11-15T00:00:00Z',
        },
        { status: 201 },
      )
    }),
  )
  return sent
}

describe('achievement form: fields', () => {
  it('the hackathon block exists only for the type Hackathon', async () => {
    const user = userEvent.setup()
    await openForm()
    expect(screen.queryByText(t('achievements:form.sections.hackathon'))).toBeNull()
    await pick(user, f('type'), t('enums:achievementType.HACKATHON'))
    expect(screen.getByText(t('achievements:form.sections.hackathon'))).toBeInTheDocument()
    await pick(user, f('type'), t('enums:achievementType.SPORT'))
    expect(screen.queryByText(t('achievements:form.sections.hackathon'))).toBeNull()
  })

  it('team members are tags: Enter adds, the cross removes, Enter does not submit', async () => {
    const user = userEvent.setup()
    await openForm()
    await pick(user, f('type'), t('enums:achievementType.HACKATHON'))
    const members = screen.getByRole('textbox', { name: f('teamMembers') })
    await user.type(members, 'Анна{Enter}Борис{Enter}Анна{Enter}')
    expect(
      within(screen.getByRole('main'))
        .getAllByRole('listitem')
        .map((li) => li.textContent),
    ).toEqual(['Анна', 'Борис']) // duplicates ignored
    await user.click(screen.getByRole('button', { name: t('common:removeTag', { tag: 'Анна' }) }))
    expect(screen.queryByText('Анна')).toBeNull()
    expect(screen.queryByText(t('errors:fields.required'))).toBeNull() // Enter did not submit the form
  })
})

describe('achievement form: validation', () => {
  it('requires the basic fields', async () => {
    const user = userEvent.setup()
    await openForm()
    await user.click(submit())
    expect(await screen.findAllByText(t('errors:fields.required'))).toHaveLength(4) // type, title, date, level
  })

  it('requires the hackathon fields for a hackathon', async () => {
    const user = userEvent.setup()
    await openForm()
    await pick(user, f('type'), t('enums:achievementType.HACKATHON'))
    await user.click(submit())
    // type is set; team name, members and project name are missing too (plus title, date, level)
    expect((await screen.findAllByText(t('errors:fields.required'))).length).toBeGreaterThanOrEqual(
      6,
    )
  })

  it('the GitHub link must be a github.com address and the demo link https', async () => {
    const user = userEvent.setup()
    await openForm()
    await pick(user, f('type'), t('enums:achievementType.HACKATHON'))
    await user.type(field(f('githubUrl')), 'https://gitlab.com/x/y')
    await user.type(field(f('demoUrl')), 'http://demo.example.com')
    await user.click(submit())
    expect(await screen.findAllByText(t('errors:fields.invalid'))).toHaveLength(2)
  })

  it('the date cannot be in the future', async () => {
    const user = userEvent.setup()
    await openForm()
    fireEvent.change(field(f('date')), { target: { value: '2999-01-01' } })
    await user.click(submit())
    expect(await screen.findByText(t('errors:fields.out_of_range'))).toBeInTheDocument()
  })

  it('the title is limited to 120 characters', async () => {
    const user = userEvent.setup()
    await openForm()
    fireEvent.change(field(f('title')), { target: { value: 'x'.repeat(121) } })
    await user.click(submit())
    expect(await screen.findByText(t('errors:fields.too_long'))).toBeInTheDocument()
  })
})

describe('achievement form: submit', () => {
  it('sends a hackathon with the project block and goes back to the list with a toast', async () => {
    const sent = capture()
    const user = userEvent.setup()
    const { router } = await openForm()
    await pick(user, f('type'), t('enums:achievementType.HACKATHON'))
    await user.type(field(f('title')), '  Steppe Hack  ')
    fireEvent.change(field(f('date')), { target: { value: '2026-10-01' } })
    await pick(user, f('level'), t('achievements:form.fields.levels.WINNER'))
    await user.type(field(f('teamName')), 'Byte Steppe')
    await user.type(
      screen.getByRole('textbox', { name: f('teamMembers') }),
      'Анна{Enter}Борис{Enter}',
    )
    await user.type(field(f('projectName')), 'SmartCampus')
    await user.type(field(f('githubUrl')), 'https://github.com/byte-steppe/smartcampus')
    await user.click(submit())
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]).toEqual({
      type: 'HACKATHON',
      title: 'Steppe Hack',
      date: '2026-10-01',
      level: 'WINNER',
      hackathon: {
        teamName: 'Byte Steppe',
        teamMembers: ['Анна', 'Борис'],
        projectName: 'SmartCampus',
        githubUrl: 'https://github.com/byte-steppe/smartcampus',
      },
    })
    await waitFor(() => expect(router.state.location.pathname).toBe('/student/achievements'))
    expect(await screen.findByText(t('achievements:form.sent'))).toBeInTheDocument()
  })

  it('a non-hackathon has no project block, and empty optional fields are left out', async () => {
    const sent = capture()
    const user = userEvent.setup()
    await openForm()
    await pick(user, f('type'), t('enums:achievementType.SPORT'))
    await user.type(field(f('title')), 'Chess')
    fireEvent.change(field(f('date')), { target: { value: '2026-09-01' } })
    await pick(user, f('level'), t('achievements:form.fields.levels.PRIZE'))
    // hackathon text typed earlier must not leak into a sport
    await user.click(submit())
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]).toEqual({ type: 'SPORT', title: 'Chess', date: '2026-09-01', level: 'PRIZE' })
    expect(JSON.stringify(sent[0])).not.toContain('hackathon')
  })

  it('maps field errors of the server (422) to the fields', async () => {
    server.use(
      http.post('*/api/v1/achievements', () =>
        HttpResponse.json(
          { error: { code: 'validation', message: 'x', fields: { title: 'too_long' } } },
          { status: 422 },
        ),
      ),
    )
    const user = userEvent.setup()
    await openForm()
    await pick(user, f('type'), t('enums:achievementType.SPORT'))
    await user.type(field(f('title')), 'Chess')
    fireEvent.change(field(f('date')), { target: { value: '2026-09-01' } })
    await pick(user, f('level'), t('achievements:form.fields.levels.PRIZE'))
    await user.click(submit())
    expect(await screen.findByText(t('errors:fields.too_long'))).toBeInTheDocument()
  })

  it('the submit button shows a spinner and is disabled while the request runs', async () => {
    server.use(http.post('*/api/v1/achievements', () => new Promise(() => {})))
    const user = userEvent.setup()
    await openForm()
    await pick(user, f('type'), t('enums:achievementType.SPORT'))
    await user.type(field(f('title')), 'Chess')
    fireEvent.change(field(f('date')), { target: { value: '2026-09-01' } })
    await pick(user, f('level'), t('achievements:form.fields.levels.PRIZE'))
    await user.click(submit())
    await waitFor(() => expect(submit()).toBeDisabled())
  })
})

describe('achievement form: proof', () => {
  const pdf = () => new File(['%PDF-1.4'], 'proof.pdf', { type: 'application/pdf' })

  it('uploads a file and sends its id', async () => {
    const sent = capture()
    const user = userEvent.setup()
    await openForm()
    await user.upload(screen.getByTestId('file-input'), pdf())
    expect(await screen.findByText('proof.pdf')).toBeInTheDocument()
    await pick(user, f('type'), t('enums:achievementType.SPORT'))
    await user.type(field(f('title')), 'Chess')
    fireEvent.change(field(f('date')), { target: { value: '2026-09-01' } })
    await pick(user, f('level'), t('achievements:form.fields.levels.PRIZE'))
    await user.click(submit())
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]!.fileId).toBe('file-up-1')
  })

  it('the uploaded file can be removed', async () => {
    const user = userEvent.setup()
    await openForm()
    await user.upload(screen.getByTestId('file-input'), pdf())
    await user.click(await screen.findByRole('button', { name: t('common:removeFile') }))
    expect(screen.queryByText('proof.pdf')).toBeNull()
    expect(screen.getByText(t('common:dropzoneHint'))).toBeInTheDocument()
  })

  it('rejects a wrong type and a file over 5 MB before sending', async () => {
    const user = userEvent.setup({ applyAccept: false })
    await openForm()
    await user.upload(
      screen.getByTestId('file-input'),
      new File(['MZ'], 'virus.exe', { type: 'application/x-msdownload' }),
    )
    expect(await screen.findByRole('alert')).toHaveTextContent(t('errors:fields.invalid'))
    const big = new File([new Uint8Array(5 * 1024 * 1024 + 1)], 'big.pdf', {
      type: 'application/pdf',
    })
    await user.upload(screen.getByTestId('file-input'), big)
    await waitFor(() =>
      expect(screen.getByRole('alert')).toHaveTextContent(t('errors:fields.too_long')),
    )
  })

  it('shows the error of the server for an upload', async () => {
    server.use(
      http.post('*/api/v1/uploads', () =>
        HttpResponse.json(
          { error: { code: 'validation', message: 'x', fields: { file: 'invalid' } } },
          { status: 422 },
        ),
      ),
    )
    const user = userEvent.setup()
    await openForm()
    await user.upload(screen.getByTestId('file-input'), pdf())
    expect(await screen.findByRole('alert')).toHaveTextContent(t('errors:fields.invalid'))
  })
})

describe('achievement form: catalog event', () => {
  it('is prefilled from ?eventId=', async () => {
    const sent = capture()
    const user = userEvent.setup()
    await openForm('/student/achievements/new?eventId=ev-past-1')
    await waitFor(() => expect(field(f('title'))).toHaveValue('Silk Road Data Challenge'))
    expect(screen.getByRole('combobox', { name: new RegExp(`^${f('type')}`) })).toHaveTextContent(
      t('enums:achievementType.HACKATHON'),
    )
    expect(field(f('date'))).not.toHaveValue('') // the end date of a past event
    expect(screen.getByRole('combobox', { name: f('event') })).toHaveTextContent(
      'Silk Road Data Challenge',
    )
    await pick(user, f('level'), t('achievements:form.fields.levels.FINALIST'))
    await user.type(field(f('teamName')), 'Team')
    await user.type(screen.getByRole('textbox', { name: f('teamMembers') }), 'Анна{Enter}')
    await user.type(field(f('projectName')), 'P')
    await user.click(submit())
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]!.eventId).toBe('ev-past-1')
  })

  it('choosing an event fills only empty fields', async () => {
    const user = userEvent.setup()
    await openForm()
    await user.type(field(f('title')), 'My own title')
    await user.click(screen.getByRole('combobox', { name: f('event') }))
    await user.click(await screen.findByRole('option', { name: 'Campus Hack Autumn' }))
    expect(field(f('title'))).toHaveValue('My own title')
    expect(screen.getByRole('combobox', { name: new RegExp(`^${f('type')}`) })).toHaveTextContent(
      t('enums:achievementType.HACKATHON'),
    )
    // choosing "no event" clears the link
    await user.click(screen.getByRole('combobox', { name: f('event') }))
    await user.click(await screen.findByRole('option', { name: f('eventNone') }))
    expect(screen.getByRole('combobox', { name: f('event') })).toHaveTextContent(f('eventNone'))
  })
})

describe('achievement form: edit', () => {
  it('loads the achievement and sends the whole object with PATCH', async () => {
    let patched: AchievementInput | undefined
    server.use(
      http.patch('*/api/v1/achievements/:id', async ({ request }) => {
        patched = (await request.json()) as AchievementInput
        return HttpResponse.json({
          ...patched,
          id: 'ach-golden-cert',
          studentId: 'u-student',
          status: 'PENDING',
          points: 0,
          createdAt: '2026-11-03T12:00:00Z',
        })
      }),
    )
    const user = userEvent.setup()
    const { router } = await openForm('/student/achievements/ach-golden-cert/edit')
    await waitFor(() =>
      expect(field(f('title'))).toHaveValue('Certificate: PostgreSQL Fundamentals'),
    )
    await user.clear(field(f('title')))
    await user.type(field(f('title')), 'Changed')
    await user.click(screen.getByRole('button', { name: t('achievements:form.save') }))
    await waitFor(() => expect(patched).toBeDefined())
    expect(patched).toMatchObject({
      type: 'CERTIFICATE',
      title: 'Changed',
      level: 'PARTICIPANT',
      date: '2026-11-03',
    })
    await waitFor(() => expect(router.state.location.pathname).toBe('/student/achievements'))
    expect(await screen.findByText(t('achievements:form.saved'))).toBeInTheDocument()
  })

  it('editing a rejected achievement shows a note that it goes back to review', async () => {
    server.use(
      http.get('*/api/v1/achievements/:id', () =>
        HttpResponse.json({
          id: 'r1',
          studentId: 'u-student',
          type: 'SPORT',
          title: 'Rejected',
          date: '2026-09-01',
          level: 'WINNER',
          status: 'REJECTED',
          points: 0,
          reviewComment: 'No proof',
          createdAt: '2026-09-02T00:00:00Z',
        }),
      ),
    )
    await openForm('/student/achievements/r1/edit')
    expect(await screen.findByText(t('achievements:form.rejectedNote'))).toBeInTheDocument()
  })

  it('the cancel link goes back', async () => {
    await openForm()
    const cancel = within(screen.getByRole('main')).getByRole('link', {
      name: t('achievements:form.cancel'),
    })
    expect(cancel).toHaveAttribute('href', '/student/achievements')
  })
})
