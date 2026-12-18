import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'

interface Props {
  page: number
  pageSize: number
  total: number
  onPageChange: (page: number) => void
}

/** "1–20 of 57", Prev, Next. */
export function DataTablePagination({ page, pageSize, total, onPageChange }: Props) {
  const { t } = useTranslation()
  const from = total === 0 ? 0 : (page - 1) * pageSize + 1
  const to = Math.min(page * pageSize, total)
  const lastPage = Math.max(1, Math.ceil(total / pageSize))
  return (
    <div className="flex items-center justify-end gap-3 pt-3">
      <span className="text-caption tabular-nums">
        {t('common:table.rangeOf', { from, to, total })}
      </span>
      <Button
        variant="secondary"
        size="sm"
        disabled={page <= 1}
        onClick={() => onPageChange(page - 1)}
      >
        {t('common:table.prev')}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        disabled={page >= lastPage}
        onClick={() => onPageChange(page + 1)}
      >
        {t('common:table.next')}
      </Button>
    </div>
  )
}
