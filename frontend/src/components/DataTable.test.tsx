import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { renderUi } from '@/test/renderUi'
import { DataTable, type Column } from './DataTable'

interface Row {
  id: string
  name: string
  gpa: number | null
}

const columns: Column<Row>[] = [
  { key: 'name', header: 'Name', cell: (r) => r.name, sortValue: (r) => r.name },
  { key: 'gpa', header: 'GPA', cell: (r) => r.gpa ?? '—', sortValue: (r) => r.gpa, align: 'right' },
]

const rows: Row[] = [
  { id: '1', name: 'Bob', gpa: 3.1 },
  { id: '2', name: 'alice', gpa: null },
  { id: '3', name: 'Carl', gpa: 2.2 },
]

const names = () =>
  screen
    .getAllByRole('row')
    .slice(1)
    .map((r) => within(r).getAllByRole('cell')[0]?.textContent)

describe('DataTable density', () => {
  it('rows are 44px by default and 36px when compact', () => {
    const { rerender } = renderUi(
      <DataTable columns={columns} rows={rows} getRowId={(r) => r.id} />,
    )
    expect(screen.getAllByRole('row')[1]).toHaveClass('h-11')
    rerender(<DataTable columns={columns} rows={rows} getRowId={(r) => r.id} density="compact" />)
    expect(screen.getAllByRole('row')[1]).toHaveClass('h-9')
  })
})

describe('DataTable', () => {
  it('always shows the range footer, even for a short table', () => {
    renderUi(<DataTable columns={columns} rows={rows} getRowId={(r) => r.id} />)
    expect(
      screen.getByText(i18n.t('common:table.rangeOf', { from: 1, to: 3, total: 3 })),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: i18n.t('common:table.next') })).toBeDisabled()
  })

  it('rows with a click handler are reachable and operable by keyboard', async () => {
    const onRowClick = vi.fn()
    renderUi(
      <DataTable columns={columns} rows={rows} getRowId={(r) => r.id} onRowClick={onRowClick} />,
    )
    const row = screen.getAllByRole('row')[1]!
    row.focus()
    expect(row).toHaveFocus()
    await userEvent.keyboard('{Enter}')
    await userEvent.keyboard(' ')
    expect(onRowClick).toHaveBeenCalledTimes(2)
    expect(onRowClick).toHaveBeenCalledWith(rows[0])
  })

  it('server-side paging: shows the given page and reports page changes', async () => {
    const onPageChange = vi.fn()
    renderUi(
      <DataTable
        columns={columns}
        rows={rows}
        getRowId={(r) => r.id}
        page={2}
        total={43}
        pageSize={20}
        onPageChange={onPageChange}
      />,
    )
    expect(
      screen.getByText(i18n.t('common:table.rangeOf', { from: 21, to: 40, total: 43 })),
    ).toBeInTheDocument()
    expect(names()).toHaveLength(3) // the rows are the page, not sliced again
    await userEvent.click(screen.getByRole('button', { name: i18n.t('common:table.next') }))
    expect(onPageChange).toHaveBeenCalledWith(3)
  })

  it('shows the empty state', () => {
    renderUi(<DataTable columns={columns} rows={[]} getRowId={(r) => r.id} />)
    expect(screen.getByText(i18n.t('common:table.empty'))).toBeInTheDocument()
  })

  it('shows a custom empty state', () => {
    renderUi(
      <DataTable
        columns={columns}
        rows={[]}
        getRowId={(r) => r.id}
        empty={{ title: 'Nothing here' }}
      />,
    )
    expect(screen.getByText('Nothing here')).toBeInTheDocument()
  })

  it('shows the error state with a working retry button', async () => {
    const onRetry = vi.fn()
    renderUi(
      <DataTable
        columns={columns}
        rows={undefined}
        getRowId={(r) => r.id}
        isError
        onRetry={onRetry}
      />,
    )
    expect(screen.getByRole('alert')).toHaveTextContent(i18n.t('errors:loadFailed'))
    await userEvent.click(screen.getByRole('button', { name: i18n.t('common:retry') }))
    expect(onRetry).toHaveBeenCalledOnce()
  })

  it('shows skeleton rows while loading', () => {
    const { container } = renderUi(
      <DataTable columns={columns} rows={undefined} getRowId={(r) => r.id} isLoading />,
    )
    expect(container.querySelectorAll('[data-slot="skeleton"]').length).toBeGreaterThan(0)
  })

  it('sorts ascending, descending and back to the original order; missing values go last', async () => {
    const user = userEvent.setup()
    renderUi(<DataTable columns={columns} rows={rows} getRowId={(r) => r.id} />)
    expect(names()).toEqual(['Bob', 'alice', 'Carl'])

    await user.click(screen.getByRole('button', { name: 'Name' }))
    expect(names()).toEqual(['alice', 'Bob', 'Carl'])
    await user.click(screen.getByRole('button', { name: 'Name' }))
    expect(names()).toEqual(['Carl', 'Bob', 'alice'])
    await user.click(screen.getByRole('button', { name: 'Name' }))
    expect(names()).toEqual(['Bob', 'alice', 'Carl'])

    await user.click(screen.getByRole('button', { name: 'GPA' }))
    expect(names()).toEqual(['Carl', 'Bob', 'alice'])
    expect(screen.getByRole('columnheader', { name: 'GPA' })).toHaveAttribute(
      'aria-sort',
      'ascending',
    )
  })

  it('paginates and shows the range', async () => {
    const user = userEvent.setup()
    const many = Array.from({ length: 45 }, (_, i) => ({ id: String(i), name: `n${i}`, gpa: i }))
    renderUi(<DataTable columns={columns} rows={many} getRowId={(r) => r.id} pageSize={20} />)
    expect(
      screen.getByText(i18n.t('common:table.rangeOf', { from: 1, to: 20, total: 45 })),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: i18n.t('common:table.next') }))
    await user.click(screen.getByRole('button', { name: i18n.t('common:table.next') }))
    expect(
      screen.getByText(i18n.t('common:table.rangeOf', { from: 41, to: 45, total: 45 })),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: i18n.t('common:table.next') })).toBeDisabled()
  })
})

describe('DataTable rows with an inner control', () => {
  it('a button inside a clickable row keeps its click and its keys', async () => {
    const user = userEvent.setup()
    const onRowClick = vi.fn()
    const inner = vi.fn()
    const withButton: Column<Row>[] = [
      {
        key: 'name',
        header: 'Name',
        cell: (r) => (
          <button type="button" onClick={inner}>
            tip {r.name}
          </button>
        ),
      },
    ]
    renderUi(
      <DataTable columns={withButton} rows={rows} getRowId={(r) => r.id} onRowClick={onRowClick} />,
    )
    await user.click(screen.getByRole('button', { name: 'tip Bob' }))
    screen.getByRole('button', { name: 'tip Carl' }).focus()
    await user.keyboard('{Enter}')
    expect(inner).toHaveBeenCalledTimes(2)
    expect(onRowClick).not.toHaveBeenCalled()
    // the row itself still opens on a click on a plain cell and on Enter
    await user.click(screen.getAllByRole('row')[1]!)
    expect(onRowClick).toHaveBeenCalledTimes(1)
  })
})
