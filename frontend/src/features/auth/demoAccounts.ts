import type { Role } from '@/api/common'

/** Demo accounts of the seed (docs/data-model.md#seed); the password is the same for all. */
export const DEMO_PASSWORD = 'demo1234'

export const DEMO_ACCOUNTS: { role: Role; email: string }[] = [
  { role: 'STUDENT', email: 'student@demo.kz' },
  { role: 'TEACHER', email: 'teacher@demo.kz' },
  { role: 'ADVISOR', email: 'advisor@demo.kz' },
  { role: 'DEAN', email: 'dean@demo.kz' },
]

/** `VITE_DEMO_ACCOUNTS=false` (a build argument of the public deployment) hides the demo chips. Read at call time. */
export function demoAccountsEnabled(): boolean {
  return import.meta.env.VITE_DEMO_ACCOUNTS !== 'false'
}
