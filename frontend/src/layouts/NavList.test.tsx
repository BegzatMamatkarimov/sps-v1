import { screen } from '@testing-library/react'
import { HomeIcon } from 'lucide-react'
import { describe, expect, it } from 'vitest'
import type { NavItem } from '@/app/nav'
import { i18n } from '@/i18n'
import { renderUi } from '@/test/renderUi'
import { NavList } from './NavList'

const items: NavItem[] = [
  { to: '/a', labelKey: 'dashboard', icon: HomeIcon, roles: ['STUDENT'] },
  { to: '/b', labelKey: 'grades', icon: HomeIcon, section: 'study', roles: ['STUDENT'] },
  { to: '/c', labelKey: 'rating', icon: HomeIcon, section: 'study', roles: ['STUDENT'] },
  { to: '/d', labelKey: 'assistant', icon: HomeIcon, section: 'tools', roles: ['STUDENT'] },
]

describe('NavList sections', () => {
  it('labels every section after the first, once per group', async () => {
    await i18n.loadNamespaces('nav')
    renderUi(<NavList items={items} />)
    expect(screen.queryByText(i18n.t('nav:sections.overview'))).not.toBeInTheDocument()
    expect(screen.getAllByText(i18n.t('nav:sections.study'))).toHaveLength(1)
    expect(screen.getAllByText(i18n.t('nav:sections.tools'))).toHaveLength(1)
    expect(screen.getAllByRole('link')).toHaveLength(4)
  })

  it('draws dividers instead of labels in the collapsed sidebar', async () => {
    await i18n.loadNamespaces('nav')
    renderUi(<NavList items={items} compact />)
    expect(screen.queryByText(i18n.t('nav:sections.study'))).not.toBeInTheDocument()
    expect(screen.getAllByRole('link')).toHaveLength(4)
  })
})
