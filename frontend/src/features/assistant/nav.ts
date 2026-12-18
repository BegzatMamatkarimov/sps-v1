import { SparklesIcon } from 'lucide-react'
import type { NavItem } from '@/app/nav'

export const assistantNav: NavItem[] = [
  {
    to: '/assistant',
    labelKey: 'assistant',
    section: 'tools',
    icon: SparklesIcon,
    roles: ['STUDENT', 'TEACHER'],
  },
]
