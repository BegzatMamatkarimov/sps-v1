import { MedalIcon } from 'lucide-react'
import type { TFunction } from 'i18next'
import type { RatingRow } from '@/api/student.types'
import type { Column } from '@/components/DataTable'
import { Badge } from '@/components/ui/badge'
import { formatGpa } from '@/lib/format'

// gold, silver, bronze: tokens only (no raw colours), the bronze one is the closest warm token
const MEDAL_TONE = ['text-warning', 'text-muted-foreground', 'text-danger'] as const

/** Table columns of the rating; the group column exists only for the course scope. */
export function ratingColumns(t: TFunction, withGroup: boolean): Column<RatingRow>[] {
  const columns: Column<RatingRow>[] = [
    {
      key: 'rank',
      header: t('student:rating.columns.rank'),
      align: 'right',
      cell: (r) => (
        <span className="inline-flex items-center justify-end gap-1.5">
          {r.rank <= 3 && (
            <MedalIcon className={`size-4 ${MEDAL_TONE[r.rank - 1]}`} aria-hidden data-medal />
          )}
          {r.rank}
        </span>
      ),
    },
    {
      key: 'student',
      header: t('student:rating.columns.student'),
      cell: (r) => (
        <span className="inline-flex items-center gap-2">
          {r.fullName}
          {r.isMe && <Badge variant="brand">{t('student:rating.you')}</Badge>}
        </span>
      ),
    },
  ]
  if (withGroup)
    columns.push({
      key: 'group',
      header: t('student:rating.columns.group'),
      cell: (r) => r.groupName,
    })
  columns.push(
    {
      key: 'gpa',
      header: t('student:rating.columns.gpa'),
      cell: (r) => formatGpa(r.gpa),
      align: 'right',
    },
    {
      key: 'points',
      header: t('student:rating.columns.points'),
      cell: (r) => r.points,
      align: 'right',
    },
    {
      key: 'score',
      header: t('student:rating.columns.score'),
      cell: (r) => formatGpa(r.score),
      align: 'right',
    },
  )
  return columns
}
