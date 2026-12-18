import type { RatingMode, RatingResponse, RatingRow, RatingScope } from '@/api/student.types'

// Mock peers of the golden student (group IS-23-1 and the other group of the same course). The ranking
// follows docs/architecture.md#domain-calculations: score, then GPA, then name; ties share a place.

export interface Peer {
  id: string
  name: string
  group: string
  gpa: number
  points: number
}

const GOLDEN_ID = 'u-student'
const BONUS_MAX = 1
const POINTS_CAP = 100

const GROUP_1: [string, number, number][] = [
  ['Алия Нурпеисова', 3.92, 30],
  ['Данияр Сейткалиев', 3.85, 10],
  ['Мадина Искакова', 3.81, 0],
  ['Арман Касенов', 3.77, 20],
  ['Динара Алимбетова', 3.7, 0],
  ['Тимур Жаксыбеков', 3.66, 5],
  ['Анастасия Иванова', 3.61, 0],
  ['Руслан Мусаев', 3.55, 0],
  ['Асель Оспанова', 3.5, 10],
  ['Максим Петров', 3.44, 0],
  ['Жанар Байжанова', 3.4, 0],
  ['Кирилл Соколов', 3.31, 0],
  ['Полина Кузнецова', 3.25, 5],
  ['Назерке Темирханова', 3.18, 0],
  ['Егор Волков', 3.05, 0],
  ['Ксения Лебедева', 2.91, 10],
  ['Айгерим Талгатовна Касымова', 2.68, 30], // the golden student
  ['Илья Попов', 2.55, 0],
  ['Виктория Новикова', 2.4, 0],
  ['Азамат Козлов', 2.1, 0],
]

const GROUP_2: [string, number, number][] = [
  ['Салтанат Сейткалиева', 3.88, 20],
  ['Бекзат Нурпеисов', 3.74, 0],
  ['Томирис Алимбетова', 3.6, 15],
  ['Санжар Касенов', 3.52, 0],
  ['Камила Темирханова', 3.47, 0],
  ['Айдос Жаксыбеков', 3.39, 10],
  ['Дарья Искакова', 3.33, 0],
  ['Никита Мусаев', 3.26, 0],
  ['Ульяна Оспанова', 3.2, 5],
  ['Владислав Байжанов', 3.12, 0],
  ['Альбина Васильева', 3.02, 0],
  ['Андрей Попов', 2.95, 0],
  ['Мария Новикова', 2.86, 20],
  ['Нурсултан Волков', 2.77, 0],
  ['Екатерина Лебедева', 2.7, 0],
  ['Ерлан Козлов', 2.62, 0],
  ['Александр Иванов', 2.5, 0],
  ['Дмитрий Соколов', 2.35, 0],
  ['Артём Кузнецов', 2.2, 0],
  ['Алия Петрова', 1.95, 0],
]

export function mockPeers(scope: RatingScope): Peer[] {
  const make = (rows: [string, number, number][], group: string, idPrefix: string): Peer[] =>
    rows.map(([name, gpa, points], i) => ({
      id: name.startsWith('Айгерим') ? GOLDEN_ID : `${idPrefix}-${i}`,
      name,
      group,
      gpa,
      points,
    }))
  const first = make(GROUP_1, 'IS-23-1', 'p1')
  return scope === 'course' ? [...first, ...make(GROUP_2, 'IS-23-2', 'p2')] : first
}

function score(p: Peer, mode: RatingMode): number {
  if (mode === 'gpa') return p.gpa
  return p.gpa + (BONUS_MAX * Math.min(p.points, POINTS_CAP)) / POINTS_CAP
}

const same = (a: number, b: number) => Math.abs(a - b) < 1e-9

export function mockRating(mode: RatingMode, scope: RatingScope): RatingResponse {
  const sorted = mockPeers(scope)
    .map((p) => ({ p, score: score(p, mode) }))
    .sort(
      (a, b) =>
        (same(a.score, b.score) ? 0 : b.score - a.score) ||
        (same(a.p.gpa, b.p.gpa) ? 0 : b.p.gpa - a.p.gpa) ||
        a.p.name.localeCompare(b.p.name),
    )
  const items: RatingRow[] = sorted.map(({ p, score: s }, i) => {
    const prev = sorted[i - 1]
    const tie = prev && same(prev.score, s) && same(prev.p.gpa, p.gpa)
    return {
      rank: 0,
      studentId: p.id,
      fullName: p.name,
      groupName: p.group,
      gpa: Math.round(p.gpa * 100) / 100,
      points: p.points,
      score: Math.round(s * 100) / 100,
      isMe: p.id === GOLDEN_ID,
      // competition ranking, filled below
      ...(tie ? { rank: -1 } : {}),
    }
  })
  items.forEach((row, i) => {
    row.rank = row.rank === -1 ? (items[i - 1]?.rank ?? 1) : i + 1
  })
  return { items, me: items.find((r) => r.isMe)! }
}

export function mockPlace(mode: RatingMode): { place: number; of: number } {
  const r = mockRating(mode, 'group')
  return { place: r.me.rank, of: r.items.length }
}
