import { CalendarClockIcon } from 'lucide-react'
import type { NavItem } from '@/app/nav'

// One page for two roles, so two items: the student's sits in "Study", the teacher's in "Work".
export const scheduleNav: NavItem[] = [
  {
    to: '/schedule',
    labelKey: 'schedule',
    section: 'study',
    icon: CalendarClockIcon,
    roles: ['STUDENT'],
  },
  {
    to: '/schedule',
    labelKey: 'schedule',
    section: 'work',
    icon: CalendarClockIcon,
    roles: ['TEACHER'],
  },
]
