import type { UseMutationResult } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { deleteErrorText } from './blockers'

interface Props {
  /** What is being deleted; null keeps the dialog closed. */
  target: { id: string; name: string } | null
  onClose: () => void
  remove: UseMutationResult<void, Error, string>
  /** Namespace path of the texts: `groups` → `dean:structure.groups.confirm.*`. */
  kind: 'groups' | 'subjects' | 'semesters' | 'offerings'
}

/** Delete confirmation shared by the structure tabs; a 409 names the children that block the delete. */
export function DeleteDialog({ target, onClose, remove, kind }: Props) {
  const { t } = useTranslation('dean')
  return (
    <ConfirmDialog
      open={target !== null}
      onOpenChange={(open) => !open && onClose()}
      title={t(`structure.${kind}.confirm.title`)}
      description={target ? t(`structure.${kind}.confirm.text`, { name: target.name }) : undefined}
      confirmLabel={t(`structure.${kind}.confirm.confirm`)}
      destructive
      loading={remove.isPending}
      onConfirm={() => {
        if (!target) return
        remove.mutate(target.id, {
          onSuccess: () => toast.success(t('structure.deleted')),
          onError: (e) => toast.error(deleteErrorText(t, e)),
          onSettled: onClose,
        })
      }}
    />
  )
}
