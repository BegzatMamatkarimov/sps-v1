import { useTranslation } from 'react-i18next'
import type { ImportError } from '@/api/import.types'
import { DataTable, type Column } from '@/components/DataTable'

/** Row errors of an import, the row number being the Excel row the owner sees. */
export function ErrorsTable({ errors }: { errors: ImportError[] }) {
  const { t } = useTranslation('dean')
  const columns: Column<ImportError>[] = [
    { key: 'row', header: t('import.errors.row'), align: 'right', cell: (e) => e.row },
    { key: 'column', header: t('import.errors.column'), cell: (e) => e.column },
    {
      key: 'code',
      header: t('import.errors.problem'),
      cell: (e) => t(`import.codes.${e.code}`, { defaultValue: t('import.codes.invalid') }),
    },
  ]
  return (
    <DataTable
      columns={columns}
      rows={errors}
      getRowId={(e) => `${e.row}:${e.column}:${e.code}`}
      rowClassName={() => 'bg-destructive/5'}
      pageSize={10}
      hidePagination={errors.length <= 10}
      density="compact"
    />
  )
}
