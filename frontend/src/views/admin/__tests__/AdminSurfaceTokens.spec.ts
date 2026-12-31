import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const readPage = (path: string) => readFileSync(resolve(currentDir, '..', path), 'utf8')
const readComponent = (path: string) => readFileSync(resolve(currentDir, '../../../components/admin', path), 'utf8')
const adminSurfaceStyles = readFileSync(resolve(currentDir, '../../../styles/admin-passion.css'), 'utf8')

describe('admin surface token adoption', () => {
  it('maps legacy neutral fills and table rows to the soft surface token', () => {
    expect(adminSurfaceStyles).toContain("[class~='bg-white/80']")
    expect(adminSurfaceStyles).toContain("[class~='bg-slate-50/80']")
    expect(adminSurfaceStyles).toContain(":is(.app-shell-content, .modal-overlay) :is(")
    expect(adminSurfaceStyles).toContain(":not([class~='rounded-full'])")
    expect(adminSurfaceStyles).toContain('.admin-table-mobile-row, .admin-table-body')
    expect(adminSurfaceStyles).toContain('background-color: var(--p-color-surface);')
    expect(adminSurfaceStyles).toContain("data-theme='dark'")
    expect(adminSurfaceStyles).toContain("[class*='dark:bg-dark-']")
    expect(adminSurfaceStyles).toContain("[class*='bg-gray-50/']")
  })

  it.each([
    'CheckinsView.vue',
    'ChannelsView.vue',
    'UsersView.vue',
    'settings/ImageStudioSettingsPanel.vue',
  ])('%s keeps local surfaces free of legacy decorative gradients', (path) => {
    const source = readPage(path)
    const style = source.match(/<style[^>]*>([\s\S]*?)<\/style>/)?.[1] ?? ''

    expect(style).not.toMatch(/(?:linear|radial)-gradient\(/)
    expect(style).toContain('var(--p-color-')
  })

  it('gives check-in reward rows flexible numeric columns and a stable icon action', () => {
    const source = readPage('CheckinsView.vue')

    expect(source).toContain('class="checkins-tier-row')
    expect(source).toContain('grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) var(--p-size-touch-target);')
    expect(source).toContain('data-test="remove-reward-tier"')
    expect(source).toContain('data-test="remove-streak-rule"')
    expect(source).not.toContain('minmax(92px,1fr)')
    expect(source).not.toContain('minmax(84px,auto)')
    expect(source).not.toContain('.checkins-stat-card::after')
  })

  it('uses a semantic surface for the unlimited subscription state', () => {
    const source = readPage('SubscriptionsView.vue')

    expect(source).not.toContain('bg-gradient-to-r')
    expect(source).toContain('class="subscriptions-unlimited')
    expect(source).toMatch(/<PBadge[^>]*tone="success"[^>]*class="subscriptions-unlimited"/)
  })

  it.each([
    'groups/CategoryDefaultGroupDialog.vue',
    'workbench/ModelProbeConfigDialog.vue',
    'account/AccountStatsModal.vue',
    'checkin/CheckinRewardCampaignPanel.vue',
  ])('%s uses neutral surfaces without decorative gradients or lifted cards', (path) => {
    const source = readComponent(path)
    const style = source.match(/<style[^>]*>([\s\S]*?)<\/style>/)?.[1] ?? ''

    expect(source).not.toMatch(/bg-gradient-|(?:linear|radial)-gradient\(/)
    expect(style).toContain('var(--p-color-')
    expect(style).not.toMatch(/translateY\(|--workspace-|--brand-rgb/)
  })

  it('keeps image dimensions together when the settings matrix wraps', () => {
    const source = readPage('settings/ImageStudioSettingsPanel.vue')

    expect(source).toContain('image-studio-dimension')
    expect(source).toContain('white-space: nowrap;')
  })

  it('uses Passion controls throughout the image studio settings panel', () => {
    const source = readPage('settings/ImageStudioSettingsPanel.vue')

    for (const component of ['PButton', 'PFormField', 'PInput', 'PNumberInput', 'PSelect', 'PStatusBadge', 'PSwitch']) {
      expect(source).toContain(component)
    }
    expect(source).not.toMatch(/<(?:input|select|button)\b/)
    expect(source).not.toContain('class="btn ')
    expect(source).not.toContain('class="input"')
  })

  it('uses Passion controls throughout the model first output timeout panel', () => {
    const source = readPage('settings/ModelFirstOutputTimeoutPanel.vue')

    for (const component of ['PButton', 'PInput', 'PInlineAlert', 'PNumberInput', 'PSpinner', 'PStatusBadge', 'PSwitch']) {
      expect(source).toContain(component)
    }
    expect(source).not.toMatch(/<(?:input|select|button)\b/)
    expect(source).not.toMatch(/h\(['"](?:input|select|button)['"]/)
    expect(source).not.toMatch(/class(?:Name)?\s*:\s*['"](?:btn|input)\b/)
  })

  it('uses Passion controls throughout the email template editor', () => {
    const source = readPage('settings/EmailTemplateEditor.vue')

    for (const component of ['PButton', 'PFormField', 'PInlineAlert', 'PInput', 'PSelect', 'PSpinner', 'PStatusBadge', 'PTextarea']) {
      expect(source).toContain(component)
    }
    expect(source).not.toMatch(/<(?:input|select|button|textarea)\b/)
    expect(source).not.toContain('class="btn ')
    expect(source).not.toContain('class="input')
  })

  it('uses Passion controls throughout the OpenAI fast policy user selector', () => {
    const source = readPage('settings/OpenAIFastPolicyUserSelector.vue')

    for (const component of ['PButton', 'PIconButton', 'PSearchInput', 'PSpinner']) {
      expect(source).toContain(component)
    }
    expect(source).not.toMatch(/<(?:input|select|button)\b/)
    expect(source).not.toContain('class="input')
  })
})
