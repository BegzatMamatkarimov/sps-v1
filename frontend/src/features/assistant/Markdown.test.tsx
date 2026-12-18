import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Markdown } from './Markdown'

describe('Markdown', () => {
  it('renders lists, bold text and tables', () => {
    render(
      <Markdown>
        {
          'Итоги:\n\n- **Алгебра** — 85\n- Физика — 68\n\n| Предмет | Балл |\n|---|---|\n| Алгебра | 85 |'
        }
      </Markdown>,
    )
    expect(screen.getAllByRole('listitem')).toHaveLength(2)
    expect(screen.getByText('Алгебра', { selector: 'strong' })).toBeInTheDocument()
    const table = screen.getByRole('table')
    expect(within(table).getByRole('columnheader', { name: 'Балл' })).toBeInTheDocument()
    expect(within(table).getByRole('cell', { name: '85' })).toBeInTheDocument()
  })

  it('opens links in a new tab without giving the page back', () => {
    render(<Markdown>{'[каталог](https://example.org/events)'}</Markdown>)
    const link = screen.getByRole('link', { name: 'каталог' })
    expect(link).toHaveAttribute('href', 'https://example.org/events')
    expect(link).toHaveAttribute('target', '_blank')
    expect(link).toHaveAttribute('rel', 'noopener noreferrer')
  })

  it('never renders raw HTML, scripts, images or javascript: links', () => {
    const { container } = render(
      <Markdown>
        {
          '<script>alert(1)</script><b>bold</b> <img src="https://evil.test/p.png">\n\n![x](https://evil.test/t.png)\n\n[bad](javascript:alert(1))'
        }
      </Markdown>,
    )
    expect(container.querySelector('script')).toBeNull()
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('b')).toBeNull()
    const bad = screen.getByText('bad').closest('a')
    expect(bad?.getAttribute('href') ?? '').not.toMatch(/^javascript:/i)
  })
})
