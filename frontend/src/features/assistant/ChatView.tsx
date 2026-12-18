import { useTranslation } from 'react-i18next'
import { useChatSession } from '@/api/ai'
import type { Role } from '@/api/common'
import { Button } from '@/components/ui/button'
import { QueryBoundary } from '@/components/QueryBoundary'
import { Skeleton } from '@/components/ui/skeleton'
import { EmptyChat } from './EmptyChat'
import { MessageBubble } from './MessageBubble'
import { MessageList } from './MessageList'
import type { Pending } from './useChatStream'

interface Props {
  role: Role
  sessionId: string | undefined
  pending: Pending | null
  onPick: (question: string) => void
  onRetry: (question: string) => void
}

/** The conversation: saved messages, then the question and answer being received, then an error with Retry. */
export function ChatView({ role, sessionId, pending, onPick, onRetry }: Props) {
  const session = useChatSession(sessionId)
  const mine = pending && pending.sessionId === sessionId ? pending : null
  // while a reply is on its way the conversation is one stable tree (no remount when the saved chat loads)
  if (mine)
    return <Conversation messages={session.data?.messages ?? []} pending={mine} onRetry={onRetry} />
  if (!sessionId) return <EmptyChat role={role} onPick={onPick} />
  return (
    <QueryBoundary
      query={session}
      skeleton={<Skeleton className="m-6 h-40" />}
      isEmpty={(s) => s.messages.length === 0}
      empty={<EmptyChat role={role} onPick={onPick} />}
    >
      {(s) => <Conversation messages={s.messages} pending={mine} onRetry={onRetry} />}
    </QueryBoundary>
  )
}

function Conversation({
  messages,
  pending,
  onRetry,
}: {
  messages: { id: string; role: 'user' | 'assistant'; content: string; model?: string }[]
  pending: Pending | null
  onRetry: (question: string) => void
}) {
  const { t } = useTranslation('assistant')
  // the saved question and answer replace the live copy as soon as the refetch brings them
  const live = pending && messages.length < pending.savedBefore + 2 ? pending : null
  const version = `${messages.length}:${live?.text.length ?? 0}:${live?.tool ?? ''}:${live?.error ?? ''}`
  return (
    <MessageList version={version}>
      {messages.map((m) => (
        <MessageBubble key={m.id} message={m} />
      ))}
      {live && (
        <>
          <MessageBubble message={{ role: 'user', content: live.question }} />
          {live.text && <MessageBubble message={{ role: 'assistant', content: live.text }} />}
          {!live.text && !live.error && (
            <p className="text-caption" role="status">
              {t([`tool.${live.tool}`, 'tool.default'])}
            </p>
          )}
          {live.error && (
            <div
              role="alert"
              className="flex flex-wrap items-center gap-3 rounded-md border px-3 py-2"
            >
              <span className="text-danger text-sm">
                {t([`errors.${live.error}`, 'errors.generic'])}
              </span>
              <Button
                type="button"
                size="sm"
                variant="secondary"
                onClick={() => onRetry(live.question)}
              >
                {t('errors.retry')}
              </Button>
            </div>
          )}
        </>
      )}
    </MessageList>
  )
}
