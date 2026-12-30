import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const keysViewSource = readFileSync(resolve(currentDir, '../KeysView.vue'), 'utf8')
const keyMobileCardSource = readFileSync(resolve(currentDir, '../../../components/keys/KeyMobileCard.vue'), 'utf8')

describe('KeysView toolbar layout', () => {
  it('keeps filters and primary actions in one toolbar surface', () => {
    expect(keysViewSource).toMatch(/<TablePageLayout[^>]*>[\s\S]*<template #header>[\s\S]*<PPageHeader[\s\S]*<\/template>[\s\S]*<template #filters>\s*<PListToolbar/)
    expect(keysViewSource).toContain('data-test="keys-toolbar"')
    expect(keysViewSource).toContain('data-test="keys-toolbar-actions"')
    expect(keysViewSource).toContain('data-test="custom-groups-entry"')
    expect(keysViewSource).not.toContain('to="/custom-groups"')
    expect(keysViewSource).toContain('@click="showCustomGroupsModal = true"')
    expect(keysViewSource).toContain('data-test="custom-groups-dialog"')
    expect(keysViewSource).toContain('width="full"')
    expect(keysViewSource).toContain('<PListToolbar')
  })

  it('keeps search and creation visible while secondary mobile actions remain reachable', () => {
    expect(keysViewSource).toContain('v-model:filters-open="showFilters"')
    expect(keysViewSource).toContain('data-test="keys-endpoints-toggle"')
    expect(keysViewSource).toContain('data-test="keys-more-toggle"')
    expect(keysViewSource).toContain('data-test="keys-create-entry"')
    expect(keysViewSource).toMatch(/<PButton variant="primary" data-test="keys-create-entry"/)
    expect(keysViewSource).toContain('<PSearchInput')
  })

  it('uses the compact key cards on small desktop screens', () => {
    expect(keysViewSource).toContain(':desktop-breakpoint="1280"')
    expect(keysViewSource).toContain('<KeyMobileCard')
    expect(keyMobileCardSource).toMatch(/\.key-card-actions \.key-card-details-toggle\s*\{[^}]*min-width:\s*var\(--p-size-touch-target\);[^}]*min-height:\s*var\(--p-size-touch-target\);/)
  })

  it('preserves the desktop table scroll height chain', () => {
    expect(keysViewSource).toMatch(
      /\.keys-table\s*\{[^}]*display:\s*flex;[^}]*min-height:\s*0;[^}]*flex:\s*1;[^}]*flex-direction:\s*column;/s
    )
  })

  it('bounds the centered workspace before the table calculates its intrinsic width', () => {
    expect(keysViewSource).toMatch(/\.keys-surface \.keys-workspace\s*\{[^}]*width:\s*100%;[^}]*max-width:\s*var\(--p-layout-content-max\);/s)
  })

  it('uses a bottom sheet for column settings on narrow screens', () => {
    expect(keysViewSource).toContain('isMobileColumnSelector')
    expect(keysViewSource).toContain('data-test="column-selector-backdrop"')
    expect(keysViewSource).toContain('data-test="column-selector-sheet"')
    expect(keysViewSource).toContain('inset-x-2 bottom-2')
    expect(keysViewSource).toContain('@click="closeColumnSelector"')
    expect(keysViewSource).toContain('showColumnDropdown && !isMobileColumnSelector')
  })

  it('uses a bottom sheet for the group selector on narrow screens', () => {
    expect(keysViewSource).toContain('isMobileGroupSelector')
    expect(keysViewSource).toContain('window.innerWidth < 768')
    expect(keysViewSource).toContain('data-test="group-selector-backdrop"')
    expect(keysViewSource).toContain('inset-x-2 bottom-2')
    expect(keysViewSource).toContain("isMobileGroupSelector ? undefined")
    expect(keysViewSource).toContain('const dropdownViewportPadding = 8')
    expect(keysViewSource).toContain(':wrap-name="true"')
    expect(keysViewSource).toContain('data-test="group-selector-trigger"')
    expect(keysViewSource).toContain('class="keys-group-selector"')
    expect(keysViewSource).toContain('.keys-group-selector:hover { background: var(--p-color-hover); }')
  })

  it('uses a wider desktop group selector with matching viewport clamping', () => {
    expect(keysViewSource).toContain("'w-[640px] max-w-[calc(100vw-2rem)] slide-in-from-top-2'")
    expect(keysViewSource).toContain('const dropdownEstWidth = Math.min(640,')
    expect(keysViewSource).not.toContain("'w-[380px] slide-in-from-top-2'")
  })

  it('keeps the teleported group selector opaque and theme-matched', () => {
    expect(keysViewSource).toContain("'passion-ui keys-sheet keys-group-dropdown fixed z-[100000020]")
    expect(keysViewSource).toContain("'keys-group-options min-h-0 space-y-2 overflow-y-auto p-2'")
    expect(keysViewSource).toContain(
      ':global(html.workspace-console-theme.passion-ui) .keys-group-dropdown {\n  background-color: var(--p-color-surface-raised);\n}'
    )
    expect(keysViewSource).toContain(
      ':global(html.workspace-console-theme.passion-ui) .keys-group-options {\n  background-color: var(--p-color-surface-muted);\n}'
    )
    expect(keysViewSource).toContain(
      '.keys-group-search {\n  padding: var(--p-space-12);\n  border-bottom: 1px solid var(--p-color-border-subtle);\n  background: var(--p-color-surface-muted);\n}'
    )
    expect(keysViewSource).toContain(
      '.keys-group-search :deep(.p-input) {\n  min-height: max(var(--p-target), var(--p-size-control-default));\n  background: var(--p-color-surface-muted);\n}'
    )
  })

  it('closes the group selector when the viewport size changes', () => {
    expect(keysViewSource).toContain("window.addEventListener('resize', closeGroupSelector)")
    expect(keysViewSource).toContain("window.removeEventListener('resize', closeGroupSelector)")
  })

  it('shows the bound custom group instead of treating the key as ungrouped', () => {
    expect(keysViewSource).toContain('v-else-if="row.custom_group"')
    expect(keysViewSource).toContain(':name="row.custom_group.name"')
    expect(keysViewSource).toContain('class="keys-custom-group-badge min-w-0 max-w-full"')
    expect(keysViewSource).not.toContain('.keys-custom-group-badge {')
    expect(keysViewSource).toContain("<span v-else class=\"keys-muted\">{{ t('keys.noGroup') }}</span>")
  })

  it('keeps incomplete API status values from leaking translation keys into the table', () => {
    expect(keysViewSource).toContain(':label="keyStatusLabel(value)"')
    expect(keysViewSource).toContain("return t('common.unknown')")
  })

  it('uses the public searchable combobox for key groups and preserves rate details', () => {
    const groupField = keysViewSource.match(/<PFormField[^>]*:label="t\('keys\.groupLabel'\)"[\s\S]*?<\/PFormField>/)?.[0] ?? ''
    expect(groupField).toContain('<PCombobox')
    expect(groupField).toContain('v-model:query="keyGroupQuery"')
    expect(groupField).toContain(':options="formGroupOptions"')
    expect(keysViewSource).toContain('displayLabel:')
    expect(groupField).toContain('<GroupOptionItem')
    expect(groupField).not.toContain('<Select')
  })

  it('keeps the responsive custom-group combobox and clears the standard group', () => {
    expect(keysViewSource).toContain('data-test="custom-group-selector"')
    expect(keysViewSource).toContain(':options="customGroupOptions"')
    expect(keysViewSource).toContain('@update:modelValue="formData.group_id = null"')
    expect(keysViewSource).not.toContain('<select v-model="formData.custom_group_id"')
  })
})
