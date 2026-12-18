import { MoreVerticalIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { IconButton } from '@/components/IconButton'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

interface Props {
  /** Names the row for assistive tech: "Actions: IS-23-1". */
  name: string
  onEdit: () => void
  onDelete: () => void
}

/** The kebab menu of a structure row: Edit and Delete. */
export function RowMenu({ name, onEdit, onDelete }: Props) {
  const { t } = useTranslation('dean')
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <IconButton label={`${t('structure.actions.rowMenu')}: ${name}`}>
          <MoreVerticalIcon />
        </IconButton>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuItem onSelect={onEdit}>{t('structure.actions.edit')}</DropdownMenuItem>
        <DropdownMenuItem variant="destructive" onSelect={onDelete}>
          {t('structure.actions.delete')}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
