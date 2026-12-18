import { CheckIcon, CopyIcon } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import type { ChatMessage } from '@/api/ai.types'
import { IconButton } from '@/components/IconButton'
import { Markdown } from './Markdown'

const COPIED_MS = 2000

interface Props {
  message: Pick<ChatMessage, 'role' | 'content' | 'model'>
}

/**
 * A user message is a bubble on the right; an assistant message is rendered markdown on the left.
 * A saved assistant message (it has a model) gets a caption with the model and a copy button.
 */
export function MessageBubble({ message }: Props) {
  const { t } = useTranslation('assistant')
  if (message.role === 'user') {
    return (
      <div className="flex justify-end">
        <p className="bg-muted max-w-[85%] rounded-2xl px-4 py-2 break-words whitespace-pre-wrap">
          <span className="sr-only">{t('message.you')}: </span>
          {message.content}
        </p>
      </div>
    )
  }
  return (
    <div className="flex flex-col gap-2">
      <span className="sr-only">{t('message.assistant')}: </span>
      <Markdown>{message.content}</Markdown>
      {message.model && (
        <div className="text-caption flex items-center gap-1">
          <span>{t('message.model', { model: message.model })}</span>
          <CopyButton text={message.content} />
        </div>
      )}
    </div>
  )
}

function CopyButton({ text }: { text: string }) {
  const { t } = useTranslation('assistant')
  const [copied, setCopied] = useState(false)
  useEffect(() => {
    if (!copied) return
    const timer = setTimeout(() => setCopied(false), COPIED_MS)
    return () => clearTimeout(timer)
  }, [copied])
  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(true)
    } catch {
      toast.error(t('message.copyFailed')) // the clipboard is unavailable (insecure context) or denied
    }
  }
  return (
    <IconButton
      label={copied ? t('message.copied') : t('message.copy')}
      className="size-7"
      onClick={() => void copy()}
    >
      {copied ? <CheckIcon aria-hidden /> : <CopyIcon aria-hidden />}
    </IconButton>
  )
}
