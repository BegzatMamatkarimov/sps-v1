import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useDeanGroups } from '@/api/dean'
import type { DeanGroupInfo } from '@/api/staff.types'
import { groupsApi } from '@/api/structure'
import { DataTable, type Column } from '@/components/DataTable'
import { Button } from '@/components/ui/button'
import { DASH } from '@/lib/format'
import { DeleteDialog } from './DeleteDialog'
import { GroupDialog } from './GroupDialog'
import { RowMenu } from './RowMenu'

/** Groups of the faculty: create, edit, delete (409 while students or offerings exist). */
export function GroupsTab() {
  const { t } = useTranslation('dean')
  const query = useDeanGroups()
  const remove = groupsApi.useDelete()
  const [dialog, setDialog] = useState<{ group?: DeanGroupInfo } | null>(null)
  const [toDelete, setToDelete] = useState<DeanGroupInfo | null>(null)

  const columns: Column<DeanGroupInfo>[] = [
    {
      key: 'name',
      header: t('structure.groups.columns.name'),
      cell: (g) => <span className="font-medium">{g.name}</span>,
      sortValue: (g) => g.name,
    },
    {
      key: 'course',
      header: t('structure.groups.columns.course'),
      cell: (g) => g.course,
      sortValue: (g) => g.course,
    },
    {
      key: 'advisor',
      header: t('structure.groups.columns.advisor'),
      cell: (g) => g.advisorName || DASH,
    },
    {
      key: 'students',
      header: t('structure.groups.columns.students'),
      cell: (g) => g.students,
      align: 'right',
    },
    {
      key: 'actions',
      header: '',
      align: 'right',
      cell: (g) => (
        <RowMenu
          name={g.name}
          onEdit={() => setDialog({ group: g })}
          onDelete={() => setToDelete(g)}
        />
      ),
    },
  ]

  return (
    <div className="flex flex-col gap-4">
      <div className="flex justify-end">
        <Button onClick={() => setDialog({})}>{t('structure.groups.add')}</Button>
      </div>
      <DataTable
        columns={columns}
        rows={query.data}
        getRowId={(g) => g.id}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: t('structure.groups.empty'), description: t('structure.groups.emptyHint') }}
      />
      {dialog && <GroupDialog group={dialog.group} onClose={() => setDialog(null)} />}
      <DeleteDialog
        kind="groups"
        target={toDelete}
        onClose={() => setToDelete(null)}
        remove={remove}
      />
    </div>
  )
}
