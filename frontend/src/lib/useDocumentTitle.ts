import { useEffect } from 'react'

export const APP_NAME = 'SPS'

/** Sets the tab title to "<title> · SPS" while the component is mounted ("SPS" alone when there is no title). */
export function useDocumentTitle(title: string | undefined): void {
  useEffect(() => {
    const previous = document.title
    document.title = title ? `${title} · ${APP_NAME}` : APP_NAME
    return () => {
      document.title = previous
    }
  }, [title])
}
