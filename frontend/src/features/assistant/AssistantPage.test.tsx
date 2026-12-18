import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { aiDb } from '@/mocks/ai'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)
const enc = new TextEncoder()
const block = (event: string, data: unknown) =>
  enc.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`)

const firstChat = () => {
  const first = aiDb.list()[0]
  return first && aiDb.get(first.id)
}
const composer = () => screen.getByRole('textbox', { name: t('assistant:composer.label') })
const sendButton = () => screen.getByRole('button', { name: t('assistant:composer.send') })

async function open(as: 'STUDENT' | 'TEACHER' = 'STUDENT', path = '/assistant') {
  const view = renderApp(path, { as })
  await screen.findByText(t('assistant:empty.title'))
  return view
}

describe('empty state', () => {
  it('offers four suggestions to a student and three to a teacher', async () => {
    await open('STUDENT')
    const chips = within(screen.getByRole('list', { name: t('assistant:empty.suggestionsLabel') }))
    expect(chips.getAllByRole('button')).toHaveLength(4)
  })

  it('offers teacher suggestions to a teacher', async () => {
    await open('TEACHER')
    const chips = within(screen.getByRole('list', { name: t('assistant:empty.suggestionsLabel') }))
    expect(chips.getAllByRole('button')).toHaveLength(3)
    expect(chips.getByText('Кто в моих группах в зоне риска?')).toBeInTheDocument()
  })

  it('is closed to the advisor and the dean', async () => {
    renderApp('/assistant', { as: 'ADVISOR' })
    expect(await screen.findByText(t('errors:page403.title'))).toBeInTheDocument()
  })
})

describe('sending', () => {
  it('shows the question at once, streams the answer and saves it', async () => {
    const user = userEvent.setup()
    await open()
    await user.type(composer(), 'Есть ли у меня риск?')
    await user.click(sendButton())
    // the question is on the screen immediately, the answer arrives in pieces
    await waitFor(() =>
      expect(screen.getByText('Есть ли у меня риск?', { selector: 'p' })).toBeInTheDocument(),
    )
    await waitFor(() => expect(screen.getByText(/долг по дисциплине/)).toBeInTheDocument())
    await waitFor(() => expect(aiDb.list()).toHaveLength(1))
    expect(firstChat()?.messages.map((m) => m.role)).toEqual(['user', 'assistant'])
    expect(composer()).toHaveValue('')
    // the finished conversation comes from the server again, and the chat is listed
    const list = within(screen.getByRole('list', { name: t('assistant:sessions.title') }))
    expect(await list.findByText('Есть ли у меня риск?')).toBeInTheDocument()
  })

  it('sends with Enter and adds a line with Shift+Enter', async () => {
    const user = userEvent.setup()
    await open()
    await user.type(composer(), 'first{Shift>}{Enter}{/Shift}second')
    expect(composer()).toHaveValue('first\nsecond')
    await user.keyboard('{Enter}')
    await waitFor(() => expect(aiDb.list()).toHaveLength(1))
    await waitFor(() => expect(firstChat()?.messages[0]?.content).toBe('first\nsecond'))
  })

  it('does not send an empty message', async () => {
    const user = userEvent.setup()
    await open()
    expect(sendButton()).toBeDisabled()
    await user.type(composer(), '   {Enter}')
    expect(aiDb.list()).toHaveLength(0)
  })

  it('sends a suggestion on click', async () => {
    const user = userEvent.setup()
    await open()
    await user.click(screen.getByRole('button', { name: 'Как мне повысить GPA?' }))
    await waitFor(() => expect(aiDb.list()).toHaveLength(1))
    await waitFor(() => expect(screen.getByText(/Дискретная математика/)).toBeInTheDocument())
  })

  it('shows the counter near the limit', async () => {
    const user = userEvent.setup()
    await open()
    expect(screen.queryByText(/ \/ 2000/)).toBeNull()
    await user.click(composer())
    await user.paste('я'.repeat(1850))
    expect(screen.getByText('1850 / 2000')).toBeInTheDocument()
  })
})

describe('Stop', () => {
  it('aborts the reply and gives Send back', async () => {
    let aborted = false
    server.use(
      http.post('*/api/v1/ai/sessions/:id/messages', ({ request }) => {
        request.signal.addEventListener('abort', () => (aborted = true))
        const body = new ReadableStream<Uint8Array>({
          start(c) {
            c.enqueue(block('delta', { text: 'Начинаю отвечать' }))
            // never finishes: only Stop ends it
          },
        })
        return new HttpResponse(body, { headers: { 'Content-Type': 'text/event-stream' } })
      }),
    )
    const user = userEvent.setup()
    await open()
    await user.type(composer(), 'долгий вопрос{Enter}')
    expect(await screen.findByText('Начинаю отвечать')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: t('assistant:composer.stop') }))
    await waitFor(() => expect(aborted).toBe(true))
    expect(
      await screen.findByRole('button', { name: t('assistant:composer.send') }),
    ).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: t('assistant:composer.stop') })).toBeNull()
  })
})

describe('chats', () => {
  it('deletes a chat after confirmation and returns to the empty state', async () => {
    const user = userEvent.setup()
    await open()
    await user.type(composer(), 'вопрос про рейтинг{Enter}')
    const list = await screen.findByRole('list', { name: t('assistant:sessions.title') })
    await within(list).findByText('вопрос про рейтинг')
    await user.click(
      within(list).getByRole('button', { name: new RegExp(t('assistant:sessions.menu')) }),
    )
    await user.click(
      await screen.findByRole('menuitem', { name: new RegExp(t('assistant:sessions.delete')) }),
    )
    const dialog = await screen.findByRole('alertdialog')
    await user.click(within(dialog).getByRole('button', { name: t('assistant:sessions.delete') }))
    await waitFor(() => expect(aiDb.list()).toHaveLength(0))
    expect(await screen.findByText(t('assistant:empty.title'))).toBeInTheDocument()
  })

  it('opens an earlier chat and starts a new one', async () => {
    const user = userEvent.setup()
    const first = aiDb.create()
    aiDb.add(first.id, 'user', 'старый вопрос')
    aiDb.add(first.id, 'assistant', 'старый ответ', 'mock')
    await open('STUDENT')
    const list = await screen.findByRole('list', { name: t('assistant:sessions.title') })
    await user.click(within(list).getByText('старый вопрос'))
    expect(await screen.findByText('старый ответ')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: t('assistant:newChat') }))
    expect(await screen.findByText(t('assistant:empty.title'))).toBeInTheDocument()
  })
})

describe('answers', () => {
  it('renders markdown and captions a saved answer with its model and a copy button', async () => {
    const user = userEvent.setup()
    const chat = aiDb.create()
    aiDb.add(chat.id, 'user', 'что с рейтингом')
    aiDb.add(
      chat.id,
      'assistant',
      'Нужно:\n\n- **пересдать** математику\n- [события](https://example.org)',
      'gemini-test',
    )
    renderApp(`/assistant?s=${chat.id}`, { as: 'STUDENT' })
    const main = within(await screen.findByRole('log'))
    expect(await main.findByText('пересдать', { selector: 'strong' })).toBeInTheDocument()
    expect(main.getByRole('link', { name: 'события' })).toHaveAttribute('target', '_blank')
    expect(
      main.getByText(t('assistant:message.model', { model: 'gemini-test' })),
    ).toBeInTheDocument()
    await user.click(main.getByRole('button', { name: t('assistant:message.copy') }))
    expect(await navigator.clipboard.readText()).toBe(
      'Нужно:\n\n- **пересдать** математику\n- [события](https://example.org)',
    )
  })

  it('names the tool that is running', async () => {
    server.use(
      http.post('*/api/v1/ai/sessions/:id/messages', () => {
        const body = new ReadableStream<Uint8Array>({
          start(c) {
            c.enqueue(block('tool', { name: 'get_my_risk' }))
          },
        })
        return new HttpResponse(body, { headers: { 'Content-Type': 'text/event-stream' } })
      }),
    )
    const user = userEvent.setup()
    await open()
    await user.type(composer(), 'риск?{Enter}')
    expect(await screen.findByText(t('assistant:tool.get_my_risk'))).toBeInTheDocument()
  })
})

describe('errors', () => {
  const failing = (code: string) =>
    http.post('*/api/v1/ai/sessions/:id/messages', () => {
      const body = new ReadableStream<Uint8Array>({
        start(c) {
          c.enqueue(block('error', { code }))
          c.close()
        },
      })
      return new HttpResponse(body, { headers: { 'Content-Type': 'text/event-stream' } })
    })

  it('explains an unavailable assistant and Retry sends the question again', async () => {
    server.use(failing('ai_unavailable'))
    const user = userEvent.setup()
    await open()
    await user.type(composer(), 'ответь мне{Enter}')
    const alert = await screen.findByRole('alert')
    expect(within(alert).getByText(t('assistant:errors.ai_unavailable'))).toBeInTheDocument()
    expect(screen.getByText('ответь мне', { selector: 'p' })).toBeInTheDocument()

    server.resetHandlers() // the provider is back
    await user.click(within(alert).getByRole('button', { name: t('assistant:errors.retry') }))
    await waitFor(() => expect(screen.getByText(/Дискретная математика/)).toBeInTheDocument())
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('says when the message limit is reached', async () => {
    server.use(failing('rate_limited'))
    const user = userEvent.setup()
    await open()
    await user.type(composer(), 'ещё один{Enter}')
    expect(await screen.findByText(t('assistant:errors.rate_limited'))).toBeInTheDocument()
  })

  it('a rejected request (HTTP 429) is the same limit message', async () => {
    server.use(
      http.post('*/api/v1/ai/sessions/:id/messages', () =>
        HttpResponse.json({ error: { code: 'rate_limited', message: 'x' } }, { status: 429 }),
      ),
    )
    const user = userEvent.setup()
    await open()
    await user.type(composer(), 'ещё{Enter}')
    expect(await screen.findByText(t('assistant:errors.rate_limited'))).toBeInTheDocument()
  })
})

describe('deep link', () => {
  it('?q= prefills the composer, never sends and leaves the address clean', async () => {
    const question = 'Мой риск — средний. Что мне сделать?'
    const { router } = await open('STUDENT', `/assistant?q=${encodeURIComponent(question)}`)
    expect(composer()).toHaveValue(question)
    await waitFor(() => expect(router.state.location.search).toBe(''))
    expect(aiDb.list()).toHaveLength(0)
  })
})

describe('a chat that is not there', () => {
  it('shows the load error with a retry for an unknown ?s=', async () => {
    renderApp('/assistant?s=sess-missing', { as: 'STUDENT' })
    const alert = await screen.findByRole('alert')
    expect(within(alert).getByRole('button', { name: t('common:retry') })).toBeInTheDocument()
  })
})

describe('sessions list states', () => {
  it('shows an error with retry when the list cannot be loaded', async () => {
    server.use(
      http.get('*/api/v1/ai/sessions', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    renderApp('/assistant', { as: 'STUDENT' })
    expect(await screen.findAllByRole('button', { name: t('common:retry') })).not.toHaveLength(0)
  })
})

describe('model picker', () => {
  function captureBodies() {
    const bodies: Record<string, unknown>[] = []
    server.use(
      http.post('*/api/v1/ai/sessions/:id/messages', async ({ request }) => {
        bodies.push((await request.json()) as Record<string, unknown>)
        return new HttpResponse(
          new ReadableStream({
            start(c) {
              c.enqueue(block('delta', { text: 'ok' }))
              c.enqueue(block('done', { messageId: 'm', provider: 'groq', model: 'x' }))
              c.close()
            },
          }),
          { headers: { 'Content-Type': 'text/event-stream' } },
        )
      }),
    )
    return bodies
  }
  const picker = () => screen.findByRole('combobox', { name: t('assistant:composer.model') })

  it('lists Auto and the configured providers, and sends no provider on Auto', async () => {
    const user = userEvent.setup()
    const bodies = captureBodies()
    await open()
    expect(await picker()).toHaveTextContent(t('assistant:composer.auto'))
    await user.click(await picker())
    expect(await screen.findByRole('option', { name: /groq/ })).toBeInTheDocument()
    expect(screen.getByRole('option', { name: /gemini/ })).toBeInTheDocument()
    await user.keyboard('{Escape}')
    await user.type(composer(), 'hi')
    await user.click(sendButton())
    await waitFor(() => expect(bodies).toHaveLength(1))
    expect(bodies[0]).toEqual({ content: 'hi' })
  })

  it('sends the chosen provider with the message', async () => {
    const user = userEvent.setup()
    const bodies = captureBodies()
    await open()
    await user.click(await picker())
    await user.click(await screen.findByRole('option', { name: /gemini/ }))
    await user.type(composer(), 'hi')
    await user.click(sendButton())
    await waitFor(() => expect(bodies).toHaveLength(1))
    expect(bodies[0]).toEqual({ content: 'hi', provider: 'gemini' })
  })

  it('hides the picker when no provider is configured', async () => {
    server.use(http.get('*/api/v1/ai/models', () => HttpResponse.json({ items: [] })))
    await open()
    await screen.findByRole('textbox', { name: t('assistant:composer.label') })
    expect(screen.queryByRole('combobox', { name: t('assistant:composer.model') })).toBeNull()
  })
})
