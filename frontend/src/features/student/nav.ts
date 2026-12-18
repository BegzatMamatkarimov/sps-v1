import {
  AwardIcon,
  CalendarCheckIcon,
  CalendarDaysIcon,
  GraduationCapIcon,
  LayoutDashboardIcon,
  TrophyIcon,
} from 'lucide-react'
import type { NavItem } from '@/app/nav'

const roles = ['STUDENT'] as const

export const studentNav: NavItem[] = [
  { to: '/student', labelKey: 'dashboard', icon: LayoutDashboardIcon, roles },
  { to: '/student/grades', labelKey: 'grades', section: 'study', icon: GraduationCapIcon, roles },
  {
    to: '/student/attendance',
    labelKey: 'attendance',
    section: 'study',
    icon: CalendarCheckIcon,
    roles,
  },
  { to: '/student/rating', labelKey: 'rating', section: 'study', icon: TrophyIcon, roles },
  {
    to: '/student/achievements',
    labelKey: 'achievements',
    section: 'study',
    icon: AwardIcon,
    roles,
  },
  { to: '/student/events', labelKey: 'events', section: 'study', icon: CalendarDaysIcon, roles },
]
