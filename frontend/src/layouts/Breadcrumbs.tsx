import { ChevronRightIcon } from 'lucide-react'
import { Fragment } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useMatches } from 'react-router'

export interface RouteHandle {
  /** Full i18n key of the breadcrumb label, e.g. `nav:dashboard`. */
  crumb?: string
}

/** Breadcrumb built from the `handle.crumb` of the matched routes. */
export function Breadcrumbs() {
  const { t } = useTranslation()
  const crumbs = useMatches().flatMap((m) => {
    const crumb = (m.handle as RouteHandle | undefined)?.crumb
    return crumb ? [{ key: m.id, to: m.pathname, label: t(crumb) }] : []
  })
  if (crumbs.length === 0) return null
  return (
    <nav aria-label={t('nav:breadcrumb')} className="min-w-0">
      <ol className="flex items-center gap-1 text-sm">
        {crumbs.map((c, i) => (
          <Fragment key={c.key}>
            {i > 0 && <ChevronRightIcon className="text-muted-foreground size-3.5" aria-hidden />}
            <li className="truncate">
              {i === crumbs.length - 1 ? (
                <span aria-current="page" className="font-medium">
                  {c.label}
                </span>
              ) : (
                <Link to={c.to} className="text-muted-foreground hover:text-foreground">
                  {c.label}
                </Link>
              )}
            </li>
          </Fragment>
        ))}
      </ol>
    </nav>
  )
}
