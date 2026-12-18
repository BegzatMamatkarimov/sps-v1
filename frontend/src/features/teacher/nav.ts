import { LayoutDashboardIcon } from 'lucide-react'
import type { NavItem } from '@/app/nav'

export const teacherNav: NavItem[] = [
  { to: '/teacher', labelKey: 'dashboard', icon: LayoutDashboardIcon, roles: ['TEACHER'] },
]
