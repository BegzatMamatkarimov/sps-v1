import { useEffect, useRef, useState } from 'react'

const DURATION_MS = 360 // --duration-slow

/** True when the user asked for less motion. Without matchMedia (tests, old browsers) nothing animates. */
function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return true
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

/**
 * Counts from 0 to `target` on mount and, when the target changes later (a refetch), from the number on screen to
 * the new target with ease-out. Reduced motion (or no target) shows the value at once.
 */
export function useCountUp(target: number | undefined): number | undefined {
  const reduced = prefersReducedMotion()
  const [value, setValue] = useState<number | undefined>(() =>
    target === undefined || reduced ? target : 0,
  )
  const shown = useRef(value)
  useEffect(() => {
    if (target === undefined || reduced) {
      shown.current = target
      setValue(target)
      return
    }
    const from = shown.current ?? 0
    const start = performance.now()
    let frame = requestAnimationFrame(function tick(now) {
      const t = Math.min(1, (now - start) / DURATION_MS)
      const next = from + (target - from) * (1 - (1 - t) ** 3)
      shown.current = next
      setValue(next)
      if (t < 1) frame = requestAnimationFrame(tick)
    })
    return () => cancelAnimationFrame(frame)
  }, [target, reduced])
  if (target === undefined) return undefined
  return reduced ? target : (value ?? 0)
}
