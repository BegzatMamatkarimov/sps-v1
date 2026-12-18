import { useSearchParams } from 'react-router'
import { useSemesters } from '@/api/student'

/**
 * The selected semester lives in the URL (?semester=<id>) so the page can be shared and reloaded.
 * No parameter means the current semester, which the API returns by default.
 */
export function useSemesterParam() {
  const [params, setParams] = useSearchParams()
  const { data: semesters } = useSemesters()
  const current = semesters?.find((s) => s.isCurrent)
  const selected = params.get('semester') ?? undefined

  function select(id: string) {
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        if (id === current?.id) next.delete('semester')
        else next.set('semester', id)
        return next
      },
      { replace: true },
    )
  }

  return {
    semesters: semesters ?? [],
    selectedId: selected ?? current?.id,
    semesterId: selected,
    select,
  }
}
