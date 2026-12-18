import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useOfferingAttendance, useSaveAttendance } from '@/api/teacher'
import { ApiError } from '@/api/client'
import type { AttendanceStatus, OfferingHeader } from '@/api/teacher.types'
import { EmptyState } from '@/components/EmptyState'
import { ErrorState } from '@/components/ErrorState'
import { SegmentedControl } from '@/components/SegmentedControl'
import { TextField } from '@/components/TextField'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { errorText, fieldErrorText } from '@/lib/errors'
import { todayISO } from '@/lib/format'

const STATUSES: AttendanceStatus[] = ['PRESENT', 'LATE', 'ABSENT', 'EXCUSED']

/** Attendance of one day: a date (not in the future, inside the semester) and a status per student. */
export function AttendanceTab({
  offering,
  onDirty,
}: {
  offering: OfferingHeader
  onDirty: (count: number) => void
}) {
  const { t } = useTranslation('teacher')
  const [date, setDate] = useState<string | undefined>() // undefined: the server picks today
  const [edits, setEdits] = useState<Record<string, Record<string, AttendanceStatus>>>({}) // date → student → status
  const [dateError, setDateError] = useState<string>()
  const query = useOfferingAttendance(offering.id, date)
  const save = useSaveAttendance(offering.id)
  const day = query.data
  const mine = (day && edits[day.date]) || {}
  const statusOf = (id: string, stored?: AttendanceStatus) => mine[id] ?? stored
  const changed = day
    ? day.items.filter((i) => mine[i.studentId] && mine[i.studentId] !== i.status)
    : []
  // unsaved marks of the day on screen and of days the teacher has left meanwhile
  const pending =
    changed.length +
    Object.entries(edits).reduce(
      (n, [d, marks]) => (d === day?.date ? n : n + Object.keys(marks).length),
      0,
    )
  useEffect(() => onDirty(pending), [pending, onDirty])
  const max = [todayISO(), offering.endDate].sort()[0] // a day that has not come yet cannot be marked

  function setStatus(id: string, status: AttendanceStatus) {
    if (day) setEdits((e) => ({ ...e, [day.date]: { ...e[day.date], [id]: status } }))
  }

  function markAll() {
    if (!day) return
    setEdits((e) => ({
      ...e,
      [day.date]: Object.fromEntries(day.items.map((i) => [i.studentId, 'PRESENT' as const])),
    }))
  }

  function submit() {
    if (!day) return
    const items = changed.map((i) => ({ studentId: i.studentId, status: mine[i.studentId]! }))
    save.mutate(
      { date: day.date, items },
      {
        onSuccess: () => {
          setEdits((e) => ({ ...e, [day.date]: {} }))
          toast.success(t('attendance.saved'))
        },
        onError: (e) =>
          e instanceof ApiError && e.status === 422 && e.fields.date
            ? setDateError(fieldErrorText(t, e.fields.date))
            : toast.error(errorText(t, e)),
      },
    )
  }

  const count = (s: AttendanceStatus) =>
    day?.items.filter((i) => statusOf(i.studentId, i.status) === s).length ?? 0

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div className="w-48">
          <TextField
            label={t('attendance.date')}
            type="date"
            value={day?.date ?? date ?? ''}
            min={offering.startDate}
            max={max}
            error={dateError}
            onChange={(e) => {
              setDateError(undefined)
              if (e.target.value) setDate(e.target.value)
            }}
          />
        </div>
        <Button type="button" variant="secondary" disabled={!day} onClick={markAll}>
          {t('attendance.markAll')}
        </Button>
      </div>
      {query.isPending ? (
        <Skeleton className="h-48 w-full" aria-busy="true" />
      ) : query.isError || !day ? (
        <ErrorState onRetry={() => void query.refetch()} />
      ) : (
        <>
          {day.items.length === 0 ? (
            <EmptyState title={t('empty.students')} />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t('columns.student')}</TableHead>
                  <TableHead>{t('columns.status')}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {day.items.map((i) => (
                  <TableRow key={i.studentId}>
                    <TableCell>{i.fullName}</TableCell>
                    <TableCell>
                      <SegmentedControl
                        label={t('attendance.statusLabel', { name: i.fullName })}
                        value={statusOf(i.studentId, i.status) ?? ''}
                        options={STATUSES.map((s) => ({
                          value: s,
                          label: t(`attendance.statuses.${s}`),
                        }))}
                        onChange={(s) => setStatus(i.studentId, s)}
                      />
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-caption">
              {t('attendance.counts', {
                present: count('PRESENT'),
                late: count('LATE'),
                absent: count('ABSENT'),
                excused: count('EXCUSED'),
              })}
            </p>
            <Button
              type="button"
              loading={save.isPending}
              disabled={changed.length === 0}
              onClick={submit}
            >
              {t('attendance.save')}
            </Button>
          </div>
        </>
      )}
    </div>
  )
}
