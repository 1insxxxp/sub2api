import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive, ref } from 'vue'
import LegalDocumentView from '../LegalDocumentView.vue'
import type { LoginAgreementDocument } from '@/types'

const { fetchPublicSettings } = vi.hoisted(() => ({ fetchPublicSettings: vi.fn() }))
const locale = ref('zh')
const route = reactive({ params: { documentId: 'privacy' } })
const state = reactive({
  cachedPublicSettings: null as null | {
    site_name: string; login_agreement_documents: LoginAgreementDocument[]; login_agreement_updated_at: string
  },
  fetchPublicSettings,
})
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string, values?: Record<string, string>) => values ? `${key} ${Object.values(values).join(' ')}` : key, locale }),
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => state }))

const documentFixture = { id: 'privacy', title: 'Privacy policy', content_md: '# Terms\n\nFixture content' }
const mounted: ReturnType<typeof mount>[] = []
function render() {
  const wrapper = mount(LegalDocumentView, { global: { stubs: {
    RouterLink: { template: '<a><slot /></a>' }, PublicLogo: true, PublicPreferences: true,
  } } })
  mounted.push(wrapper)
  return wrapper
}
beforeEach(() => {
  locale.value = 'zh'
  route.params.documentId = 'privacy'
  state.cachedPublicSettings = {
    site_name: 'Fixture API', login_agreement_documents: [documentFixture], login_agreement_updated_at: '2026-12-21',
  }
  fetchPublicSettings.mockReset().mockImplementation(async () => state.cachedPublicSettings)
})
afterEach(() => {
  mounted.splice(0).forEach(wrapper => wrapper.unmount())
  document.documentElement.classList.remove('dark')
})

describe('legal document reading', () => {
  it('matches the configured document by ID and keeps its content, title and update date', async () => {
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('.legal-brand').text()).toBe('Fixture API')
    expect(wrapper.get('article > header h1').text()).toBe('Privacy policy')
    expect(wrapper.get('.legal-updated').text()).toContain('2026-12-21')
    expect(wrapper.get('.legal-document-content h1').text()).toBe('Terms')
    route.params.documentId = 'missing'
    await flushPromises()
    expect(wrapper.find('article').exists()).toBe(false)
    expect(wrapper.text()).toContain('legal.notFound')
  })

  it('sanitizes rendered Markdown without removing ordinary links and tables', async () => {
    state.cachedPublicSettings!.login_agreement_documents = [{ ...documentFixture, content_md:
      '<script>alert(1)</script>\n<img src="/fixture.png" onerror="alert(1)">\n\n[bad](javascript:alert)\n\n[help](/home)\n\n| A | B |\n|---|---|\n| 1 | 2 |',
    }]
    const wrapper = render()
    await flushPromises()
    const content = wrapper.get('.legal-document-content')
    expect(content.find('script').exists()).toBe(false)
    expect(content.get('img').attributes('onerror')).toBeUndefined()
    expect(content.html()).not.toContain('href="javascript:')
    expect(content.find('a[href="/home"]').exists()).toBe(true)
    expect(content.find('table').exists()).toBe(true)
  })

  it('shows a loading state, then retries a failed settings request with forced refresh', async () => {
    state.cachedPublicSettings = null
    let resolveSettings!: (value: null) => void
    fetchPublicSettings.mockReturnValueOnce(new Promise<null>(resolve => { resolveSettings = resolve }))
    const wrapper = render()
    expect(wrapper.get('main').attributes('aria-busy')).toBe('true')
    expect(wrapper.find('.legal-loading').exists()).toBe(true)
    resolveSettings(null)
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('legal.loadFailed')
    fetchPublicSettings.mockImplementationOnce(async () => {
      state.cachedPublicSettings = { site_name: 'Recovered', login_agreement_documents: [documentFixture], login_agreement_updated_at: '' }
      return state.cachedPublicSettings
    })
    await wrapper.get('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(fetchPublicSettings).toHaveBeenLastCalledWith(true)
    expect(wrapper.get('article h1').text()).toBe('Privacy policy')
  })

  it('renders empty content as a distinct state', async () => {
    state.cachedPublicSettings!.login_agreement_documents = [{ ...documentFixture, content_md: '  ' }]
    const wrapper = render()
    await flushPromises()
    expect(wrapper.text()).toContain('legal.empty')
    expect(wrapper.text()).not.toContain('legal.notFound')
    expect(wrapper.find('.legal-document-content').exists()).toBe(false)
  })

  it('updates bundled compliance text when language changes without fetching again', async () => {
    route.params.documentId = 'admin-compliance'
    const wrapper = render()
    await flushPromises()
    const chinese = wrapper.get('.legal-document-content').text()
    expect(chinese).toContain('部署与运营合规承诺')
    locale.value = 'en'
    await flushPromises()
    const english = wrapper.get('.legal-document-content').text()
    expect(english).not.toBe(chinese)
    expect(english).toMatch(/administrat/i)
    expect(wrapper.find('.legal-updated').exists()).toBe(false)
    expect(fetchPublicSettings).toHaveBeenCalledTimes(1)
  })

  it('keeps theme changes reactive without remounting the document', async () => {
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('.legal-page').attributes('data-theme')).toBe('light')
    document.documentElement.classList.add('dark')
    await flushPromises()
    expect(wrapper.get('.legal-page').attributes('data-theme')).toBe('dark')
    expect(wrapper.get('article h1').text()).toBe('Privacy policy')
  })
})
