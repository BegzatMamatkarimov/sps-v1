import { useEffect, useRef, type ReactNode } from 'react'

const STICK_DISTANCE = 80 // px from the bottom that still counts as "reading the latest"

interface Props {
  /** Changes whenever content is added; drives the auto-scroll. */
  version: string
  children: ReactNode
}

/** A scrolling column that follows new content until the user scrolls up, and follows again at the bottom. */
export function MessageList({ version, children }: Props) {
  const box = useRef<HTMLDivElement>(null)
  const stick = useRef(true)

  useEffect(() => {
    const el = box.current
    if (el && stick.current) el.scrollTop = el.scrollHeight
  }, [version])

  return (
    <div
      ref={box}
      role="log"
      aria-live="off" // the status line and the error announce themselves; per-delta announcements are noise
      className="flex-1 overflow-y-auto"
      onScroll={(e) => {
        const el = e.currentTarget
        stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < STICK_DISTANCE
      }}
    >
      <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-6">{children}</div>
    </div>
  )
}
