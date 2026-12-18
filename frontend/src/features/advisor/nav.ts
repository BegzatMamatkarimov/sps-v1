import { ClipboardCheckIcon, LayoutDashboardIcon, TrophyIcon, UsersIcon } from 'lucide-react'
import type { NavItem } from '@/app/nav'
import { usePendingReviewCount } from '@/api/advisor'

const roles = ['ADVISOR'] as const

export const advisorNav: NavItem[] = [
  { to: '/advisor', labelKey: 'dashboard', icon: LayoutDashboardIcon, roles },
  { to: '/advisor/students', labelKey: 'students', section: 'work', icon: UsersIcon, roles },
  {
    to: '/advisor/reviews',
    labelKey: 'reviews',
    section: 'work',
    icon: ClipboardCheckIcon,
    roles,
    useBadge: usePendingReviewCount,
  },
  { to: '/advisor/rating', labelKey: 'rating', section: 'work', icon: TrophyIcon, roles },
]
