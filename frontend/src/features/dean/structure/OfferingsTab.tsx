import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useDeanGroups } from '@/api/dean'
import { useSemesters } from '@/api/student'
import { offeringsApi, useDeanOfferings } from '@/api/structure'
import type { StructOffering } from '@/api/structure.types'
import { DataTable, type Column } from '@/components/DataTable'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { DeleteDialog } from './DeleteDialog'
import { OfferingDialog } from './OfferingDialog'
import { RowMenu } from './RowMenu'

const ALL = 'all'

/** Offerings with semester and group filters. Grades or attendance block a delete (409). */
export function OfferingsTab() {
  const { t } = useTranslation('dean')
  const [semesterId, setSemesterId] = useState(ALL)
  const [groupId, setGroupId] = useState(ALL)
  const semesters = useSemesters()
  const groups = useDeanGroups()
  const query = useDeanOfferings({
    semesterId: semesterId === ALL ? undefined : semesterId,
    groupId: groupId === ALL ? undefined : groupId,
  })
  const remove = offeringsApi.useDelete()
  const [dialog, setDialog] = useState<{ offering?: StructOffering } | null>(null)
  const [toDelete, setToDelete] = useState<StructOffering | null>(null)

  const columns: Column<StructOffering>[] = [
    {
      key: 'subject',
      header: t('structure.offerings.columns.subject'),
      cell: (o) => (
        <div>
          <div className="font-medium">{o.subject.name}</div>
          <div className="text-caption">{o.subject.code}</div>
        </div>
      ),
      sortValue: (o) => o.subject.name,
    },
    {
      key: 'group',
      header: t('structure.offerings.columns.group'),
      cell: (o) => o.group.name,
      sortValue: (o) => o.group.name,
    },
    {
      key: 'teacher',
      header: t('structure.offerings.columns.teacher'),
      cell: (o) => o.teacher.name,
      sortValue: (o) => o.teacher.name,
    },
    {
      key: 'semester',
      header: t('structure.offerings.columns.semester'),
      cell: (o) => o.semester.name,
    },
    {
      key: 'actions',
      header: '',
      align: 'right',
      cell: (o) => (
        <RowMenu
          name={`${o.subject.code} · ${o.group.name}`}
          onEdit={() => setDialog({ offering: o })}
          onDelete={() => setToDelete(o)}
        />
      ),
    },
  ]

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap gap-3">
          <Select value={semesterId} onValueChange={setSemesterId}>
            <SelectTrigger aria-label={t('structure.offerings.semesterLabel')} className="w-56">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ALL}>{t('structure.offerings.semesterAll')}</SelectItem>
              {(semesters.data ?? []).map((s) => (
                <SelectItem key={s.id} value={s.id}>
                  {s.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Select value={groupId} onValueChange={setGroupId}>
            <SelectTrigger aria-label={t('structure.offerings.groupLabel')} className="w-48">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ALL}>{t('structure.offerings.groupAll')}</SelectItem>
              {(groups.data ?? []).map((g) => (
                <SelectItem key={g.id} value={g.id}>
                  {g.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <Button onClick={() => setDialog({})}>{t('structure.offerings.add')}</Button>
      </div>
      <DataTable
        columns={columns}
        rows={query.data}
        getRowId={(o) => o.id}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{
          title: t('structure.offerings.empty'),
          description: t('structure.offerings.emptyHint'),
        }}
      />
      {dialog && <OfferingDialog offering={dialog.offering} onClose={() => setDialog(null)} />}
      <DeleteDialog
        kind="offerings"
        target={
          toDelete && { id: toDelete.id, name: `${toDelete.subject.code} · ${toDelete.group.name}` }
        }
        onClose={() => setToDelete(null)}
        remove={remove}
      />
    </div>
  )
}
