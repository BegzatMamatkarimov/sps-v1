import type { Achievement, AchievementInput } from '@/api/achievements.types'

// In-memory achievements of the mock mode (and of tests). The golden student has the two of
// docs/testing.md#golden; other students of group IS-23-1 add items for the advisor's inbox.

const GOLDEN = { studentId: 'u-student', studentName: 'Айгерим Талгатовна Касымова' }

function seed(): Achievement[] {
  return [
    {
      id: 'ach-golden-hackathon',
      ...GOLDEN,
      type: 'HACKATHON',
      title: 'Silk Road Data Challenge',
      date: '2026-10-11',
      level: 'WINNER',
      description: 'Первое место с проектом SmartCampus Navigator.',
      eventId: 'ev-past-1',
      status: 'APPROVED',
      points: 30,
      reviewedAt: '2026-10-14T09:30:00Z',
      reviewerName: 'Гульнара Сериковна Абдрахманова',
      reviewComment: 'Подтверждено, диплом проверен.',
      createdAt: '2026-10-12T08:00:00Z',
      file: { id: 'file-1', name: 'diploma.pdf', url: '/api/v1/uploads/file-1' },
      hackathon: {
        teamName: 'Byte Steppe',
        teamMembers: ['Айгерим Касымова', 'Данияр Сейткалиев', 'Мадина Искакова'],
        projectName: 'SmartCampus Navigator',
        projectDescription: 'Сервис, который помогает находить аудитории и планировать день.',
        githubUrl: 'https://github.com/byte-steppe/smartcampus-navigator',
        demoUrl: 'https://smartcampus-navigator.example.com',
      },
    },
    {
      id: 'ach-golden-cert',
      ...GOLDEN,
      type: 'CERTIFICATE',
      title: 'Certificate: PostgreSQL Fundamentals',
      date: '2026-11-03',
      level: 'PARTICIPANT',
      description: 'Онлайн-курс пройден, сертификат приложен.',
      status: 'PENDING',
      points: 0,
      createdAt: '2026-11-03T12:00:00Z',
    },
    {
      id: 'ach-p1',
      studentId: 'p1-1',
      studentName: 'Данияр Сейткалиев',
      type: 'OLYMPIAD',
      title: 'University programming olympiad',
      date: '2026-11-01',
      level: 'PRIZE',
      status: 'PENDING',
      points: 0,
      createdAt: '2026-11-02T10:00:00Z',
    },
    {
      id: 'ach-p2',
      studentId: 'p1-2',
      studentName: 'Мадина Искакова',
      type: 'HACKATHON',
      title: 'Campus Hack Autumn',
      date: '2026-10-25',
      level: 'FINALIST',
      status: 'PENDING',
      points: 0,
      createdAt: '2026-10-27T10:00:00Z',
      hackathon: {
        teamName: 'Null Pointers',
        teamMembers: ['Мадина Искакова', 'Арман Касенов'],
        projectName: 'QueueLess',
        githubUrl: 'https://github.com/null-pointers/queueless',
      },
    },
    {
      id: 'ach-p3',
      studentId: 'p1-3',
      studentName: 'Арман Касенов',
      type: 'SPORT',
      title: 'University chess tournament',
      date: '2026-09-20',
      level: 'WINNER',
      status: 'REJECTED',
      points: 0,
      reviewedAt: '2026-09-25T10:00:00Z',
      reviewerName: 'Гульнара Сериковна Абдрахманова',
      reviewComment: 'Нет подтверждающего документа, загрузите диплом и отправьте заново.',
      createdAt: '2026-09-22T10:00:00Z',
    },
  ]
}

let db: Achievement[] = seed()
let counter = 1

export function resetAchievements(): void {
  db = seed()
  counter = 1
}

export const achievementsDb = {
  all: () => db,
  forStudent: (studentId: string) => db.filter((a) => a.studentId === studentId),
  find: (id: string) => db.find((a) => a.id === id),
  add(studentId: string, studentName: string, input: AchievementInput): Achievement {
    const a: Achievement = {
      ...input,
      id: `ach-new-${counter++}`,
      studentId,
      studentName,
      status: 'PENDING',
      points: 0,
      createdAt: new Date().toISOString(),
    }
    db = [a, ...db]
    return a
  },
  /** Replaces the input fields; a rejected one goes back to pending and loses its review. */
  update(id: string, input: AchievementInput): Achievement | undefined {
    const old = db.find((a) => a.id === id)
    if (!old) return undefined
    const next: Achievement = {
      id: old.id,
      studentId: old.studentId,
      studentName: old.studentName,
      createdAt: old.createdAt,
      ...input,
      status: 'PENDING',
      points: 0,
    }
    db = db.map((a) => (a.id === id ? next : a))
    return next
  },
  remove(id: string): void {
    db = db.filter((a) => a.id !== id)
  },
  replace(next: Achievement): void {
    db = db.map((a) => (a.id === next.id ? next : a))
  },
}
