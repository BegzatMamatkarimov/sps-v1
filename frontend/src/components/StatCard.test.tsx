import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { mockMatchMedia } from '@/test/matchMedia'
import { StatCard } from './StatCard'

const original = window.matchMedia

describe('StatCard', () => {
  afterEach(() => {
    window.matchMedia = original
  })

  it('shows the counted value at once under reduced motion', () => {
    mockMatchMedia(true)
    render(<StatCard label="GPA" value="—" animateTo={2.68} format={(n) => n.toFixed(2)} hero />)
    expect(screen.getByText('2.68')).toHaveClass('gradient-text')
  })

  it('starts the count at zero when motion is allowed', () => {
    mockMatchMedia(false)
    render(<StatCard label="Points" value="—" animateTo={30} />)
    expect(screen.getByText('0')).toBeInTheDocument()
  })

  it('keeps the plain value without animateTo', () => {
    render(<StatCard label="Place" value="5 of 20" />)
    expect(screen.getByText('5 of 20')).not.toHaveClass('gradient-text')
  })

  it.each([
    ['up', undefined, 'text-success'],
    ['down', undefined, 'text-danger'],
    ['up', true, 'text-danger'],
    ['down', true, 'text-success'],
    ['flat', undefined, 'text-muted-foreground'],
  ] as const)(
    'trend %s (inverted %s) is coloured %s and carries an icon and a text',
    (direction, inverted, cls) => {
      const { container } = render(
        <StatCard label="x" value="1" trend={{ direction, inverted, label: 'change' }} />,
      )
      const trend = container.querySelector('[data-trend]')
      expect(trend).toHaveClass(cls)
      expect(trend?.querySelector('svg')).not.toBeNull()
      expect(trend).toHaveTextContent('change')
    },
  )
})
