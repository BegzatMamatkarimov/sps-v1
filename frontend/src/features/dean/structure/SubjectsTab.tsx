import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { subjectsApi, useDeanSubjects } from '@/api/structure'
import type { Subject } from '@/api/structure.types'
import { DataTable, type Column } from '@/components/DataTable'
import { Button } from '@/components/ui/button'
import { DeleteDialog } from './DeleteDialog'
import { RowMenu } from './RowMenu'
import { SubjectDialog } from './SubjectDialog'

/** Subjects of the catalog: create, edit, delete (409 while offerings use the subject). */
export function SubjectsTab() {
  const { t } = useTranslation('dean')
  const query = useDeanSubjects()
  const remove = subjectsApi.useDelete()
  const [dialog, setDialog] = useState<{ subject?: Subject } | null>(null)
  const [toDelete, setToDelete] = useState<Subject | null>(null)

  const columns: Column<Subject>[] = [
    {
      key: 'code',
      header: t('structure.subjects.columns.code'),
      cell: (s) => <span className="font-medium">{s.code}</span>,
      sortValue: (s) => s.code,
    },
    {
      key: 'name',
      header: t('structure.subjects.columns.name'),
      cell: (s) => s.name,
      sortValue: (s) => s.name,
    },
    {
      key: 'credits',
      header: t('structure.subjects.columns.credits'),
      cell: (s) => s.credits,
      align: 'right',
    },
    {
      key: 'offerings',
      header: t('structure.subjects.columns.offerings'),
      cell: (s) => s.offerings,
      align: 'right',
    },
    {
      key: 'actions',
      header: '',
      align: 'right',
      cell: (s) => (
        <RowMenu
          name={s.code}
          onEdit={() => setDialog({ subject: s })}
          onDelete={() => setToDelete(s)}
        />
      ),
    },
  ]

  return (
    <div className="flex flex-col gap-4">
      <div className="flex justify-end">
        <Button onClick={() => setDialog({})}>{t('structure.subjects.add')}</Button>
      </div>
      <DataTable
        columns={columns}
        rows={query.data}
        getRowId={(s) => s.id}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{
          title: t('structure.subjects.empty'),
          description: t('structure.subjects.emptyHint'),
        }}
      />
      {dialog && <SubjectDialog subject={dialog.subject} onClose={() => setDialog(null)} />}
      <DeleteDialog
        kind="subjects"
        target={toDelete && { id: toDelete.id, name: toDelete.code }}
        onClose={() => setToDelete(null)}
        remove={remove}
      />
    </div>
  )
}
