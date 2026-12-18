import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { ThemeToggle } from '@/components/ThemeToggle'
import { mockMatchMedia } from '@/test/matchMedia'
import { ThemeProvider } from './ThemeProvider'

const isDark = () => document.documentElement.classList.contains('dark')

function renderToggle() {
  return render(
    <ThemeProvider>
      <ThemeToggle />
    </ThemeProvider>,
  )
}

async function choose(value: 'light' | 'dark' | 'system') {
  const name = i18n.t(`theme.${value}`)
  const user = userEvent.setup()
  await user.click(screen.getByRole('button', { name: i18n.t('theme.label') }))
  await user.click(await screen.findByRole('menuitemradio', { name }))
}

beforeEach(() => {
  localStorage.clear()
  document.documentElement.classList.remove('dark')
})

describe('ThemeProvider', () => {
  it('choosing dark sets the dark class and persists the choice', async () => {
    mockMatchMedia(false)
    renderToggle()
    expect(isDark()).toBe(false)
    await choose('dark')
    expect(isDark()).toBe(true)
    expect(localStorage.getItem('sps-theme')).toBe('dark')
  })

  it('choosing light removes the dark class', async () => {
    mockMatchMedia(true)
    localStorage.setItem('sps-theme', 'dark')
    renderToggle()
    expect(isDark()).toBe(true)
    await choose('light')
    expect(isDark()).toBe(false)
    expect(localStorage.getItem('sps-theme')).toBe('light')
  })

  it('restores the stored theme on start', () => {
    mockMatchMedia(false)
    localStorage.setItem('sps-theme', 'dark')
    renderToggle()
    expect(isDark()).toBe(true)
  })

  it('system follows matchMedia, including later changes', async () => {
    const mq = mockMatchMedia(false)
    renderToggle()
    await choose('system')
    expect(localStorage.getItem('sps-theme')).toBe('system')
    expect(isDark()).toBe(false)
    act(() => mq.setMatches(true))
    expect(isDark()).toBe(true)
    act(() => mq.setMatches(false))
    expect(isDark()).toBe(false)
  })

  it('an explicit choice ignores system changes', async () => {
    const mq = mockMatchMedia(false)
    renderToggle()
    await choose('light')
    act(() => mq.setMatches(true))
    expect(isDark()).toBe(false)
  })
})
