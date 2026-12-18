import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'

interface Props {
  count: number
  canSave: boolean
  saving: boolean
  onDiscard: () => void
  onSave: () => void
}

/** The sticky footer of a form with unsaved changes. */
export function SaveBar({ count, canSave, saving, onDiscard, onSave }: Props) {
  const { t } = useTranslation('teacher')
  return (
    <div
      role="region"
      aria-label={t('gradebook.unsaved', { count })}
      className="bg-surface sticky bottom-0 z-10 -mx-4 mt-4 flex flex-wrap items-center justify-between gap-3 border-t px-4 py-3 sm:-mx-6 sm:px-6"
    >
      <span aria-live="polite" className="text-sm font-medium">
        {t('gradebook.unsaved', { count })}
      </span>
      <div className="flex gap-2">
        <Button type="button" variant="secondary" disabled={saving} onClick={onDiscard}>
          {t('gradebook.discard')}
        </Button>
        <Button type="button" loading={saving} disabled={!canSave} onClick={onSave}>
          {t('gradebook.save')}
        </Button>
      </div>
    </div>
  )
}
