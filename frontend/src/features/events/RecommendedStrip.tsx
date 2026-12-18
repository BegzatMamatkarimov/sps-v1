import { useTranslation } from 'react-i18next'
import { useRecommendedEvents } from '@/api/events'
import { EventCard } from './EventCard'

/** "Recommended for you": up to five upcoming events that match the student's strong subjects. Hidden while loading, on error and when empty: it is an extra, never a blocker. */
export function RecommendedStrip() {
  const { t } = useTranslation('events')
  const query = useRecommendedEvents()
  const items = query.data ?? []
  if (items.length === 0) return null
  return (
    <section aria-labelledby="recommended-title" className="flex flex-col gap-3">
      <div>
        <h2 id="recommended-title" className="text-section-title">
          {t('recommended.title')}
        </h2>
        <p className="text-caption">{t('recommended.hint')}</p>
      </div>
      <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {items.map(({ event, matched }) => (
          <li key={event.id} className="flex flex-col gap-2">
            <EventCard event={event} />
            {matched.length > 0 && (
              <p className="text-caption">
                {t('recommended.because', { tags: matched.join(', ') })}
              </p>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}
