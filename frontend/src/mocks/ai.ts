import type {
  AiModel,
  ChatMessage,
  ChatSession,
  ChatSessionDetail,
  ProviderStatus,
} from '@/api/ai.types'

// In-memory chat of the mock mode (and of tests): sessions with messages, per run.

interface Stored extends ChatSessionDetail {
  updatedAt: string
}

let sessions: Stored[] = []
let counter = 0

export function resetAi(): void {
  sessions = []
  counter = 0
}

const nextId = (prefix: string) => `${prefix}-${++counter}`

export const aiDb = {
  list(): ChatSession[] {
    return [...sessions]
      .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))
      .map((s) => ({ id: s.id, title: s.title, updatedAt: s.updatedAt }))
  },
  create(): ChatSession {
    const s: Stored = {
      id: nextId('sess'),
      title: '',
      messages: [],
      updatedAt: new Date().toISOString(),
    }
    sessions.push(s)
    return { id: s.id, title: s.title, updatedAt: s.updatedAt }
  },
  get(id: string): ChatSessionDetail | undefined {
    const s = sessions.find((x) => x.id === id)
    return s && { id: s.id, title: s.title, messages: [...s.messages] }
  },
  remove(id: string): boolean {
    const before = sessions.length
    sessions = sessions.filter((s) => s.id !== id)
    return sessions.length < before
  },
  add(
    id: string,
    role: ChatMessage['role'],
    content: string,
    model?: string,
  ): ChatMessage | undefined {
    const s = sessions.find((x) => x.id === id)
    if (!s) return undefined
    const m: ChatMessage = {
      id: nextId('msg'),
      role,
      content,
      createdAt: new Date().toISOString(),
      model,
    }
    s.messages.push(m)
    s.updatedAt = m.createdAt
    if (role === 'user' && s.title === '')
      s.title = Array.from(content.replace(/\s+/g, ' ').trim()).slice(0, 60).join('')
    return m
  },
}

/** The reply of the mock assistant: a tool step, then a short markdown answer with real-looking demo data. */
export function mockAnswer(question: string): { tool: string; text: string } {
  const q = question.toLowerCase()
  if (q.includes('риск') || q.includes('risk'))
    return {
      tool: 'get_my_risk',
      text: 'Сейчас у вас **средний** риск (3 балла):\n\n- посещаемость 79% — ниже порога 80%;\n- долг по дисциплине «Дискретная математика».\n\nПосещайте занятия и пересдайте экзамен — риск снизится.',
    }
  if (
    q.includes('хакатон') ||
    q.includes('меропр') ||
    q.includes('hackathon') ||
    q.includes('event')
  )
    return {
      tool: 'list_events',
      text: 'Ближайшие мероприятия:\n\n1. **Astana Hub Hackathon** — регистрация до 25 ноября.\n2. **Республиканская олимпиада по программированию** — регистрация до 5 декабря.\n\nПодробности: [каталог мероприятий](/student/events).',
    }
  return {
    tool: 'get_my_performance',
    text: 'Чтобы поднять рейтинг:\n\n- GPA тянет вниз **Дискретная математика** (итог 48, FX) — пересдача даст больше всего;\n- у вас 30 баллов за достижения: ещё одно подтверждённое достижение добавит до +0.30 к рейтингу «GPA + достижения».',
  }
}

/** Providers of the mock chain (a real deployment lists the ones with keys). */
export const mockModels: AiModel[] = [
  { provider: 'groq', model: 'openai/gpt-oss-120b' },
  { provider: 'gemini', model: 'gemini-2.5-flash' },
]

export const mockStatus: ProviderStatus[] = [
  {
    provider: 'groq',
    model: 'openai/gpt-oss-120b',
    configured: true,
    lastOkAt: '2026-10-01T09:30:00Z',
    okLastHour: 12,
    failLastHour: 1,
  },
  {
    provider: 'gemini',
    model: 'gemini-2.5-flash',
    configured: true,
    lastError: 'rate_limited',
    okLastHour: 0,
    failLastHour: 3,
  },
  {
    provider: 'openrouter',
    model: 'openai/gpt-oss-20b:free',
    configured: false,
    okLastHour: 0,
    failLastHour: 0,
  },
]
