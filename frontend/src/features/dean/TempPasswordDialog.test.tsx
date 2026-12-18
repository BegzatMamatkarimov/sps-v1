import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import '@/i18n'
import { TempPasswordDialog } from './TempPasswordDialog'

describe('TempPasswordDialog', () => {
  it('shows the password and ignores Escape, so it cannot be lost by accident', async () => {
    const onClose = vi.fn()
    render(<TempPasswordDialog fullName="Aida" password="Abc123def456gh" onClose={onClose} />)
    expect(screen.getByText('Abc123def456gh')).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    expect(onClose).not.toHaveBeenCalled()
  })
})
