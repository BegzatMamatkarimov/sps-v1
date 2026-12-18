import { useDeferredValue, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { useEvents } from '@/api/events'
import { EVENT_TYPES, type EventType } from '@/api/common'
import type { EventWhen } from '@/api/events.types'
import { EmptyState } from '@/components/EmptyState'
import { PageHeader } from '@/components/PageHeader'
import { QueryBoundary } from '@/components/QueryBoundary'
import { SegmentedControl } from '@/components/SegmentedControl'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { EventCard } from './EventCard'
import { RecommendedStrip } from './RecommendedStrip'

type Period = Extract<EventWhen, 'upcoming' | 'past'>

/** /student/events: the catalog with filters; "I took part" opens the achievement form for the event. */
export function StudentEventsPage() {
  const { t } = useTranslation('events', { useSuspense: true })
  const [params, setParams] = useSearchParams()
  const when: Period = params.get('when') === 'past' ? 'past' : 'upcoming'
  const type = (EVENT_TYPES as readonly string[]).includes(params.get('type') ?? '')
    ? (params.get('type') as EventType)
    : undefined
  const [search, setSearch] = useState('')
  const q = useDeferredValue(search.trim())
  const query = useEvents({ when, type, q: q || undefined })

  function setParam(key: string, value: string | undefined) {
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        if (value) next.set(key, value)
        else next.delete(key)
        return next
      },
      { replace: true },
    )
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t('catalog.title')} />
      {when === 'upcoming' && !type && !search && <RecommendedStrip />}
      <div className="flex flex-wrap items-center gap-3">
        <SegmentedControl<Period>
          label={t('tabsLabel')}
          value={when}
          onChange={(v) => setParam('when', v === 'upcoming' ? undefined : v)}
          options={[
            { value: 'upcoming', label: t('tabs.upcoming') },
            { value: 'past', label: t('tabs.past') },
          ]}
        />
        <Select
          value={type ?? 'ALL'}
          onValueChange={(v) => setParam('type', v === 'ALL' ? undefined : v)}
        >
          <SelectTrigger aria-label={t('catalog.typeFilter')} className="w-48">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="ALL">{t('catalog.allTypes')}</SelectItem>
            {EVENT_TYPES.map((x) => (
              <SelectItem key={x} value={x}>
                {t(`enums:eventType.${x}`)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Input
          className="w-72"
          type="search"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          aria-label={t('search')}
          placeholder={t('search')}
        />
      </div>
      <QueryBoundary
        query={query}
        skeleton={<Skeleton className="h-64 w-full" />}
        isEmpty={(items) => items.length === 0}
        empty={<EmptyState title={t('catalog.empty')} />}
      >
        {(items) => (
          <ul data-testid="catalog" className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {items.map((e) => (
              <li key={e.id}>
                <EventCard event={e} />
              </li>
            ))}
          </ul>
        )}
      </QueryBoundary>
    </div>
  )
}
