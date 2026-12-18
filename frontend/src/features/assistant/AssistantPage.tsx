import { HistoryIcon } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { toast } from 'sonner'
import { useAiModels, useChatSessions, useCreateChatSession, useDeleteChatSession } from '@/api/ai'
import { useMe } from '@/api/auth'
import { ErrorState } from '@/components/ErrorState'
import { IconButton } from '@/components/IconButton'
import { Sheet, SheetContent, SheetDescription, SheetTitle } from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { errorText } from '@/lib/errors'
import { ChatView } from './ChatView'
import { AUTO, Composer } from './Composer'
import { SessionsPanel } from './SessionsPanel'
import { useChatStream } from './useChatStream'

/** `/assistant`: the chats list and the conversation (docs/screens.md#assistant). `?s=` is the open chat, `?q=` prefills the composer. */
export function AssistantPage() {
  const { t } = useTranslation('assistant')
  const { data: user } = useMe()
  const [params, setParams] = useSearchParams()
  const activeId = params.get('s') ?? undefined
  const [draft, setDraft] = useState(() => params.get('q') ?? '')
  const [drawer, setDrawer] = useState(false)
  const sessions = useChatSessions()
  const create = useCreateChatSession()
  const remove = useDeleteChatSession()
  const stream = useChatStream()
  const models = useAiModels()
  const [chosen, setProvider] = useState(AUTO)
  // a provider that left the list (key removed) falls back to Auto
  const provider = models.data?.some((m) => m.provider === chosen) ? chosen : AUTO

  // the deep link is consumed once: it prefills the composer but never sends
  useEffect(() => {
    if (params.has('q'))
      setParams(
        (p) => {
          p.delete('q')
          return p
        },
        { replace: true },
      )
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const open = (id: string | undefined) => {
    if (stream.streaming) void stream.stop()
    setParams(id ? { s: id } : {}, { replace: true })
    setDrawer(false)
  }

  async function send(text: string) {
    const question = text.trim()
    if (!question || create.isPending || stream.streaming) return
    let id = activeId
    if (!id) {
      try {
        id = (await create.mutateAsync()).id
      } catch (e) {
        toast.error(errorText(t, e))
        return
      }
      setParams({ s: id }, { replace: true })
    }
    setDraft('')
    void stream.send(id, question, provider === AUTO ? undefined : provider)
  }

  const panel = sessions.isError ? (
    <ErrorState onRetry={() => void sessions.refetch()} />
  ) : sessions.isPending ? (
    <Skeleton className="m-3 h-40" />
  ) : (
    <SessionsPanel
      sessions={sessions.data ?? []}
      activeId={activeId}
      onNew={() => open(undefined)}
      onSelect={open}
      deleting={remove.isPending}
      onDelete={(id) => {
        // leave the chat first: its query must not be refetched (404) once the chat is gone
        if (id === activeId) open(undefined)
        remove.mutate(id, {
          onSuccess: () => toast.success(t('sessions.deleted')),
          onError: (e) => toast.error(errorText(t, e)),
        })
      }}
    />
  )

  return (
    <div className="-m-4 flex h-[calc(100dvh-3.5rem)] sm:-m-6">
      <aside
        aria-label={t('sessions.title')}
        className="bg-surface hidden w-70 shrink-0 border-r lg:block"
      >
        {panel}
      </aside>
      <Sheet open={drawer} onOpenChange={setDrawer}>
        <SheetContent side="left" className="w-72 p-0 lg:hidden" aria-describedby={undefined}>
          <SheetTitle className="sr-only">{t('history')}</SheetTitle>
          <SheetDescription className="sr-only">{t('sessions.title')}</SheetDescription>
          {panel}
        </SheetContent>
      </Sheet>
      <section aria-label={t('title')} className="flex min-w-0 flex-1 flex-col">
        <div className="flex items-center gap-2 border-b px-3 py-2 lg:hidden">
          <IconButton label={t('history')} onClick={() => setDrawer(true)}>
            <HistoryIcon aria-hidden />
          </IconButton>
          <h1 className="text-section-title">{t('title')}</h1>
        </div>
        <h1 className="sr-only hidden lg:block">{t('title')}</h1>
        <div className="flex min-h-0 flex-1 flex-col">
          <ChatView
            role={user?.role ?? 'STUDENT'}
            sessionId={activeId}
            pending={stream.pending}
            onPick={(q) => void send(q)}
            onRetry={(q) => void send(q)}
          />
        </div>
        <div className="mx-auto w-full max-w-3xl px-4 pb-4">
          <Composer
            value={draft}
            onChange={setDraft}
            streaming={stream.streaming || create.isPending}
            onSend={() => void send(draft)}
            onStop={() => void stream.stop()}
            models={models.data}
            provider={provider}
            onProviderChange={setProvider}
          />
        </div>
      </section>
    </div>
  )
}
