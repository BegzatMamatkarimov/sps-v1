import type { EventInput, EventItem } from '@/api/events.types'

// Mock events relative to today, like the seed: 6 upcoming (5 hackathons overall) and 4 past.
const DAY = 86_400_000
const day = (offset: number) => new Date(Date.now() + offset * DAY).toISOString().slice(0, 10)

function seed(): EventItem[] {
  const e = (
    id: string,
    type: EventItem['type'],
    title: string,
    organizer: string,
    start: number,
    length: number,
    extra: Partial<EventItem> = {},
  ): EventItem => ({
    id,
    type,
    title,
    description: 'Описание мероприятия.',
    organizer,
    startDate: day(start),
    endDate: day(start + length - 1),
    tags: [],
    isOnline: false,
    ...extra,
  })
  return [
    e('ev-up-1', 'HACKATHON', 'Steppe Hack 2027', 'IT Union of Kazakhstan', 21, 2, {
      city: 'Astana',
      url: 'https://steppehack.example.kz',
      registrationDeadline: day(16),
      tags: ['hackathon', 'govtech'],
    }),
    e('ev-up-2', 'HACKATHON', 'Altyn Code Student Cup', 'Altyn Code Community', 45, 2, {
      city: 'Almaty',
      registrationDeadline: day(38),
      tags: ['hackathon', 'students'],
    }),
    e('ev-up-3', 'HACKATHON', 'Qazaq AI Sprint', 'Qazaq AI Lab', 60, 3, {
      isOnline: true,
      tags: ['ai', 'online'],
    }),
    e(
      'ev-up-4',
      'OLYMPIAD',
      'Open Programming Olympiad of Universities',
      'Association of IT Universities',
      30,
      1,
      { city: 'Karaganda', registrationDeadline: day(5), tags: ['olympiad'] },
    ),
    e(
      'ev-up-5',
      'CONFERENCE',
      'Digital Kazakhstan: Student Research Conference',
      'Faculty of Information Technology',
      75,
      2,
      { city: 'Astana' },
    ),
    e('ev-up-6', 'OTHER', 'Careers in IT: Open Day', 'Career Center', 12, 1, { city: 'Astana' }),
    e('ev-past-1', 'HACKATHON', 'Silk Road Data Challenge', 'Silk Road Tech Hub', -35, 2, {
      city: 'Almaty',
    }),
    e('ev-past-2', 'HACKATHON', 'Campus Hack Autumn', 'Student Council', -80, 2, {
      city: 'Astana',
    }),
    e(
      'ev-past-3',
      'OLYMPIAD',
      'Republican Olympiad in Discrete Mathematics',
      'Olympiad committee',
      -60,
      1,
      { city: 'Shymkent' },
    ),
    e(
      'ev-past-4',
      'CONFERENCE',
      'Software Engineering Practice Days',
      'Qazaq Software Guild',
      -110,
      2,
      { isOnline: true },
    ),
  ]
}

let db = seed()
let counter = 1

export function resetEvents(): void {
  db = seed()
  counter = 1
}

export const eventsDb = {
  all: () => db,
  find: (id: string) => db.find((x) => x.id === id),
  add(input: EventInput): EventItem {
    const ev: EventItem = {
      ...input,
      description: input.description ?? '',
      id: `ev-new-${counter++}`,
    }
    db = [...db, ev]
    return ev
  },
  update(id: string, input: EventInput): EventItem | undefined {
    if (!db.some((x) => x.id === id)) return undefined
    const ev: EventItem = { ...input, description: input.description ?? '', id }
    db = db.map((x) => (x.id === id ? ev : x))
    return ev
  },
  remove(id: string): void {
    db = db.filter((x) => x.id !== id)
  },
}
