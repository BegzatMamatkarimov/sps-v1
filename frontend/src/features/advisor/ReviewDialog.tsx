import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import type { Achievement } from '@/api/achievements.types'
import { useReview } from '@/api/advisor'
import type { PointsTable } from '@/api/advisor.types'
import { ApiError } from '@/api/client'
import { ACHIEVEMENT_LEVELS, type AchievementLevel } from '@/api/common'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Field, FieldError, FieldLabel } from '@/components/ui/field'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import {
  DetailsCard,
  HackathonCard,
  ProofCard,
  ReviewCard,
} from '@/features/achievements/DetailCards'
import { errorText, fieldErrorText } from '@/lib/errors'
import { DASH } from '@/lib/format'

const LEVELS = ACHIEVEMENT_LEVELS

interface Props {
  achievement: Achievement
  points: PointsTable | undefined
  onClose: () => void
}

/** The review dialog: all fields, the level (editable), a live points line, a comment and the decision. */
export function ReviewDialog({ achievement: a, points, onClose }: Props) {
  const { t } = useTranslation(['advisor', 'achievements']) // the detail cards below use the achievements namespace
  const review = useReview(a.id)
  const [level, setLevel] = useState<AchievementLevel>(a.level)
  const [comment, setComment] = useState('')
  const [commentError, setCommentError] = useState<string | null>(null)
  const pending = a.status === 'PENDING'
  const deciding = review.isPending ? review.variables?.decision : undefined
  const awarded = points?.[a.type]?.[level]

  function decide(decision: 'APPROVE' | 'REJECT') {
    if (decision === 'REJECT' && comment.trim() === '') {
      setCommentError(fieldErrorText(t, 'required')) // the comment is required for a rejection
      return
    }
    setCommentError(null)
    review.mutate(
      {
        decision,
        level: decision === 'APPROVE' ? level : undefined,
        comment: comment.trim() || undefined,
      },
      {
        onSuccess: () => {
          toast.success(t(decision === 'APPROVE' ? 'reviews.approved' : 'reviews.rejected'))
          onClose()
        },
        onError: (e) => {
          if (e instanceof ApiError && e.status === 422 && e.fields.comment)
            setCommentError(fieldErrorText(t, e.fields.comment))
          else toast.error(errorText(t, e))
        },
      },
    )
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-[560px]">
        <DialogHeader>
          <DialogTitle>{t('reviews.dialog.title', { title: a.title })}</DialogTitle>
          <DialogDescription>
            {t('reviews.dialog.student', { name: a.studentName ?? '' })}
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-3">
          <DetailsCard a={a} />
          <HackathonCard a={a} />
          <ProofCard a={a} />
          <ReviewCard a={a} />
          {pending && (
            <>
              <Field>
                <FieldLabel htmlFor="review-level">{t('reviews.dialog.level')}</FieldLabel>
                <Select value={level} onValueChange={(v) => setLevel(v as AchievementLevel)}>
                  <SelectTrigger id="review-level" className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {LEVELS.map((l) => (
                      <SelectItem key={l} value={l}>
                        {t(`enums:achievementLevel.${l}`)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
              <p className="font-medium" data-testid="points-line">
                {t('reviews.dialog.points', { points: awarded ?? DASH })}
              </p>
              <Field data-invalid={commentError ? true : undefined}>
                <FieldLabel htmlFor="review-comment">{t('reviews.dialog.comment')}</FieldLabel>
                <Textarea
                  id="review-comment"
                  rows={3}
                  value={comment}
                  aria-invalid={!!commentError || undefined}
                  onChange={(e) => setComment(e.target.value)}
                />
                {commentError ? (
                  <FieldError>{commentError}</FieldError>
                ) : (
                  <p className="text-caption">{t('reviews.dialog.commentHint')}</p>
                )}
              </Field>
            </>
          )}
        </div>
        <DialogFooter>
          <Button variant="secondary" disabled={review.isPending} onClick={onClose}>
            {pending ? t('common:cancel') : t('reviews.dialog.close')}
          </Button>
          {pending && (
            <>
              <Button
                variant="destructive"
                loading={deciding === 'REJECT'}
                disabled={review.isPending}
                onClick={() => decide('REJECT')}
              >
                {t('reviews.dialog.reject')}
              </Button>
              <Button
                loading={deciding === 'APPROVE'}
                disabled={review.isPending}
                onClick={() => decide('APPROVE')}
              >
                {t('reviews.dialog.approve')}
              </Button>
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
