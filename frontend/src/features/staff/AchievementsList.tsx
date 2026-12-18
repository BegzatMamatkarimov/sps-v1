import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { Achievement } from '@/api/achievements.types'
import { EmptyState } from '@/components/EmptyState'
import { LevelBadge, StatusBadge, TypeIcon } from '@/components/badges'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  DetailsCard,
  HackathonCard,
  ProofCard,
  ReviewCard,
} from '@/features/achievements/DetailCards'
import { formatDate } from '@/lib/format'

/** The student's achievements as a list; a click opens a read-only dialog with all the fields. */
export function AchievementsList({ items }: { items: Achievement[] }) {
  const { t } = useTranslation(['staff', 'enums', 'achievements'])
  const [open, setOpen] = useState<Achievement | null>(null)
  if (items.length === 0) return <EmptyState title={t('staff:achievements.empty')} />
  return (
    <>
      <ul className="divide-y rounded-lg border">
        {items.map((a) => (
          <li key={a.id}>
            <button
              type="button"
              aria-label={t('staff:achievements.open', { title: a.title })}
              className="hover:bg-muted flex w-full items-center gap-3 px-4 py-3 text-left"
              onClick={() => setOpen(a)}
            >
              <TypeIcon type={a.type} className="text-muted-foreground size-5 shrink-0" />
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium">{a.title}</span>
                <span className="text-caption">
                  {t(`enums:achievementType.${a.type}`)} · {formatDate(a.date)}
                </span>
              </span>
              <LevelBadge level={a.level} />
              <StatusBadge status={a.status} />
            </button>
          </li>
        ))}
      </ul>
      <Dialog open={!!open} onOpenChange={(o) => !o && setOpen(null)}>
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-[560px]">
          {open && (
            <>
              <DialogHeader>
                <DialogTitle>{open.title}</DialogTitle>
                <DialogDescription>{t('staff:achievements.dialog')}</DialogDescription>
              </DialogHeader>
              <div className="flex flex-col gap-3">
                <DetailsCard a={open} />
                <HackathonCard a={open} />
                <ProofCard a={open} />
                <ReviewCard a={open} />
              </div>
            </>
          )}
        </DialogContent>
      </Dialog>
    </>
  )
}
