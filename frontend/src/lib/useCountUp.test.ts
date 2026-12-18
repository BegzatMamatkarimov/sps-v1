import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mockMatchMedia } from '@/test/matchMedia'
import { useCountUp } from './useCountUp'

const original = window.matchMedia

describe('useCountUp', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['requestAnimationFrame', 'cancelAnimationFrame', 'performance'] })
  })
  afterEach(() => {
    vi.useRealTimers()
    window.matchMedia = original
  })

  it('shows the target at once under prefers-reduced-motion', () => {
    mockMatchMedia(true)
    const { result } = renderHook(() => useCountUp(2.68))
    expect(result.current).toBe(2.68)
  })

  it('shows the target at once when matchMedia is missing', () => {
    // @ts-expect-error simulating an environment without matchMedia
    window.matchMedia = undefined
    const { result } = renderHook(() => useCountUp(79))
    expect(result.current).toBe(79)
  })

  it('passes undefined through', () => {
    mockMatchMedia(false)
    const { result } = renderHook(() => useCountUp(undefined))
    expect(result.current).toBeUndefined()
  })

  it('counts from 0 up to the target when motion is allowed', () => {
    mockMatchMedia(false)
    const { result } = renderHook(() => useCountUp(30))
    expect(result.current).toBe(0)
    act(() => void vi.advanceTimersByTime(150))
    expect(result.current).toBeGreaterThan(0)
    expect(result.current).toBeLessThan(30)
    act(() => void vi.advanceTimersByTime(400))
    expect(result.current).toBe(30)
  })

  it('a later change of the target starts from the number on screen, not from 0', () => {
    mockMatchMedia(false)
    const { result, rerender } = renderHook(({ n }) => useCountUp(n), { initialProps: { n: 2.68 } })
    act(() => void vi.advanceTimersByTime(500))
    expect(result.current).toBeCloseTo(2.68)
    rerender({ n: 2.7 })
    act(() => void vi.advanceTimersByTime(16))
    expect(result.current).toBeGreaterThan(2.6)
    act(() => void vi.advanceTimersByTime(500))
    expect(result.current).toBeCloseTo(2.7)
  })

  it('cancels the pending frame on unmount', () => {
    mockMatchMedia(false)
    const cancel = vi.spyOn(window, 'cancelAnimationFrame')
    const { unmount } = renderHook(() => useCountUp(10))
    unmount()
    expect(cancel).toHaveBeenCalled()
  })
})
