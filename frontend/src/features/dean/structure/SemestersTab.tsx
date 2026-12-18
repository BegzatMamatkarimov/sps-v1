import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useSemesters } from '@/api/student'
import type { Semester } from '@/api/student.types'
import { semestersApi, useMakeSemesterCurrent } from '@/api/structure'
import { DataTable, type Column } from '@/components/DataTable'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { errorText } from '@/lib/errors'
import { formatDate } from '@/lib/format'
import { DeleteDialog } from './DeleteDialog'
import { RowMenu } from './RowMenu'
import { SemesterDialog } from './SemesterDialog'

/** Semesters with the current switch: exactly one semester is current, and the server moves the flag. */
export function SemestersTab() {
  const { t } = useTranslation('dean')
  const query = useSemesters()
  const remove = semestersApi.useDelete()
  const [dialog, setDialog] = useState<{ semester?: Semester } | null>(null)
  const [toDelete, setToDelete] = useState<Semester | null>(null)
  const makeCurrent = useMakeSemesterCurrent()

  const columns: Column<Semester>[] = [
    {
      key: 'name',
      header: t('structure.semesters.columns.name'),
      cell: (s) => <span className="font-medium">{s.name}</span>,
    },
    {
      key: 'dates',
      header: t('structure.semesters.columns.dates'),
      cell: (s) => `${formatDate(s.startDate)} – ${formatDate(s.endDate)}`,
    },
    {
      key: 'status',
      header: t('structure.semesters.columns.status'),
      cell: (s) =>
        s.isCurrent ? (
          <Badge variant="success">{t('structure.semesters.current')}</Badge>
        ) : (
          <Button
            size="sm"
            variant="secondary"
            loading={makeCurrent.isPending && makeCurrent.variables?.id === s.id}
            onClick={() =>
              makeCurrent.mutate(s, {
                onSuccess: () => toast.success(t('structure.saved')),
                onError: (e) => toast.error(errorText(t, e)),
              })
            }
          >
            {t('structure.semesters.makeCurrent')}
          </Button>
        ),
    },
    {
      key: 'actions',
      header: '',
      align: 'right',
      cell: (s) => (
        <RowMenu
          name={s.name}
          onEdit={() => setDialog({ semester: s })}
          onDelete={() => setToDelete(s)}
        />
      ),
    },
  ]

  return (
    <div className="flex flex-col gap-4">
      <div className="flex justify-end">
        <Button onClick={() => setDialog({})}>{t('structure.semesters.add')}</Button>
      </div>
      <DataTable
        columns={columns}
        rows={query.data}
        getRowId={(s) => s.id}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{
          title: t('structure.semesters.empty'),
          description: t('structure.semesters.emptyHint'),
        }}
      />
      {dialog && <SemesterDialog semester={dialog.semester} onClose={() => setDialog(null)} />}
      <DeleteDialog
        kind="semesters"
        target={toDelete}
        onClose={() => setToDelete(null)}
        remove={remove}
      />
    </div>
  )
}
