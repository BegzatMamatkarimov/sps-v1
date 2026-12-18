import { fireEvent, render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MessageList } from './MessageList'

/** jsdom has no layout: give the scroll box the sizes a browser would report. */
function layout(el: HTMLElement, sizes: { scrollHeight: number; clientHeight: number }) {
  Object.defineProperty(el, 'scrollHeight', { configurable: true, get: () => sizes.scrollHeight })
  Object.defineProperty(el, 'clientHeight', { configurable: true, get: () => sizes.clientHeight })
}

describe('MessageList auto-scroll', () => {
  it('follows new content at the bottom, stops after the user scrolls up, follows again at the bottom', () => {
    const view = render(<MessageList version="1">one</MessageList>)
    const box = view.getByRole('log')
    layout(box, { scrollHeight: 1000, clientHeight: 400 })

    view.rerender(<MessageList version="2">one two</MessageList>)
    expect(box.scrollTop).toBe(1000) // at the bottom: it follows

    box.scrollTop = 100 // the user reads an earlier answer
    fireEvent.scroll(box)
    layout(box, { scrollHeight: 1400, clientHeight: 400 })
    view.rerender(<MessageList version="3">one two three</MessageList>)
    expect(box.scrollTop).toBe(100) // it does not yank the page back

    box.scrollTop = 1000 // back at the bottom
    fireEvent.scroll(box)
    layout(box, { scrollHeight: 1800, clientHeight: 400 })
    view.rerender(<MessageList version="4">one two three four</MessageList>)
    expect(box.scrollTop).toBe(1800)
  })
})
