import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

const xlsx = (name: string) =>
  new File([name], name, {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  })

async function toPreview(name: string) {
  const user = userEvent.setup()
  renderApp('/dean/import', { as: 'DEAN' })
  await screen.findByRole('heading', { name: t('dean:import.title') })
  await user.click(screen.getByRole('button', { name: t('dean:import.next') }))
  const input = document.querySelector('input[type=file]') as HTMLInputElement
  await user.upload(input, xlsx(name))
  await screen.findByRole('heading', { name: t('dean:import.preview.title', { file: name }) })
  return user
}

describe('dean import page', () => {
  it('marks the current step and offers the template of the chosen kind', async () => {
    const user = userEvent.setup()
    renderApp('/dean/import', { as: 'DEAN' })
    await screen.findByRole('heading', { name: t('dean:import.title') })
    const steps = screen.getByRole('list', { name: t('dean:import.stepsLabel') })
    expect(within(steps).getByText(t('dean:import.steps.kind')).closest('li')).toHaveAttribute(
      'aria-current',
      'step',
    )
    await user.click(screen.getByRole('button', { name: t('dean:import.kinds.grades') }))
    expect(screen.getByRole('link', { name: t('dean:import.template') })).toHaveAttribute(
      'href',
      '/api/v1/dean/import/grades/template',
    )
  })

  it('disables Commit while the file has errors and lists them by Excel row', async () => {
    await toPreview('bad.xlsx')
    expect(screen.getByRole('button', { name: t('dean:import.preview.commit') })).toBeDisabled()
    expect(screen.getByRole('alert')).toHaveTextContent(
      t('dean:import.preview.errors', { count: 2 }),
    )
    const rows = screen.getAllByRole('row').slice(1)
    expect(within(rows[0]!).getByText('3')).toBeInTheDocument()
    expect(within(rows[1]!).getByText(t('dean:import.codes.unknown'))).toBeInTheDocument()
  })

  it('commits a clean file and shows the one-time credentials', async () => {
    const user = await toPreview('good.xlsx')
    const commit = screen.getByRole('button', { name: t('dean:import.preview.commit') })
    expect(commit).toBeEnabled()
    await user.click(commit)
    await screen.findByRole('heading', { name: t('dean:import.result.title') })
    expect(screen.getByRole('status')).toHaveTextContent(
      t('dean:import.result.summary', { created: 2, updated: 1, unchanged: 1 }),
    )
    expect(screen.getByText('Xk7-demo-0001')).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: t('dean:import.credentials.download') }),
    ).toBeEnabled()
  })

  it('stays on the preview when the commit comes back with errors', async () => {
    const user = await toPreview('good.xlsx')
    server.use(
      http.post(
        '*/api/v1/dean/import/students',
        () =>
          HttpResponse.json(
            {
              dryRun: false,
              rows: 4,
              created: 0,
              updated: 0,
              unchanged: 0,
              errors: [{ row: 2, column: 'email', code: 'duplicate' }],
            },
            { status: 422 },
          ),
        { once: true },
      ),
    )
    await user.click(screen.getByRole('button', { name: t('dean:import.preview.commit') }))
    await screen.findByText(t('dean:import.codes.duplicate'))
    expect(screen.getByRole('button', { name: t('dean:import.preview.commit') })).toBeDisabled()
  })

  it('shows a file problem from the server on the upload step', async () => {
    server.use(
      http.post('*/api/v1/dean/import/students', () =>
        HttpResponse.json(
          { error: { code: 'validation', message: 'x', fields: { file: 'too_many_rows' } } },
          { status: 422 },
        ),
      ),
    )
    const user = userEvent.setup()
    renderApp('/dean/import', { as: 'DEAN' })
    await user.click(await screen.findByRole('button', { name: t('dean:import.next') }))
    await user.upload(
      document.querySelector('input[type=file]') as HTMLInputElement,
      xlsx('big.xlsx'),
    )
    await waitFor(() =>
      expect(screen.getByRole('alert')).toHaveTextContent(
        t('dean:import.fileErrors.too_many_rows'),
      ),
    )
  })

  it('sends the check as a dry run, the commit as a real one, to the chosen kind', async () => {
    const seen: string[] = []
    server.events.on('request:start', ({ request }) => {
      if (request.method === 'POST') {
        const u = new URL(request.url)
        seen.push(`${u.pathname.split('/').pop()}?${u.searchParams.get('dryRun')}`)
      }
    })
    const user = userEvent.setup()
    renderApp('/dean/import', { as: 'DEAN' })
    await user.click(await screen.findByRole('button', { name: t('dean:import.kinds.grades') }))
    await user.click(screen.getByRole('button', { name: t('dean:import.next') }))
    await user.upload(
      document.querySelector('input[type=file]') as HTMLInputElement,
      xlsx('g.xlsx'),
    )
    await user.click(await screen.findByRole('button', { name: t('dean:import.preview.commit') }))
    await screen.findByRole('heading', { name: t('dean:import.result.title') })
    expect(seen).toEqual(['grades?true', 'grades?false'])
    server.events.removeAllListeners()
  })

  it('keeps Back disabled while the file is being checked and drops a stale error afterwards', async () => {
    let release: () => void = () => {}
    server.use(
      http.post('*/api/v1/dean/import/students', async () => {
        await new Promise<void>((r) => (release = r))
        return HttpResponse.json(
          { error: { code: 'validation', message: 'x', fields: { file: 'invalid' } } },
          { status: 422 },
        )
      }),
    )
    const user = userEvent.setup()
    renderApp('/dean/import', { as: 'DEAN' })
    await user.click(await screen.findByRole('button', { name: t('dean:import.next') }))
    await user.upload(
      document.querySelector('input[type=file]') as HTMLInputElement,
      xlsx('a.xlsx'),
    )
    expect(await screen.findByRole('button', { name: t('dean:import.back') })).toBeDisabled()
    release()
    await screen.findByRole('alert')
    await user.click(screen.getByRole('button', { name: t('dean:import.back') }))
    await user.click(screen.getByRole('button', { name: t('dean:import.next') }))
    expect(screen.queryByRole('alert')).toBeNull() // the old problem is not shown on a fresh upload step
  })

  it('does not accept a response without counts as a check result', async () => {
    server.use(http.post('*/api/v1/dean/import/students', () => HttpResponse.json({ ok: true })))
    const user = userEvent.setup()
    renderApp('/dean/import', { as: 'DEAN' })
    await user.click(await screen.findByRole('button', { name: t('dean:import.next') }))
    await user.upload(
      document.querySelector('input[type=file]') as HTMLInputElement,
      xlsx('a.xlsx'),
    )
    await screen.findByRole('alert')
    expect(screen.queryByRole('button', { name: t('dean:import.preview.commit') })).toBeNull()
  })

  it('blocks Commit for a file without rows', async () => {
    server.use(
      http.post('*/api/v1/dean/import/students', () =>
        HttpResponse.json({
          dryRun: true,
          rows: 0,
          created: 0,
          updated: 0,
          unchanged: 0,
          errors: [],
        }),
      ),
    )
    await toPreview('empty.xlsx')
    expect(screen.getByText(t('dean:import.preview.empty'))).toBeInTheDocument()
    expect(screen.getByRole('button', { name: t('dean:import.preview.commit') })).toBeDisabled()
  })

  it('saves the credentials as a CSV and asks before leaving without it', async () => {
    const blobs: Blob[] = []
    URL.createObjectURL = (b: Blob | MediaSource) => {
      blobs.push(b as Blob)
      return 'blob:test'
    }
    URL.revokeObjectURL = () => {}
    const user = await toPreview('good.xlsx')
    await user.click(screen.getByRole('button', { name: t('dean:import.preview.commit') }))
    await screen.findByRole('heading', { name: t('dean:import.result.title') })

    // leaving without the file asks first, and Cancel keeps the passwords
    await user.click(screen.getByRole('button', { name: t('dean:import.result.again') }))
    expect(await screen.findByText(t('dean:import.credentials.leaveTitle'))).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: t('common:cancel') }))
    expect(screen.getByText('Xk7-demo-0001')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: t('dean:import.credentials.download') }))
    const text = await blobs[0]!.text()
    expect(text).toContain('new.one@demo.kz')
    expect(text).toContain('Xk7-demo-0002')
    // after saving, "again" leaves without a question
    await user.click(screen.getByRole('button', { name: t('dean:import.result.again') }))
    expect(
      await screen.findByRole('heading', { name: t('dean:import.kind.title') }),
    ).toBeInTheDocument()
  })
})
