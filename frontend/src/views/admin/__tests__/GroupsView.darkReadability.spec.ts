import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const groupsViewSource = readFileSync(resolve(currentDir, '../GroupsView.vue'), 'utf8')
const adminWorkspaceStyles = readFileSync(resolve(currentDir, '../../../styles/admin-workspace.css'), 'utf8')
const workspaceTokens = readFileSync(resolve(currentDir, '../../../styles/workspace-tokens.css'), 'utf8')
const globalStyles = readFileSync(resolve(currentDir, '../../../style.css'), 'utf8')
const capacityBadgeSource = readFileSync(resolve(currentDir, '../../../components/common/GroupCapacityBadge.vue'), 'utf8')

describe('admin GroupsView dark theme readability contract', () => {
  it('keeps group identity and metadata text on explicit dark-mode colors', () => {
    expect(groupsViewSource).toContain('groups-name groups-cell-value')
    expect(groupsViewSource).toContain('groups-cell-meta font-mono text-xs')
    expect(groupsViewSource).toContain('groups-cell-muted')
    expect(groupsViewSource).toContain('groups-cell-value')
    expect(groupsViewSource).toContain('groups-account-unit')
    expect(groupsViewSource).toContain('groups-usage-label')
    expect(groupsViewSource).toContain('groups-usage-value groups-cell-value')
    expect(groupsViewSource).toContain('groups-billing-badge')
    expect(groupsViewSource).toContain('groups-platform')
  })

  it('keeps provider labels and state badges semantically colored and dark-aware', () => {
    const providerBlock = groupsViewSource.match(/'groups-platform[\s\S]*?<\/span>/)?.[0] ?? ''

    expect(providerBlock).toContain('dark:bg-')
    expect(providerBlock).toContain('dark:text-')
    expect(providerBlock).toMatch(/dark:text-(orange|primary|cyan|zinc|pink|indigo|teal|rose|amber|blue)-/)

    expect(groupsViewSource).toContain("value ? 'groups-exclusive' : 'badge-gray'")
    expect(groupsViewSource).toMatch(/\.groups-exclusive\s*\{\s*background: var\(--p-color-brand-soft\);\s*color: var\(--p-color-brand\);/)
    for (const badgeClass of ['badge-gray', 'badge-success', 'badge-danger']) {
      expect(groupsViewSource).toContain(badgeClass)
      expect(globalStyles).toMatch(new RegExp(`\\.${badgeClass}\\s*\\{[\\s\\S]*?dark:text-[^;]+`))
    }
  })

  it('routes the admin table hierarchy through readable workspace text and surface tokens', () => {
    expect(adminWorkspaceStyles).toMatch(
      /\.admin-console-theme \.app-shell-content\s*\{[\s\S]*?color:\s*var\(--workspace-ink\)/,
    )
    expect(adminWorkspaceStyles).toMatch(
      /\.admin-data-table-head, \.sticky-header-cell\)[\s\S]*?color:\s*var\(--workspace-muted\)/,
    )
    expect(adminWorkspaceStyles).toMatch(
      /\.admin-data-table-body, \.admin-table-body, tbody \.sticky-col\)\s*\{\s*background:\s*var\(--workspace-solid\)/,
    )
    expect(adminWorkspaceStyles).toContain('border-color: var(--workspace-divider)')
  })

  it('defines distinct dark-mode ink and muted tokens for table text hierarchy', () => {
    const darkTokenBlock = workspaceTokens.match(
      /\.dark\s+\.user-workspace,\s*\.dark\.admin-console-theme\s*\{([\s\S]*?)\}/,
    )?.[1] ?? ''

    const tokenValue = (name: string) =>
      darkTokenBlock.match(new RegExp(`--workspace-${name}:\\s*([^;]+);`))?.[1].trim()

    const ink = tokenValue('ink')
    const muted = tokenValue('muted')
    const surface = tokenValue('surface')
    const solid = tokenValue('solid')

    expect(ink).toBeTruthy()
    expect(muted).toBeTruthy()
    expect(surface).toBeTruthy()
    expect(solid).toBeTruthy()
    expect(ink).not.toBe(surface)
    expect(muted).not.toBe(surface)
    expect(ink).not.toBe(solid)
    expect(muted).not.toBe(solid)
  })

  it('keeps capacity badge separators readable in both themes', () => {
    expect(capacityBadgeSource).toContain('group-capacity-separator')
    expect(capacityBadgeSource).toContain('color: var(--workspace-muted')
  })
})
