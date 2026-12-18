import {
  BarChart3Icon,
  BrainCircuitIcon,
  CalendarClockIcon,
  CalendarDaysIcon,
  FileSpreadsheetIcon,
  NetworkIcon,
  SlidersHorizontalIcon,
  UserCogIcon,
  UsersIcon,
} from 'lucide-react'
import type { NavItem } from '@/app/nav'

const roles = ['DEAN'] as const

export const deanNav: NavItem[] = [
  { to: '/dean', labelKey: 'analytics', icon: BarChart3Icon, roles },
  { to: '/dean/students', labelKey: 'students', section: 'work', icon: UsersIcon, roles },
  { to: '/dean/events', labelKey: 'events', section: 'work', icon: CalendarDaysIcon, roles },
  { to: '/dean/users', labelKey: 'users', section: 'admin', icon: UserCogIcon, roles },
  { to: '/dean/structure', labelKey: 'structure', section: 'admin', icon: NetworkIcon, roles },
  { to: '/dean/schedule', labelKey: 'schedule', section: 'admin', icon: CalendarClockIcon, roles },
  { to: '/dean/import', labelKey: 'import', section: 'admin', icon: FileSpreadsheetIcon, roles },
  {
    to: '/dean/settings',
    labelKey: 'settings',
    section: 'admin',
    icon: SlidersHorizontalIcon,
    roles,
  },
  {
    to: '/dean/risk-model',
    labelKey: 'riskModel',
    section: 'admin',
    icon: BrainCircuitIcon,
    roles,
  },
]
