import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDir, '../workspace-components.css'), 'utf8')
const workspaceShellSource = readFileSync(resolve(currentDir, '../workspace-shell.css'), 'utf8')
const globalSource = readFileSync(resolve(currentDir, '../../style.css'), 'utf8')
const userWorkspaceSource = readFileSync(resolve(currentDir, '../user-workspace.css'), 'utf8')
const passionSource = readFileSync(resolve(currentDir, '../../components/passion/passion.css'), 'utf8')
const passionTokensSource = readFileSync(resolve(currentDir, '../../components/passion/tokens.css'), 'utf8')
const workspaceTokensSource = readFileSync(resolve(currentDir, '../workspace-tokens.css'), 'utf8')
const pickerSource = readFileSync(resolve(currentDir, '../passion-picker-adapters.css'), 'utf8')
const appSource = readFileSync(resolve(currentDir, '../../App.vue'), 'utf8')
const groupOptionSource = readFileSync(resolve(currentDir, '../../components/common/GroupOptionItem.vue'), 'utf8')
const paymentAmountSource = readFileSync(resolve(currentDir, '../../components/payment/AmountInput.vue'), 'utf8')
const paymentMethodSource = readFileSync(resolve(currentDir, '../../components/payment/PaymentMethodSelector.vue'), 'utf8')
const paginationSource = readFileSync(resolve(currentDir, '../../components/passion/data/PPagination.vue'), 'utf8')
const keyPageSource = readFileSync(resolve(currentDir, '../../views/user/KeysView.vue'), 'utf8')
const checkinPageSource = readFileSync(resolve(currentDir, '../../views/user/CheckinView.vue'), 'utf8')

const userNavigationPages = [
  '../../views/ModelPlazaView.vue',
  '../../views/user/AvailableChannelsView.vue',
  '../../views/user/KeysView.vue',
  '../../views/user/ImageStudioView.vue',
  '../../views/user/UsageView.vue',
  '../../views/user/ChannelStatusV1View.vue',
  '../../views/user/ChannelStatusV2View.vue',
  '../../views/user/SubscriptionsView.vue',
  '../../views/user/PaymentView.vue',
  '../../views/user/UserOrdersView.vue',
  '../../views/user/RedeemView.vue',
  '../../views/user/LotteryView.vue',
  '../../views/user/AffiliateView.vue',
  '../../views/user/ProfileView.vue',
  '../../views/user/BalanceTransferView.vue',
  '../../views/user/ModelRankingView.vue',
]

describe('workspace component adapters', () => {
  it('normalizes the shared legacy controls to Passion tokens', () => {
    expect(source).toContain("html.workspace-console-theme.passion-ui .passion-workspace-shell .btn-primary")
    expect(source).toContain('background: var(--p-color-primary);')
    expect(source).toContain('font: var(--p-type-label);')
    expect(source).toContain('var(--p-color-border-control)')
  })

  it('covers tables, tabs, overlays, and pagination', () => {
    expect(source).toContain('.table-wrapper')
    expect(source).toContain("[role='tablist']")
    expect(source).toContain('.modal-content')
    expect(source).toContain('.pagination-shell')
    expect(source).toContain('.admin-form-section')
    expect(source).toContain('.admin-inline-action')
  })

  it('keeps touch targets and reduced motion explicit', () => {
    expect(source).toContain('var(--p-size-touch-target)')
    expect(source).toContain('@media (prefers-reduced-motion: reduce)')
  })

  it('uses the login input focus shadow for direct and composite controls', () => {
    expect(passionSource).toContain('var(--p-color-input-focus)')
    expect(passionSource).toContain('.passion-ui .p-button:not([data-variant="primary"]):not([data-variant="danger"]):not([data-variant="ghost"])')
    expect(pickerSource).toContain('var(--p-color-input-focus)')
    expect(source).toContain('border-color: var(--p-color-input-focus);')
    expect(source).not.toContain('focus:ring-primary-500/25')
    expect(passionSource).toContain('--p-control-focus-shadow: var(--p-public-entry-input-shadow-focus')
    expect(passionSource).toContain('box-shadow: var(--p-control-focus-shadow);')
    expect(pickerSource).toContain('box-shadow: var(--p-control-focus-shadow);')
    expect(source).toContain('box-shadow: var(--p-control-focus-shadow);')
    expect(passionTokensSource).toContain('--p-public-entry-input-shadow-focus: 0 0 0 3px var(--p-color-input-focus-ring);')
    expect(passionTokensSource).toContain('--p-color-input-border: #e8e8e8;')
    expect(passionTokensSource).toContain('--p-color-button-border: #ebebeb;')
    expect(source).not.toContain('p-color-input-focus-ring')
    expect(source).toContain(":is(.input-error, .select-trigger-error, [aria-invalid='true'])")
  })

  it('overrides Tailwind dark universal borders on shared Passion controls', () => {
    expect(source).toContain('.passion-workspace-shell .passion-ui :is(.p-input, .p-textarea, .p-select-trigger)')
    expect(source).toContain('border-color: var(--p-color-input-border);')
    expect(source).toContain('border-color: var(--p-color-input-hover);')
    expect(source).toContain(".passion-ui .p-button:not([data-variant='primary']):not([data-variant='danger'])")
    expect(source).toContain(".passion-ui .p-button[data-variant='primary']")
  })

  it('keeps focused Passion controls on the input-focus token after normalizing their default border', () => {
    const focusedControl = source.match(/html\.workspace-console-theme\.passion-ui \.passion-workspace-shell \.passion-ui :is\(\.p-input, \.p-textarea, \.p-select-trigger\):is\(:focus, :focus-visible, :focus-within\)\s*\{([^}]*)\}/)?.[1]
    expect(focusedControl).toContain('border-color: var(--p-color-input-focus);')
    expect(focusedControl).toContain('box-shadow: var(--p-control-focus-shadow);')
    const normalizedSelector = source.match(/(html\.workspace-console-theme\.passion-ui \.passion-workspace-shell \.passion-ui :is\(\.p-input, \.p-textarea, \.p-select-trigger\)[^{]+)\s*\{\s*border-color: var\(--p-color-input-border\);/)?.[1]
    expect(normalizedSelector).toContain(":not([aria-invalid='true']):not(:has([aria-invalid='true']))")
    expect(normalizedSelector).toContain(':not(:focus):not(:focus-visible):not(:focus-within)')
  })

  it('keeps tag input focus to a single neutral border', () => {
    expect(source).not.toContain('p-color-input-focus-ring')
    expect(source).not.toContain('rgba(var(--brand-rgb), 0.1)')
    expect(source).not.toContain('rgba(59, 130, 246, 0.16)')
  })

  it('keeps legacy field hover borders neutral across palettes', () => {
    const block = source.match(/:is\(\.input, \.textarea, \.select-trigger, \.date-picker-trigger, \.search-input\):hover[^{}]*\{([^}]*)\}/)?.[1]
    expect(block).toContain('border-color: var(--p-color-input-hover);')
    expect(block).not.toContain('var(--p-color-brand)')
  })

  it('uses neutral surfaces and text for interactive selection states', () => {
    const segment = passionSource.match(/\.p-segment input:checked \+ span\s*\{([^}]*)\}/)?.[1]
    const workspaceTabs = source.match(/\.passion-workspace-shell :is\(\.tab-active, \.channel-tab-active, \[role='tab'\]\[aria-selected='true'\]\):not\(\.p-tab\)\s*\{([^}]*)\}/)?.[1]
    expect(segment).toContain('background: var(--p-color-surface-raised);')
    expect(segment).toContain('color: var(--p-color-text);')
    expect(workspaceTabs).toContain('background: var(--p-color-active);')
    expect(workspaceTabs).toContain('color: var(--p-color-text);')
    expect(passionSource).toContain('.p-table tr[aria-selected="true"] { background: var(--p-color-active); }')
    expect(paginationSource).toContain('[aria-current] { color: var(--p-color-text); background: var(--p-color-active);')
    const neutralSelection = 'border-color: var(--p-color-primary); box-shadow: inset 0 0 0 1px var(--p-color-primary);'
    expect(paymentAmountSource).toContain(`button[aria-pressed="true"] { ${neutralSelection}`)
    expect(paymentMethodSource).toContain(`button[aria-pressed="true"]:enabled { ${neutralSelection}`)
  })

  it('keeps checkboxes and switches on the neutral primary colors', () => {
    expect(passionSource).toContain('accent-color: var(--p-color-primary);')
    expect(passionSource).toContain('.p-switch[aria-checked="true"] > span { background: var(--p-color-primary); }')
    expect(passionSource).not.toContain('.p-switch[aria-checked="true"] > span { background: var(--p-color-brand); }')
  })

  it('keeps the calendar spacing consistent at every breakpoint', () => {
    const grids = [...checkinPageSource.matchAll(/\.checkin-calendar-grid\s*\{([^}]*)\}/g)]
    expect(grids).toHaveLength(1)
    expect(grids[0][1]).toContain('padding: var(--p-space-8);')
    expect(grids[0][1]).toContain('gap: 5px;')
  })

  it('marks a selected day without overriding its check-in surface or reward color', () => {
    const selection = checkinPageSource.match(/\.checkin-calendar-day\.is-selected\s*\{([^}]*)\}/)?.[1]
    expect(selection).toContain('box-shadow: inset 0 0 0 1px var(--calendar-selection);')
    expect(selection).not.toMatch(/background|color:/)
    expect(checkinPageSource).not.toContain('.is-selected .checkin-day-reward')
  })

  it('keeps browser text selection separate from neutral control selection', () => {
    expect(workspaceShellSource).not.toContain('--brand-selection-bg:')
    expect(workspaceShellSource).not.toContain('--brand-selection-text:')
    expect(globalSource).toContain('--brand-selection-bg: #e5e5e5;')
    expect(globalSource).toContain('--brand-selection-bg: #ededed;')
    expect(keyPageSource).toContain(".keys-group-provider-filter[aria-pressed='true'] {\n  background: var(--p-color-active);\n  color: var(--p-color-text);")
    expect(keyPageSource).toContain('tr[data-row-id]:has(input:checked) td) { background: var(--p-color-active); }')
  })

  it('excludes composite Passion fields from legacy input chrome in default and focus states', () => {
    const selectors = [...source.matchAll(/([^{}]+)\{[^{}]*border(?:-color)?:[^{}]*\}/g)]
      .map(match => match[1])
      .filter(selector => selector.includes("input[type='search']"))

    expect(selectors).toHaveLength(2)
    for (const selector of selectors) {
      expect(selector).toContain(':not(:where(.p-input > input, .p-textarea))')
    }
    expect(source).not.toContain(':is(.p-input, .p-query) > input')
  })

  it('keeps API key card actions touch-sized through the tablet breakpoint', () => {
    expect(source).toContain('@media (max-width: 1279px)')
    expect(source).toContain('.key-card :is(.p-icon-button, .keys-row-actions .p-button)')
  })

  it('keeps user workspace surfaces neutral and touch-sized', () => {
    expect(userWorkspaceSource).toContain('background: var(--workspace-surface);')
    expect(userWorkspaceSource).toContain('box-shadow: none;')
    expect(userWorkspaceSource).toContain('box-shadow: var(--p-color-shadow-popover);')
    expect(userWorkspaceSource).toContain('var(--p-size-touch-target)')
    expect(userWorkspaceSource).not.toContain('backdrop-filter: blur(')
  })

  it('separates the neutral workspace canvas from white content and control surfaces', () => {
    expect(passionTokensSource).toContain('--p-color-canvas: #fafafa;')
    expect(passionTokensSource).toContain('--p-color-surface: #ffffff;')
    expect(passionTokensSource).toContain('--p-color-surface-raised: #ffffff;')
    expect(workspaceTokensSource).toContain('--workspace-canvas: var(--p-color-canvas);')
    expect(workspaceTokensSource).toContain('--workspace-surface: var(--p-color-surface);')
    expect(workspaceTokensSource).toContain('--workspace-solid: var(--p-color-surface);')
    expect(workspaceTokensSource).toContain('--workspace-control: var(--p-color-surface);')
    expect(workspaceTokensSource).toContain('--workspace-highlight: transparent;')
    expect(workspaceTokensSource).not.toContain('--workspace-surface: rgb(255 255 255 / 96%);')
    expect(workspaceTokensSource).not.toContain('--workspace-solid: #fff;')
    expect(workspaceTokensSource).not.toContain('--workspace-control: rgb(255 255 255 / 92%);')
    expect(workspaceTokensSource).not.toContain('--workspace-highlight: rgb(255 255 255 / 82%);')
    expect(source).toContain("html.workspace-console-theme.passion-ui .passion-admin-shell .app-shell-content")
    expect(source).toContain("[class~='rounded-xl'][class*='border']")
    expect(source).toContain("[class~='bg-white/80']")
    expect(source).toContain('background: var(--p-color-surface);\n  box-shadow: var(--p-color-shadow-dialog);')
  })

  it('adapts neutral legacy panels inside pages and teleported dialogs', () => {
    expect(source).toContain('html.workspace-console-theme.passion-ui :is(.app-shell-content, .modal-overlay) :is(')
    expect(source).toContain("[class~='bg-white']")
    expect(source).toContain("[class~='bg-dark-800']")
  })

  it('keeps shared group options on flat theme surfaces', () => {
    const style = groupOptionSource.match(/<style scoped>([\s\S]*?)<\/style>/)?.[1] ?? ''
    expect(style).toContain('background-color: var(--p-color-surface, #ffffff);')
    expect(style).toContain('background-color: var(--p-color-active);')
    expect(style).not.toContain('var(--p-color-brand-soft')
    expect(style).not.toMatch(/(?:linear|radial)-gradient\(/)
    expect(style).not.toMatch(/box-shadow:\s*(?:inset|0\s)/)
  })

  it('keeps all usage distribution rings on one fixed chart footprint', () => {
    const usageSource = readFileSync(resolve(currentDir, '../usage-records.css'), 'utf8')
    expect(usageSource).toContain('.user-usage-workspace .usage-distribution .usage-chart-ring')
    expect(usageSource).toContain('width: 132px;')
    expect(usageSource).toContain('height: 132px;')
    expect(usageSource).toContain('flex: 0 0 132px;')
  })

  it('loads the shared user workspace styles across every account navigation page', () => {
    expect(appSource).toContain("import '@/styles/user-workspace.css'")
    for (const page of userNavigationPages) {
      const pageSource = readFileSync(resolve(currentDir, page), 'utf8')
      expect(pageSource, page).toContain('user-workspace')
    }
  })
})
