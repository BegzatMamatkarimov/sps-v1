import {
  AwardIcon,
  BookOpenIcon,
  CircleCheckIcon,
  CircleXIcon,
  ClockIcon,
  CodeIcon,
  DumbbellIcon,
  FlagIcon,
  MedalIcon,
  OctagonAlertIcon,
  ShieldCheckIcon,
  TriangleAlertIcon,
  TrophyIcon,
  UserCheckIcon,
  type LucideIcon,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'
import type { AchievementLevel, AchievementStatus, AchievementType, RiskLevel } from '@/api/common'
import type { RiskMethod } from '@/api/student.types'
import { formatPercent } from '@/lib/format'
import { Badge } from '@/components/ui/badge'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'

// Status and risk badges always carry an icon and a text label, never color alone.

const RISK: Record<RiskLevel, { icon: LucideIcon; variant: 'success' | 'warning' | 'danger' }> = {
  LOW: { icon: ShieldCheckIcon, variant: 'success' },
  MEDIUM: { icon: TriangleAlertIcon, variant: 'warning' },
  HIGH: { icon: OctagonAlertIcon, variant: 'danger' },
}

interface RiskBadgeProps {
  level: RiskLevel
  /** How the level was computed; under ML a tooltip names the method and the probability. */
  method?: RiskMethod
  probability?: number
}

export function RiskBadge({ level, method, probability }: RiskBadgeProps) {
  const { t } = useTranslation(['enums', 'common'])
  const { icon: Icon, variant } = RISK[level]
  const badge = (
    <Badge variant={variant} data-risk={level} data-method={method}>
      <Icon aria-hidden />
      {t(`enums:risk.${level}`)}
    </Badge>
  )
  if (method !== 'ML') return badge
  const hint =
    probability === undefined
      ? t('common:riskMethod.hintML')
      : t('common:riskMethod.mlProbability', {
          percent: formatPercent(probability * 100).replace('%', ''),
        })
  return (
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger asChild>
          <button
            type="button"
            className="focus-visible:ring-ring/50 inline-flex rounded-full outline-none focus-visible:ring-3"
          >
            {badge}
            <span className="sr-only">{hint}</span>
          </button>
        </TooltipTrigger>
        <TooltipContent>{hint}</TooltipContent>
      </Tooltip>
    </TooltipProvider>
  )
}

const STATUS: Record<
  AchievementStatus,
  { icon: LucideIcon; variant: 'success' | 'warning' | 'danger' }
> = {
  PENDING: { icon: ClockIcon, variant: 'warning' },
  APPROVED: { icon: CircleCheckIcon, variant: 'success' },
  REJECTED: { icon: CircleXIcon, variant: 'danger' },
}

export function StatusBadge({ status }: { status: AchievementStatus }) {
  const { t } = useTranslation('enums')
  const { icon: Icon, variant } = STATUS[status]
  return (
    <Badge variant={variant} data-status={status}>
      <Icon aria-hidden />
      {t(`achievementStatus.${status}`)}
    </Badge>
  )
}

/** Each level has its own colour and its own icon (the level is never told by colour alone). */
export const LEVEL_STYLE: Record<
  AchievementLevel,
  { variant: 'muted' | 'brand' | 'warning' | 'success'; icon: LucideIcon }
> = {
  PARTICIPANT: { variant: 'muted', icon: UserCheckIcon },
  FINALIST: { variant: 'brand', icon: FlagIcon },
  PRIZE: { variant: 'warning', icon: MedalIcon },
  WINNER: { variant: 'success', icon: TrophyIcon },
}

export function LevelBadge({ level }: { level: AchievementLevel }) {
  const { t } = useTranslation('enums')
  const { variant, icon: Icon } = LEVEL_STYLE[level]
  return (
    <Badge variant={variant} data-level={level}>
      <Icon aria-hidden />
      {t(`achievementLevel.${level}`)}
    </Badge>
  )
}

const TYPE_ICON: Record<AchievementType, LucideIcon> = {
  HACKATHON: CodeIcon,
  OLYMPIAD: MedalIcon,
  CERTIFICATE: AwardIcon,
  PUBLICATION: BookOpenIcon,
  SPORT: DumbbellIcon,
}

/** Icon of an achievement type; the label is read by screen readers. */
export function TypeIcon({ type, className }: { type: AchievementType; className?: string }) {
  const { t } = useTranslation('enums')
  const Icon = TYPE_ICON[type]
  return <Icon className={className} aria-label={t(`achievementType.${type}`)} role="img" />
}
