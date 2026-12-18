import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { renderUi } from '@/test/renderUi'
import { ConfirmDialog } from './ConfirmDialog'

function setup() {
  const onConfirm = vi.fn()
  const onOpenChange = vi.fn()
  renderUi(
    <ConfirmDialog
      open
      onOpenChange={onOpenChange}
      title="Delete?"
      description="Cannot be undone"
      onConfirm={onConfirm}
      destructive
    />,
  )
  return { onConfirm, onOpenChange }
}

describe('ConfirmDialog', () => {
  it('calls back only on confirm', async () => {
    const { onConfirm } = setup()
    await userEvent.click(screen.getByRole('button', { name: i18n.t('common:confirm') }))
    expect(onConfirm).toHaveBeenCalledOnce()
  })

  it('does not call back on cancel', async () => {
    const { onConfirm, onOpenChange } = setup()
    await userEvent.click(screen.getByRole('button', { name: i18n.t('common:cancel') }))
    expect(onConfirm).not.toHaveBeenCalled()
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('does not call back on Escape', async () => {
    const { onConfirm } = setup()
    await userEvent.keyboard('{Escape}')
    expect(onConfirm).not.toHaveBeenCalled()
  })
})
