import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { AchievementStatus, RiskLevel } from '@/api/common'
import { i18n } from '@/i18n'
import { LevelBadge, RiskBadge, StatusBadge, TypeIcon } from './badges'

describe('RiskBadge', () => {
  it.each<RiskLevel>(['LOW', 'MEDIUM', 'HIGH'])('%s shows an icon and a text label', (level) => {
    const { container } = render(<RiskBadge level={level} />)
    expect(screen.getByText(i18n.t(`enums:risk.${level}`))).toBeInTheDocument()
    expect(container.querySelector('svg')).not.toBeNull()
  })

  it('uses the status color of each level', () => {
    const { container, rerender } = render(<RiskBadge level="LOW" />)
    expect(container.firstElementChild).toHaveClass('text-success')
    rerender(<RiskBadge level="MEDIUM" />)
    expect(container.firstElementChild).toHaveClass('text-warning')
    rerender(<RiskBadge level="HIGH" />)
    expect(container.firstElementChild).toHaveClass('text-danger')
  })
})

describe('RiskBadge method', () => {
  it('has no tooltip under the rules', () => {
    const { container } = render(<RiskBadge level="LOW" method="RULES" />)
    expect(container.querySelector('button')).toBeNull()
  })

  it('under ML names the method and the probability on hover and for screen readers', async () => {
    render(<RiskBadge level="HIGH" method="ML" probability={0.724} />)
    const hint = i18n.t('common:riskMethod.mlProbability', { percent: 72 })
    expect(screen.getByText(hint)).toHaveClass('sr-only')
    await userEvent.setup().tab() // the badge is reachable by keyboard and opens the tooltip
    expect(await screen.findByRole('tooltip')).toHaveTextContent(hint)
  })

  it('under ML without a probability says only that the model decided', () => {
    render(<RiskBadge level="LOW" method="ML" />)
    expect(screen.getByText(i18n.t('common:riskMethod.hintML'))).toBeInTheDocument()
  })
})

describe('StatusBadge', () => {
  it.each<AchievementStatus>(['PENDING', 'APPROVED', 'REJECTED'])(
    '%s shows an icon and a text label',
    (status) => {
      const { container } = render(<StatusBadge status={status} />)
      expect(screen.getByText(i18n.t(`enums:achievementStatus.${status}`))).toBeInTheDocument()
      expect(container.querySelector('svg')).not.toBeNull()
    },
  )

  it('PENDING is warning, APPROVED success, REJECTED danger', () => {
    const { container, rerender } = render(<StatusBadge status="PENDING" />)
    expect(container.firstElementChild).toHaveClass('text-warning')
    rerender(<StatusBadge status="APPROVED" />)
    expect(container.firstElementChild).toHaveClass('text-success')
    rerender(<StatusBadge status="REJECTED" />)
    expect(container.firstElementChild).toHaveClass('text-danger')
  })
})

describe('LevelBadge', () => {
  it.each([
    ['PARTICIPANT', 'text-muted-foreground'],
    ['FINALIST', 'text-brand'],
    ['PRIZE', 'text-warning'],
    ['WINNER', 'text-success'],
  ] as const)('%s has its own colour (%s) and an icon', (level, cls) => {
    const { container } = render(<LevelBadge level={level} />)
    expect(container.firstElementChild).toHaveClass(cls)
    expect(container.querySelector('svg')).not.toBeNull()
  })
})

describe('LevelBadge and TypeIcon', () => {
  it('render the translated label', () => {
    render(
      <>
        <LevelBadge level="WINNER" />
        <TypeIcon type="HACKATHON" />
      </>,
    )
    expect(screen.getByText(i18n.t('enums:achievementLevel.WINNER'))).toBeInTheDocument()
    expect(
      screen.getByRole('img', { name: i18n.t('enums:achievementType.HACKATHON') }),
    ).toBeInTheDocument()
  })
})
