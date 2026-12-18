import type { Achievement, AchievementInput } from '@/api/achievements.types'
import type { AchievementLevel, AchievementType } from '@/api/common'
import { EMPTY_VALUES, type AchievementFormValues } from './achievementSchema'

const opt = (s: string) => (s.trim() === '' ? undefined : s.trim())

/** The request body: empty strings are dropped, the hackathon block exists only for hackathons. */
export function toInput(v: AchievementFormValues): AchievementInput {
  const h = v.hackathon
  return {
    type: v.type as AchievementType,
    title: v.title.trim(),
    date: v.date,
    level: v.level as AchievementLevel,
    description: opt(v.description),
    fileId: opt(v.fileId),
    eventId: opt(v.eventId),
    hackathon:
      v.type === 'HACKATHON'
        ? {
            teamName: h.teamName.trim(),
            teamMembers: h.teamMembers,
            projectName: h.projectName.trim(),
            projectDescription: opt(h.projectDescription),
            githubUrl: opt(h.githubUrl),
            demoUrl: opt(h.demoUrl),
          }
        : undefined,
  }
}

/** Form values of an existing achievement (edit mode). */
export function fromAchievement(a: Achievement): AchievementFormValues {
  return {
    ...EMPTY_VALUES,
    type: a.type,
    title: a.title,
    date: a.date,
    level: a.level,
    description: a.description ?? '',
    eventId: a.eventId ?? '',
    fileId: a.file?.id ?? '',
    hackathon: {
      teamName: a.hackathon?.teamName ?? '',
      teamMembers: a.hackathon?.teamMembers ?? [],
      projectName: a.hackathon?.projectName ?? '',
      projectDescription: a.hackathon?.projectDescription ?? '',
      githubUrl: a.hackathon?.githubUrl ?? '',
      demoUrl: a.hackathon?.demoUrl ?? '',
    },
  }
}
