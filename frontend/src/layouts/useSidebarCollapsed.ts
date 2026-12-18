import { useCallback, useState } from 'react'

const KEY = 'sps-sidebar'

function read(): boolean {
  try {
    return localStorage.getItem(KEY) === 'collapsed'
  } catch {
    return false
  }
}

/** Collapse state of the desktop sidebar, persisted in localStorage. */
export function useSidebarCollapsed() {
  const [collapsed, setCollapsed] = useState(read)
  const toggle = useCallback(() => {
    const next = !collapsed
    setCollapsed(next)
    try {
      localStorage.setItem(KEY, next ? 'collapsed' : 'expanded')
    } catch {
      // not persisted
    }
  }, [collapsed])
  return { collapsed, toggle }
}
