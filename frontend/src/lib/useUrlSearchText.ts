import { useEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { useDebouncedValue } from './useDebouncedValue'

/**
 * A search box whose text lives in the URL (`?<name>=`): typing updates the address 300 ms after the last
 * key (and goes back to page 1), and a change of the address from outside (Back, a link) updates the box.
 * Returns the text of the box and its setter.
 */
export function useUrlSearchText(name = 'q') {
  const [params, setParams] = useSearchParams()
  const urlText = params.get(name) ?? ''
  const [text, setText] = useState(urlText)
  const debounced = useDebouncedValue(text, 300).trim()
  const lastUrl = useRef(urlText)

  useEffect(() => {
    if (urlText === lastUrl.current) return
    lastUrl.current = urlText // the address changed by itself: show it in the box
    setText(urlText)
  }, [urlText])

  useEffect(() => {
    if (debounced === lastUrl.current) return
    lastUrl.current = debounced
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        if (debounced) next.set(name, debounced)
        else next.delete(name)
        next.delete('page')
        return next
      },
      { replace: true },
    )
  }, [debounced, name, setParams])

  return { text, setText, applied: urlText }
}
