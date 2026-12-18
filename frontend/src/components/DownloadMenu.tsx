import { DownloadIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { groupReportUrl, portfolioUrl, transcriptUrl } from '@/lib/reports'

export interface DownloadItem {
  key: string
  label: string
  href: string
}

/** A button with a menu of file downloads; the server answers each link with an attachment. */
export function DownloadMenu({
  items,
  label,
  ariaLabel,
}: {
  items: DownloadItem[]
  label?: string
  /** Tells apart several menus on one page (one per table row). */
  ariaLabel?: string
}) {
  const { t } = useTranslation('reports')
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="secondary" size="sm" aria-label={ariaLabel}>
          <DownloadIcon aria-hidden />
          {label ?? t('download')}
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="min-w-56">
        {items.map((i) => (
          <DropdownMenuItem key={i.key} asChild>
            <a href={i.href} download>
              {i.label}
            </a>
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

interface StudentProps {
  /** Omitted for a student downloading their own documents. */
  studentId?: string
  /** Which documents the screen offers. */
  documents: ('transcript' | 'portfolio')[]
}

/** Transcript (PDF, Excel) and achievement portfolio (PDF) of one student. */
export function StudentReportsMenu({ studentId, documents }: StudentProps) {
  const { t } = useTranslation('reports')
  const items: DownloadItem[] = []
  if (documents.includes('transcript')) {
    items.push(
      { key: 'tp', label: t('transcriptPdf'), href: transcriptUrl('pdf', studentId) },
      { key: 'tx', label: t('transcriptXlsx'), href: transcriptUrl('xlsx', studentId) },
    )
  }
  if (documents.includes('portfolio')) {
    items.push({ key: 'pp', label: t('portfolioPdf'), href: portfolioUrl(studentId) })
  }
  return <DownloadMenu items={items} />
}

/** Group report (PDF, Excel) for an advisor's group or any group for the dean. */
export function GroupReportsMenu({
  groupId,
  semesterId,
  label,
  name,
}: {
  groupId: string
  semesterId?: string
  label?: string
  /** The group name: it makes the button name unique among the rows of a table. */
  name?: string
}) {
  const { t } = useTranslation('reports')
  return (
    <DownloadMenu
      label={label}
      ariaLabel={name ? t('groupMenuFor', { name }) : undefined}
      items={[
        { key: 'gp', label: t('groupPdf'), href: groupReportUrl(groupId, 'pdf', semesterId) },
        { key: 'gx', label: t('groupXlsx'), href: groupReportUrl(groupId, 'xlsx', semesterId) },
      ]}
    />
  )
}
