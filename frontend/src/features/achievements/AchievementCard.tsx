import { ExternalLinkIcon, MoreVerticalIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import type { Achievement } from '@/api/achievements.types'
import { LevelBadge, StatusBadge, TypeIcon } from '@/components/badges'
import { IconButton } from '@/components/IconButton'
import { Card } from '@/components/ui/card'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { formatDate } from '@/lib/format'

interface Props {
  achievement: Achievement
  onDelete: (a: Achievement) => void
}

/** One achievement: type, title, date, level, status, points; kebab menu while it can still be changed. */
export function AchievementCard({ achievement: a, onDelete }: Props) {
  const { t } = useTranslation('achievements')
  const editable = a.status !== 'APPROVED'
  const github = a.hackathon?.githubUrl
  return (
    <Card className="gap-3 p-4">
      <div className="flex items-start gap-3">
        <Link
          to={`/student/achievements/${a.id}`}
          className="flex min-w-0 flex-1 items-start gap-3"
        >
          <TypeIcon type={a.type} className="text-muted-foreground mt-0.5 size-5 shrink-0" />
          <div className="min-w-0 flex-1">
            <div className="text-section-title truncate">{a.title}</div>
            <div className="text-caption mt-0.5">{formatDate(a.date)}</div>
            {a.hackathon && <div className="mt-1 text-sm">{a.hackathon.projectName}</div>}
          </div>
        </Link>
        <div className="flex shrink-0 flex-wrap items-center justify-end gap-2">
          <LevelBadge level={a.level} />
          <StatusBadge status={a.status} />
          {a.status === 'APPROVED' && (
            <span className="font-medium">{t('points', { points: a.points })}</span>
          )}
          {github && (
            <a
              href={github}
              target="_blank"
              rel="noreferrer"
              aria-label={t('projectLink')}
              className="text-muted-foreground hover:text-foreground inline-flex size-10 items-center justify-center"
            >
              <ExternalLinkIcon className="size-4" />
            </a>
          )}
          {editable && (
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <IconButton label={t('actions')}>
                  <MoreVerticalIcon />
                </IconButton>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem asChild>
                  <Link to={`/student/achievements/${a.id}/edit`}>{t('edit')}</Link>
                </DropdownMenuItem>
                <DropdownMenuItem variant="destructive" onSelect={() => onDelete(a)}>
                  {t('delete')}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          )}
        </div>
      </div>
      {a.status === 'REJECTED' && a.reviewComment && (
        <p className="bg-danger/12 text-danger rounded-md px-3 py-2 text-sm">
          {t('rejectedComment', { comment: a.reviewComment })}
        </p>
      )}
    </Card>
  )
}
