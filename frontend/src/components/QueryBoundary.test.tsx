import { useQuery } from '@tanstack/react-query'
import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { renderUi } from '@/test/renderUi'
import { QueryBoundary } from './QueryBoundary'

function Probe({ fn }: { fn: () => Promise<string[]> }) {
  const query = useQuery({ queryKey: ['probe'], queryFn: fn })
  return (
    <QueryBoundary query={query} isEmpty={(d) => d.length === 0} empty={<p>empty</p>}>
      {(d) => <p>{d.join(',')}</p>}
    </QueryBoundary>
  )
}

describe('QueryBoundary', () => {
  it('loading, then data', async () => {
    const { container } = renderUi(<Probe fn={() => Promise.resolve(['a', 'b'])} />)
    expect(container.querySelector('[aria-busy="true"]')).not.toBeNull()
    expect(await screen.findByText('a,b')).toBeInTheDocument()
  })

  it('empty', async () => {
    renderUi(<Probe fn={() => Promise.resolve([])} />)
    expect(await screen.findByText('empty')).toBeInTheDocument()
  })

  it('error with retry', async () => {
    renderUi(<Probe fn={() => Promise.reject(new Error('x'))} />)
    expect(await screen.findByRole('alert')).toHaveTextContent(i18n.t('errors:loadFailed'))
    expect(screen.getByRole('button', { name: i18n.t('common:retry') })).toBeInTheDocument()
  })
})
