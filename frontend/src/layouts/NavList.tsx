import { NavLink } from 'react-router'
import { useTranslation } from 'react-i18next'
import type { NavItem, NavSection } from '@/app/nav'
import { cn } from '@/lib/utils'

/** The count badge of a nav item; a component of its own because the count comes from a hook. */
function NavBadge({
  useCount,
  compact,
}: {
  useCount: () => number | undefined
  compact?: boolean
}) {
  const count = useCount()
  if (!count) return null
  return (
    <span
      className={cn(
        'bg-brand text-primary-foreground rounded-full px-1.5 text-xs font-medium tabular-nums',
        compact ? 'absolute top-1 right-1 min-w-4 text-center' : 'ml-auto',
      )}
    >
      {count}
    </span>
  )
}

interface NavListProps {
  items: NavItem[]
  /** Icons only (collapsed sidebar). */
  compact?: boolean
  onNavigate?: () => void
}

/** Consecutive items of one section form a group; the section changes where the sidebar draws a label. */
function groupBySection(items: NavItem[]): { section: NavSection; items: NavItem[] }[] {
  const groups: { section: NavSection; items: NavItem[] }[] = []
  for (const item of items) {
    const section = item.section ?? 'overview'
    const last = groups.at(-1)
    if (last?.section === section) last.items.push(item)
    else groups.push({ section, items: [item] })
  }
  return groups
}

export function NavList({ items, compact, onNavigate }: NavListProps) {
  const { t } = useTranslation('nav')
  const groups = groupBySection(items)
  return (
    <ul className="flex flex-col">
      {groups.map(({ section, items: group }, index) => {
        const labelId = `nav-section-${index}`
        return (
          <li
            key={`${section}-${index}`}
            className={cn(index > 0 && (compact ? 'mt-2 border-t pt-2' : 'mt-4'))}
          >
            {index > 0 && !compact && (
              <span id={labelId} className="text-caption block px-3 pb-1">
                {t(`sections.${section}`)}
              </span>
            )}
            <ul
              className="flex flex-col gap-1"
              aria-labelledby={index > 0 && !compact ? labelId : undefined}
            >
              {group.map(({ to, labelKey, icon: Icon, useBadge }) => (
                <li key={to}>
                  <NavLink
                    to={to}
                    end
                    onClick={onNavigate}
                    title={compact ? t(labelKey) : undefined}
                    aria-label={compact ? t(labelKey) : undefined}
                    className={({ isActive }) =>
                      cn(
                        'relative flex h-10 items-center gap-3 rounded-md px-3 text-sm font-medium',
                        'transition-colors duration-(--duration-fast)',
                        isActive
                          ? 'bg-brand/12 text-foreground [&_svg]:text-brand before:bg-brand before:absolute before:inset-y-2 before:left-0 before:w-1 before:rounded-r-full'
                          : 'text-muted-foreground hover:bg-muted',
                        compact && 'justify-center px-0',
                      )
                    }
                  >
                    <Icon className="size-5 shrink-0" aria-hidden />
                    {!compact && <span className="truncate">{t(labelKey)}</span>}
                    {useBadge && <NavBadge useCount={useBadge} compact={compact} />}
                  </NavLink>
                </li>
              ))}
            </ul>
          </li>
        )
      })}
    </ul>
  )
}
