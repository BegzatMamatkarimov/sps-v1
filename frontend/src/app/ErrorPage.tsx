import type { LucideIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { EmptyState } from '@/components/EmptyState'
import { Button } from '@/components/ui/button'

/** Shared layout of the 403 and 404 pages: icon, title, one line of help and a "Back to home" button. */
export function ErrorPage({
  icon: Icon,
  title,
  text,
}: {
  icon: LucideIcon
  title: string
  text: string
}) {
  const { t } = useTranslation()
  return (
    <div className="pt-12">
      <EmptyState
        icon={<Icon />}
        title={title}
        description={text}
        action={
          <Button asChild>
            <Link to="/">{t('common:backHome')}</Link>
          </Button>
        }
      />
    </div>
  )
}
