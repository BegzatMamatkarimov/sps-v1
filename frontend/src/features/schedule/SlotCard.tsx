import { DoorOpenIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import type { ScheduleSlot } from '@/api/schedule.types'
import { clock } from '@/lib/week'

interface Props {
  slot: ScheduleSlot
  /** The second line: the teacher for a student, the group for a teacher. */
  detail?: string
  /** Buttons of the card (the dean's menu). */
  actions?: ReactNode
}

/** One lesson: time range, subject, a detail line and the room. */
export function SlotCard({ slot, detail, actions }: Props) {
  return (
    <article className="bg-muted/40 flex items-start justify-between gap-2 rounded-md p-2">
      <div className="min-w-0">
        <p className="text-sm font-semibold tabular-nums">
          {clock(slot.startsAt)}–{clock(slot.endsAt)}
        </p>
        <p className="text-sm break-words">{slot.subject.name}</p>
        {detail && <p className="text-caption break-words">{detail}</p>}
        {slot.room && (
          <p className="text-caption mt-0.5 flex items-center gap-1">
            <DoorOpenIcon className="size-3.5" aria-hidden />
            {slot.room}
          </p>
        )}
      </div>
      {actions}
    </article>
  )
}
