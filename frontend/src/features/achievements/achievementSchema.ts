import { z } from 'zod'

import { ACHIEVEMENT_LEVELS as LEVELS, ACHIEVEMENT_TYPES as TYPES } from '@/api/common'
import { todayISO } from '@/lib/format'

export { LEVELS, TYPES, todayISO }

const oneOf = (list: readonly string[]) => (v: string) => list.includes(v)

// Messages are field error codes (required, invalid, too_long, out_of_range) mapped to translated text.
export const achievementSchema = z
  .object({
    type: z.string().refine(oneOf(TYPES), 'required'),
    title: z.string().trim().min(1, 'required').max(120, 'too_long'),
    date: z.string().min(1, 'required'),
    level: z.string().refine(oneOf(LEVELS), 'required'),
    description: z.string().max(1000, 'too_long'),
    eventId: z.string(),
    fileId: z.string(),
    hackathon: z.object({
      teamName: z.string(),
      teamMembers: z.array(z.string()),
      projectName: z.string(),
      projectDescription: z.string(),
      githubUrl: z.string(),
      demoUrl: z.string(),
    }),
  })
  .superRefine((v, ctx) => {
    const issue = (path: (string | number)[], message: string) =>
      ctx.addIssue({ code: 'custom', path, message })
    if (v.date && v.date > todayISO()) issue(['date'], 'out_of_range') // not in the future
    if (v.type !== 'HACKATHON') return
    const h = v.hackathon
    if (!h.teamName.trim()) issue(['hackathon', 'teamName'], 'required')
    else if (h.teamName.length > 100) issue(['hackathon', 'teamName'], 'too_long')
    if (h.teamMembers.length === 0) issue(['hackathon', 'teamMembers'], 'required')
    if (!h.projectName.trim()) issue(['hackathon', 'projectName'], 'required')
    else if (h.projectName.length > 120) issue(['hackathon', 'projectName'], 'too_long')
    if (h.projectDescription.length > 1000) issue(['hackathon', 'projectDescription'], 'too_long')
    if (h.githubUrl.trim() && !h.githubUrl.trim().startsWith('https://github.com/'))
      issue(['hackathon', 'githubUrl'], 'invalid')
    if (h.demoUrl.trim() && !h.demoUrl.trim().startsWith('https://'))
      issue(['hackathon', 'demoUrl'], 'invalid')
  })

export type AchievementFormValues = z.infer<typeof achievementSchema>

export const EMPTY_VALUES: AchievementFormValues = {
  type: '',
  title: '',
  date: '',
  level: '',
  description: '',
  eventId: '',
  fileId: '',
  hackathon: {
    teamName: '',
    teamMembers: [],
    projectName: '',
    projectDescription: '',
    githubUrl: '',
    demoUrl: '',
  },
}
