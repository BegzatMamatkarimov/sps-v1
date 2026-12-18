import { MoreVerticalIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { toast } from 'sonner'
import type { AdminUser } from '@/api/admin.types'
import { useAdminUsers, useResetPassword, useUpdateAdminUser } from '@/api/adminUsers'
import { useMe } from '@/api/auth'
import { ROLES, type Role } from '@/api/common'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { DataTable, type Column } from '@/components/DataTable'
import { IconButton } from '@/components/IconButton'
import { PageHeader } from '@/components/PageHeader'
import { TextField } from '@/components/TextField'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { DASH } from '@/lib/format'
import { errorText } from '@/lib/errors'
import { useUrlSearchText } from '@/lib/useUrlSearchText'
import { TempPasswordDialog } from './TempPasswordDialog'
import { UserDialog } from './UserDialog'
import { toUpdateInput, fromUser } from './userSchema'

const PAGE_SIZE = 20
const ALL = 'all'
const STATUSES = ['active', 'inactive'] as const
type Pending = { kind: 'toggle' | 'reset'; user: AdminUser }

/** `/dean/users`: accounts of the faculty. Filters and the page live in the URL. */
export function DeanUsersPage() {
  const { t } = useTranslation(['dean', 'common'])
  const [params, setParams] = useSearchParams()
  const me = useMe().data
  const role = (ROLES as readonly string[]).includes(params.get('role') ?? '')
    ? (params.get('role') as Role)
    : undefined
  const status = (STATUSES as readonly string[]).includes(params.get('status') ?? '')
    ? (params.get('status') as (typeof STATUSES)[number])
    : undefined
  const page = Math.max(1, Number(params.get('page')) || 1)
  const { text, setText, applied } = useUrlSearchText()
  const query = useAdminUsers({
    role,
    q: applied || undefined,
    isActive: status ? status === 'active' : undefined,
    page,
    limit: PAGE_SIZE,
  })
  const [dialog, setDialog] = useState<{ user?: AdminUser } | null>(null)
  const [pending, setPending] = useState<Pending | null>(null)
  const [shown, setShown] = useState<{ name: string; password: string } | null>(null)
  const toggle = useUpdateAdminUser(pending?.user.id ?? '')
  const reset = useResetPassword()

  const update = (changes: Record<string, string | undefined>, keepPage = false) =>
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        for (const [k, v] of Object.entries(changes)) {
          if (v) next.set(k, v)
          else next.delete(k)
        }
        if (!keepPage) next.delete('page')
        return next
      },
      { replace: true },
    )

  function confirm() {
    if (!pending) return
    const { kind, user } = pending
    if (kind === 'reset') {
      reset.mutate(user.id, {
        onSuccess: ({ password }) => setShown({ name: user.fullName, password }),
        onError: (e) => toast.error(errorText(t, e)),
        onSettled: () => setPending(null),
      })
      return
    }
    const input = toUpdateInput(fromUser(user), !user.isActive)
    toggle.mutate(input, {
      onSuccess: () =>
        toast.success(t(user.isActive ? 'dean:users.deactivated' : 'dean:users.activated')),
      onError: (e) => toast.error(errorText(t, e)),
      onSettled: () => setPending(null),
    })
  }

  const columns: Column<AdminUser>[] = [
    {
      key: 'name',
      header: t('dean:users.columns.name'),
      cell: (u) => <span className="font-medium">{u.fullName}</span>,
      sortValue: (u) => u.fullName,
    },
    { key: 'email', header: t('dean:users.columns.email'), cell: (u) => u.email },
    { key: 'role', header: t('dean:users.columns.role'), cell: (u) => t(`common:roles.${u.role}`) },
    {
      key: 'group',
      header: t('dean:users.columns.group'),
      cell: (u) => (u.group ? [u.group.name, u.studentNumber].filter(Boolean).join(' · ') : DASH),
    },
    {
      key: 'status',
      header: t('dean:users.columns.status'),
      cell: (u) => (
        <Badge variant={u.isActive ? 'success' : 'muted'}>
          {t(u.isActive ? 'dean:users.status.active' : 'dean:users.status.inactive')}
        </Badge>
      ),
    },
    {
      key: 'actions',
      header: '',
      align: 'right',
      cell: (u) => (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <IconButton label={`${t('dean:users.columns.actions')}: ${u.fullName}`}>
              <MoreVerticalIcon />
            </IconButton>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onSelect={() => setDialog({ user: u })}>
              {t('dean:users.actions.edit')}
            </DropdownMenuItem>
            <DropdownMenuItem onSelect={() => setPending({ kind: 'reset', user: u })}>
              {t('dean:users.actions.resetPassword')}
            </DropdownMenuItem>
            <DropdownMenuItem
              variant={u.isActive ? 'destructive' : 'default'}
              disabled={u.id === me?.id}
              onSelect={() => setPending({ kind: 'toggle', user: u })}
            >
              {t(u.isActive ? 'dean:users.actions.deactivate' : 'dean:users.actions.activate')}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      ),
    },
  ]

  const confirmKey =
    pending?.kind === 'reset' ? 'reset' : pending?.user.isActive ? 'deactivate' : 'activate'

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('dean:users.title')}
        actions={<Button onClick={() => setDialog({})}>{t('dean:users.add')}</Button>}
      />
      <div className="flex flex-wrap items-end gap-3">
        <div className="w-72">
          <TextField
            label={t('dean:users.searchLabel')}
            placeholder={t('dean:users.search')}
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
        </div>
        <Select
          value={role ?? ALL}
          onValueChange={(v) => update({ role: v === ALL ? undefined : v })}
        >
          <SelectTrigger aria-label={t('dean:users.roleLabel')} className="w-48">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>{t('dean:users.roleAll')}</SelectItem>
            {ROLES.map((r) => (
              <SelectItem key={r} value={r}>
                {t(`common:roles.${r}`)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select
          value={status ?? ALL}
          onValueChange={(v) => update({ status: v === ALL ? undefined : v })}
        >
          <SelectTrigger aria-label={t('dean:users.statusLabel')} className="w-48">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>{t('dean:users.statusAll')}</SelectItem>
            <SelectItem value="active">{t('dean:users.statusActive')}</SelectItem>
            <SelectItem value="inactive">{t('dean:users.statusInactive')}</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <DataTable
        columns={columns}
        rows={query.data?.items}
        getRowId={(u) => u.id}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: t('dean:users.empty'), description: t('dean:users.emptyHint') }}
        pageSize={PAGE_SIZE}
        page={page}
        total={query.data?.total}
        onPageChange={(p) => update({ page: p > 1 ? String(p) : undefined }, true)}
      />
      {dialog && (
        <UserDialog
          user={dialog.user}
          onClose={() => setDialog(null)}
          onCreated={(user, password) => {
            setDialog(null)
            setShown({ name: user.fullName, password })
          }}
        />
      )}
      {shown && (
        <TempPasswordDialog
          {...{ fullName: shown.name, password: shown.password }}
          onClose={() => setShown(null)}
        />
      )}
      <ConfirmDialog
        open={pending !== null}
        onOpenChange={(open) => !open && setPending(null)}
        title={t(`dean:users.confirm.${confirmKey}.title`)}
        description={
          pending
            ? t(`dean:users.confirm.${confirmKey}.text`, { name: pending.user.fullName })
            : undefined
        }
        confirmLabel={t(`dean:users.confirm.${confirmKey}.confirm`)}
        destructive={confirmKey !== 'activate'}
        loading={toggle.isPending || reset.isPending}
        onConfirm={confirm}
      />
    </div>
  )
}
