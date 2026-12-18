import { useTranslation } from 'react-i18next'
import type { Achievement } from '@/api/achievements.types'
import { useEvent } from '@/api/events'
import { LevelBadge } from '@/components/badges'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { DASH, formatDate } from '@/lib/format'

function Row({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="grid gap-1 py-2 sm:grid-cols-[180px_1fr]">
      <dt className="text-muted-foreground">{label}</dt>
      <dd>{children}</dd>
    </div>
  )
}

function CardShell({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{title}</h2>
      </CardHeader>
      <CardContent>{children}</CardContent>
    </Card>
  )
}

/** Type, date, level, points, description and the linked catalog event. */
export function DetailsCard({ a }: { a: Achievement }) {
  const { t } = useTranslation('achievements')
  const event = useEvent(a.eventId)
  return (
    <CardShell title={t('detail.details')}>
      <dl className="divide-y">
        <Row label={t('detail.fields.type')}>{t(`enums:achievementType.${a.type}`)}</Row>
        <Row label={t('detail.fields.date')}>{formatDate(a.date)}</Row>
        <Row label={t('detail.fields.level')}>
          <LevelBadge level={a.level} />
        </Row>
        {a.status === 'APPROVED' && <Row label={t('detail.fields.points')}>{a.points}</Row>}
        <Row label={t('detail.fields.description')}>{a.description ?? DASH}</Row>
        {a.eventId && (
          <Row label={t('detail.fields.event')}>
            {event.data?.url ? (
              <a
                href={event.data.url}
                target="_blank"
                rel="noreferrer"
                className="text-brand hover:underline"
              >
                {event.data.title}
              </a>
            ) : (
              (event.data?.title ?? DASH)
            )}
          </Row>
        )}
      </dl>
    </CardShell>
  )
}

/** Team, project and links of a hackathon. */
export function HackathonCard({ a }: { a: Achievement }) {
  const { t } = useTranslation('achievements')
  const h = a.hackathon
  if (!h) return null
  return (
    <CardShell title={t('detail.hackathon.title')}>
      <dl className="divide-y">
        <Row label={t('detail.hackathon.team')}>{h.teamName}</Row>
        <Row label={t('detail.hackathon.members')}>
          <ul className="flex flex-wrap gap-1.5">
            {h.teamMembers.map((m) => (
              <li key={m} className="bg-muted rounded-full px-3 py-0.5 text-sm">
                {m}
              </li>
            ))}
          </ul>
        </Row>
        <Row label={t('detail.hackathon.project')}>{h.projectName}</Row>
        {h.projectDescription && (
          <Row label={t('detail.hackathon.description')}>{h.projectDescription}</Row>
        )}
      </dl>
      {(h.githubUrl || h.demoUrl) && (
        <div className="mt-3 flex gap-2">
          {h.githubUrl && (
            <Button asChild variant="secondary" size="sm">
              <a href={h.githubUrl} target="_blank" rel="noreferrer">
                {t('detail.hackathon.github')}
              </a>
            </Button>
          )}
          {h.demoUrl && (
            <Button asChild variant="secondary" size="sm">
              <a href={h.demoUrl} target="_blank" rel="noreferrer">
                {t('detail.hackathon.demo')}
              </a>
            </Button>
          )}
        </div>
      )}
    </CardShell>
  )
}

/** The proof file with a button to open it. */
export function ProofCard({ a }: { a: Achievement }) {
  const { t } = useTranslation('achievements')
  return (
    <CardShell title={t('detail.proof.title')}>
      {a.file ? (
        <div className="flex items-center justify-between gap-3">
          <span className="min-w-0 truncate">{a.file.name}</span>
          <Button asChild variant="secondary" size="sm">
            <a href={a.file.url} target="_blank" rel="noreferrer">
              {t('detail.proof.view')}
            </a>
          </Button>
        </div>
      ) : (
        <p className="text-muted-foreground">{t('detail.proof.none')}</p>
      )}
    </CardShell>
  )
}

/** The advisor's decision; shown only after the review. */
export function ReviewCard({ a }: { a: Achievement }) {
  const { t } = useTranslation('achievements')
  if (a.status === 'PENDING') return null
  return (
    <CardShell title={t('detail.review.title')}>
      <dl className="divide-y">
        <Row label={t('detail.review.decision')}>
          {a.status === 'APPROVED' ? t('detail.review.approved') : t('detail.review.rejected')}
        </Row>
        <Row label={t('detail.review.reviewer')}>{a.reviewerName ?? DASH}</Row>
        <Row label={t('detail.review.date')}>{formatDate(a.reviewedAt)}</Row>
        {a.reviewComment && <Row label={t('detail.review.comment')}>{a.reviewComment}</Row>}
      </dl>
    </CardShell>
  )
}
