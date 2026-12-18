import { InboxIcon } from 'lucide-react'
import type { ReactNode } from 'react'

interface EmptyStateProps {
  title: string
  description?: string
  icon?: ReactNode
  /** Optional primary action. */
  action?: ReactNode
}

export function EmptyState({ title, description, icon, action }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center gap-2 px-6 py-12 text-center">
      <div className="relative mb-2" aria-hidden>
        <div className="bg-brand/12 text-brand flex size-16 items-center justify-center rounded-2xl [&_svg]:size-8">
          {icon ?? <InboxIcon />}
        </div>
        <span className="bg-chart-2/30 absolute -top-1 -right-2 size-3 rounded-full" />
        <span className="bg-chart-4/30 absolute -bottom-1 -left-2 size-2 rounded-full" />
      </div>
      <h2 className="text-section-title">{title}</h2>
      {description && <p className="text-muted-foreground max-w-sm">{description}</p>}
      {action && <div className="mt-2">{action}</div>}
    </div>
  )
}
