import type { LucideIcon } from 'lucide-react'
import type { Role } from '@/api/common'
import { advisorNav } from '@/features/advisor/nav'
import { assistantNav } from '@/features/assistant/nav'
import { deanNav } from '@/features/dean/nav'
import { scheduleNav } from '@/features/schedule/nav'
import { studentNav } from '@/features/student/nav'
import { teacherNav } from '@/features/teacher/nav'

/** Sidebar groups; the label is `nav:sections.<id>`. Items of one section sit next to each other. */
export type NavSection = 'overview' | 'study' | 'work' | 'admin' | 'tools'

export interface NavItem {
  to: string
  /** i18n key in the `nav` namespace. */
  labelKey: string
  icon: LucideIcon
  /** Defaults to `overview`. */
  section?: NavSection
  roles: readonly Role[]
  /** A hook returning a count shown as a badge (e.g. the reviews waiting for the advisor). */
  useBadge?: () => number | undefined
}

/** Every feature contributes its items in its own nav.ts; the order here is the order in the sidebar. */
const ALL_NAV: NavItem[] = [
  ...studentNav,
  ...teacherNav,
  ...scheduleNav,
  ...advisorNav,
  ...deanNav,
  ...assistantNav,
]

export function navFor(role: Role): NavItem[] {
  return ALL_NAV.filter((i) => i.roles.includes(role))
}
