import { useEffect, useRef, type ReactNode } from 'react'

/** The heading of a step. It takes the focus when the step appears: the button that led here is gone. */
export function StepHeading({ id, children }: { id: string; children: ReactNode }) {
  const ref = useRef<HTMLHeadingElement>(null)
  useEffect(() => ref.current?.focus(), [])
  return (
    <h2 id={id} ref={ref} tabIndex={-1} className="text-section-title outline-none">
      {children}
    </h2>
  )
}
