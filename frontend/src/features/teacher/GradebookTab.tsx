import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useSaveGrades } from '@/api/teacher'
import type { OfferingDetail } from '@/api/teacher.types'
import { ApiError } from '@/api/client'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { EmptyState } from '@/components/EmptyState'
import { errorText } from '@/lib/errors'
import { DASH } from '@/lib/format'
import { cn } from '@/lib/utils'
import { GradeCell } from './GradeCell'
import { cellKey, KINDS, pendingOf, scoreText, serverScore } from './gradebook'
import { SaveBar } from './SaveBar'

/** The gradebook: inline score inputs, dirty tracking, a sticky save bar, totals from the server. */
export function GradebookTab({
  detail,
  onDirty,
}: {
  detail: OfferingDetail
  onDirty: (count: number) => void
}) {
  const { t } = useTranslation('teacher')
  const save = useSaveGrades(detail.offering.id)
  const [edits, setEdits] = useState<Record<string, string>>({})
  const [rejected, setRejected] = useState<Set<string>>(new Set()) // cells the server refused
  const { changes, invalid, dirty } = pendingOf(detail.students, edits)
  const unsaved = dirty.size

  useEffect(() => onDirty(unsaved), [unsaved, onDirty])

  function edit(studentId: string, kind: (typeof KINDS)[number], raw: string) {
    const key = cellKey(studentId, kind)
    setEdits((prev) => ({ ...prev, [key]: raw }))
    setRejected((prev) => {
      if (!prev.has(key)) return prev
      const next = new Set(prev)
      next.delete(key)
      return next
    })
  }

  function submit() {
    save.mutate(changes, {
      onSuccess: () => {
        setEdits({})
        setRejected(new Set())
        toast.success(t('gradebook.saved'))
      },
      onError: (e) => {
        const cells = new Set<string>()
        if (e instanceof ApiError && e.status === 422) {
          for (const path of Object.keys(e.fields)) {
            const i = /^items\[(\d+)\]/.exec(path)?.[1]
            const c = i === undefined ? undefined : changes[Number(i)]
            if (c) cells.add(cellKey(c.studentId, c.kind))
          }
        }
        if (cells.size > 0) setRejected(cells)
        else toast.error(errorText(t, e))
      },
    })
  }

  return (
    <div>
      <p className="text-caption mb-2">{t('gradebook.hint')}</p>
      <p id="grade-invalid" className="sr-only">
        {t('gradebook.invalid')}
      </p>
      {detail.students.length === 0 ? (
        <EmptyState title={t('empty.students')} />
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('columns.student')}</TableHead>
              {KINDS.map((k) => (
                <TableHead key={k} className="text-right">
                  {t(`columns.${k === 'EXAM' ? 'exam' : k.toLowerCase()}`)}
                </TableHead>
              ))}
              <TableHead className="text-right">{t('columns.total')}</TableHead>
              <TableHead>{t('columns.letter')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {detail.students.map((s, row) => {
              const rowDirty = KINDS.some((k) => dirty.has(cellKey(s.studentId, k)))
              return (
                <TableRow key={s.studentId}>
                  <TableCell>{s.fullName}</TableCell>
                  {KINDS.map((kind, col) => {
                    const key = cellKey(s.studentId, kind)
                    const kindName = t(`columns.${kind === 'EXAM' ? 'exam' : kind.toLowerCase()}`)
                    return (
                      <TableCell key={kind} className="text-right">
                        <GradeCell
                          value={edits[key] ?? scoreText(serverScore(s, kind))}
                          label={t('gradebook.cellLabel', { kind: kindName, name: s.fullName })}
                          invalid={invalid.has(key) || rejected.has(key)}
                          dirty={dirty.has(key)}
                          row={row}
                          col={col}
                          onChange={(v) => edit(s.studentId, kind, v)}
                        />
                      </TableCell>
                    )
                  })}
                  {/* weights and the scale live on the server: until the save, a changed row keeps its stored total, dimmed */}
                  <TableCell className={cn('text-right', rowDirty && 'text-muted-foreground')}>
                    {s.total ?? DASH}
                  </TableCell>
                  <TableCell className={cn(rowDirty && 'text-muted-foreground')}>
                    {s.letter ?? DASH}
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      )}
      {unsaved > 0 && (
        <SaveBar
          count={unsaved}
          canSave={invalid.size === 0 && changes.length > 0}
          saving={save.isPending}
          onDiscard={() => {
            setEdits({})
            setRejected(new Set())
          }}
          onSave={submit}
        />
      )}
    </div>
  )
}
