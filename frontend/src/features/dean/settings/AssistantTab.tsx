import { useTranslation } from 'react-i18next'
import { useAiStatus } from '@/api/ai'
import type { ProviderStatus } from '@/api/ai.types'
import { DataTable, type Column } from '@/components/DataTable'
import { Badge } from '@/components/ui/badge'
import { formatDateTime } from '@/lib/format'

/** Which AI providers are configured and how they did in the last hour (in-memory counters of the server). */
export function AssistantTab() {
  const { t } = useTranslation('dean')
  const query = useAiStatus()
  const columns: Column<ProviderStatus>[] = [
    {
      key: 'provider',
      header: t('settings.assistant.columns.provider'),
      cell: (p) => p.provider,
      sortValue: (p) => p.provider,
    },
    { key: 'model', header: t('settings.assistant.columns.model'), cell: (p) => p.model },
    {
      key: 'state',
      header: t('settings.assistant.columns.state'),
      cell: (p) =>
        !p.configured ? (
          <Badge variant="muted">{t('settings.assistant.state.notConfigured')}</Badge>
        ) : p.lastError ? (
          <Badge variant="warning">{t(`settings.assistant.error.${p.lastError}`)}</Badge>
        ) : (
          <Badge variant="success">{t('settings.assistant.state.ok')}</Badge>
        ),
    },
    {
      key: 'lastOk',
      header: t('settings.assistant.columns.lastOk'),
      cell: (p) => (p.lastOkAt ? formatDateTime(p.lastOkAt) : '—'),
    },
    {
      key: 'ok',
      header: t('settings.assistant.columns.ok'),
      cell: (p) => p.okLastHour,
      sortValue: (p) => p.okLastHour,
      align: 'right',
    },
    {
      key: 'fail',
      header: t('settings.assistant.columns.fail'),
      cell: (p) => p.failLastHour,
      sortValue: (p) => p.failLastHour,
      align: 'right',
    },
  ]
  return (
    <div className="flex flex-col gap-4">
      <p className="text-caption max-w-2xl">{t('settings.intro.assistant')}</p>
      <DataTable
        columns={columns}
        rows={query.data}
        getRowId={(p) => p.provider}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        hidePagination
        empty={{ title: t('settings.assistant.empty') }}
      />
    </div>
  )
}
