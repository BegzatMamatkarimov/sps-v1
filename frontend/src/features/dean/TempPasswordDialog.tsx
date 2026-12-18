import { CheckIcon, CopyIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

interface Props {
  fullName: string
  password: string
  onClose: () => void
}

/**
 * Shows a one-time password. The server never returns it again; the mutations that carry it use
 * gcTime 0, and the dialog closes only with its button.
 */
export function TempPasswordDialog({ fullName, password, onClose }: Props) {
  const { t } = useTranslation('dean')
  const [copied, setCopied] = useState(false)

  async function copy() {
    try {
      await navigator.clipboard.writeText(password)
      setCopied(true)
    } catch {
      toast.error(t('users.password.copyFailed'))
    }
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent
        className="sm:max-w-[440px]"
        // The password is shown once: only the Close button may dismiss the dialog.
        onInteractOutside={(e) => e.preventDefault()}
        onEscapeKeyDown={(e) => e.preventDefault()}
      >
        <DialogHeader>
          <DialogTitle>{t('users.password.title')}</DialogTitle>
          <DialogDescription>{t('users.password.text', { name: fullName })}</DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-1.5">
          <span id="temp-password-label" className="text-caption">
            {t('users.password.label')}
          </span>
          <div className="flex items-center gap-2">
            <output
              aria-labelledby="temp-password-label"
              className="bg-muted flex-1 rounded-md px-3 py-2 font-mono text-base tracking-wide select-all"
            >
              {password}
            </output>
            <Button variant="secondary" onClick={() => void copy()}>
              {copied ? <CheckIcon aria-hidden /> : <CopyIcon aria-hidden />}
              {copied ? t('users.password.copied') : t('users.password.copy')}
            </Button>
          </div>
        </div>
        <DialogFooter>
          <Button onClick={onClose}>{t('users.password.close')}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
