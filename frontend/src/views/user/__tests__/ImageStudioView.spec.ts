import { flushPromises, mount, enableAutoUnmount, type VueWrapper } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

import './nativeDialog'

import ImageStudioView from '../ImageStudioView.vue'

const { getConfig, getOptions, generate, createTask, getTask, listTasks, edit, list, deleteImage, downloadImageFile, listKeys, refreshUser, showError, showSuccess, apiPost } =
  vi.hoisted(() => ({
    getConfig: vi.fn(),
    getOptions: vi.fn(),
    generate: vi.fn(),
    createTask: vi.fn(),
    getTask: vi.fn(),
    listTasks: vi.fn(),
    edit: vi.fn(),
    list: vi.fn(),
    deleteImage: vi.fn(),
    downloadImageFile: vi.fn(),
    listKeys: vi.fn(),
    refreshUser: vi.fn(),
    showError: vi.fn(),
    showSuccess: vi.fn(),
    apiPost: vi.fn(),
  }))

vi.mock('@/api/client', () => ({ apiClient: { post: apiPost } }))

vi.mock('@/api/images', () => ({
  imageStudioAPI: {
    getConfig,
    getOptions,
    generate,
    createTask,
    getTask,
    listTasks,
    edit,
    list,
    delete: deleteImage,
    download: downloadImageFile,
  },
}))

vi.mock('@/api/keys', () => ({
  keysAPI: {
    list: listKeys,
  },
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    user: { balance: 20 },
    refreshUser,
  }),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError,
    showSuccess,
  }),
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
    }),
  }
})

const config = {
  enabled: true,
  aspect_ratios: [
    { ratio: '1:1', size: '1024x1024', billing_tier: '1K' },
    { ratio: '16:9', size: '1536x864', billing_tier: '2K' },
  ],
  max_reference_image_mb: 20,
  retention_days: 30,
  max_images_per_user: 100,
}

const options = {
  enabled: true,
  default_group_id: 9,
  groups: [
    {
      id: 9,
      name: 'Image Pro',
      description: 'Pro image pool',
      platform: 'openai',
      models: [
        {
          model: 'gpt-image-2',
          label: 'gpt-image-2',
          capabilities: ['generation', 'edit'],
        },
      ],
      qualities: [
        { quality: '1K', label: '1K', billing_tier: '1K', estimated_cost: 0.03 },
        { quality: '2K', label: '2K', billing_tier: '2K', estimated_cost: 0.07 },
        { quality: '4K', label: '4K', billing_tier: '4K', estimated_cost: 0.16 },
      ],
      prices: [
        {
          ratio: '16:9',
          quality: '4K',
          size: '3840x2160',
          billing_tier: '4K',
          estimated_cost: 0.16,
        },
      ],
    },
  ],
}

const apiKeys = {
  items: [
    {
      id: 15,
      user_id: 42,
      key: 'sk-local-image-key',
      name: 'Image Key',
      group_id: 9,
      status: 'active',
      ip_whitelist: [],
      ip_blacklist: [],
      last_used_at: null,
      quota: 0,
      quota_used: 0,
      expires_at: null,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
      group: {
        id: 9,
        name: 'Image Pro',
        description: 'Pro image pool',
        platform: 'openai',
        rate_multiplier: 1,
        is_exclusive: false,
        status: 'active',
        subscription_type: 'standard',
        daily_limit_usd: null,
        weekly_limit_usd: null,
        monthly_limit_usd: null,
        allow_image_generation: true,
        image_rate_independent: false,
        image_rate_multiplier: 1,
        image_price_1k: null,
        image_price_2k: null,
        image_price_4k: null,
        claude_code_only: false,
        fallback_group_id: null,
        fallback_group_id_on_invalid_request: null,
        require_oauth_only: false,
        require_privacy_set: false,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      },
      rate_limit_5h: 0,
      rate_limit_1d: 0,
      rate_limit_7d: 0,
      usage_5h: 0,
      usage_1d: 0,
      usage_7d: 0,
      window_5h_start: null,
      window_1d_start: null,
      window_7d_start: null,
      reset_5h_at: null,
      reset_1d_at: null,
      reset_7d_at: null,
    },
  ],
  total: 1,
  page: 1,
  page_size: 100,
  pages: 1,
}

function vueSource(): string {
  return readFileSync('src/views/user/ImageStudioView.vue', 'utf-8')
}

function cssRulesFor(selector: string): string[] {
  const escapedSelector = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const matches = vueSource().matchAll(new RegExp(`${escapedSelector}\\s*\\{([^}]*)\\}`, 'g'))
  return Array.from(matches, (match) => match[1] ?? '')
}

function choice(wrapper: VueWrapper, group: string, value: string | number) {
  return wrapper.get('.image-studio-' + group + '-picker input[value="' + value + '"]')
}
function findChoice(wrapper: VueWrapper, group: string, value: string | number) {
  return wrapper.find('.image-studio-' + group + '-picker input[value="' + value + '"]')
}
function choiceLabel(wrapper: VueWrapper, group: string, value: string | number) {
  return choice(wrapper, group, value).element.closest('label')?.textContent ?? ''
}
async function selectRatio(wrapper: VueWrapper, ratio: string) {
  await wrapper.get('.image-studio-ratio-picker').trigger('click')
  const option = wrapper.findAll('.p-select [role="option"]').find(item => item.text().startsWith(ratio + ' '))!
  await option.trigger('click')
}
function pricedImageModel(model: string, cost: number) {
  const qualities = ['1K', '2K', '4K'].map((quality) => ({
    quality,
    label: quality,
    billing_tier: quality,
    estimated_cost: cost,
  }))
  return {
    model,
    label: model,
    capabilities: ['generation', 'edit'],
    qualities,
    prices: config.aspect_ratios.flatMap(({ ratio }) => qualities.map(({ quality, billing_tier }) => ({
      ratio,
      quality,
      size: `${model}-${ratio}-${quality}`,
      billing_tier,
      estimated_cost: cost,
    }))),
  }
}

enableAutoUnmount(afterEach)

describe('ImageStudioView', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.useRealTimers()
    window.sessionStorage.clear()
  })

  beforeEach(() => {
    Object.defineProperty(URL, 'createObjectURL', {
      configurable: true,
      value: vi.fn((file: File) => `blob:${file.name}`),
    })
    Object.defineProperty(URL, 'revokeObjectURL', {
      configurable: true,
      value: vi.fn(),
    })

    getConfig.mockReset()
    getOptions.mockReset()
    generate.mockReset()
    createTask.mockReset()
    getTask.mockReset()
    listTasks.mockReset()
    edit.mockReset()
    apiPost.mockReset()
    list.mockReset()
    deleteImage.mockReset()
    downloadImageFile.mockReset()
    downloadImageFile.mockResolvedValue({
      blob: new Blob(['png-bytes'], { type: 'image/png' }),
      filename: 'passion-api-image-9.png',
    })
    listKeys.mockReset()
    refreshUser.mockReset()
    showError.mockReset()
    showSuccess.mockReset()
    window.sessionStorage.clear()

    getConfig.mockResolvedValue(config)
    getOptions.mockResolvedValue(options)
    listKeys.mockResolvedValue(apiKeys)
    list.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 12, pages: 0 })
    listTasks.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 5, pages: 0 })
    generate.mockResolvedValue({
      id: 9,
      mode: 'generation',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '1:1',
      size: '1024x1024',
      image_url: 'https://assets.example.com/generated.png',
      cost: 0.1,
      bytes: 100,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    })
    createTask.mockResolvedValue({
      id: 22,
      mode: 'generation',
      status: 'queued',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '16:9',
      quality: '4K',
      size: '3840x2160',
      estimated_cost: 0.16,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    })
    getTask.mockResolvedValue({
      id: 22,
      mode: 'generation',
      status: 'succeeded',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '16:9',
      quality: '4K',
      size: '3840x2160',
      estimated_cost: 0.16,
      source_image_count: 0,
      image: {
        id: 9,
        mode: 'generation',
        model: 'gpt-image-2',
        prompt: 'blue gateway',
        aspect_ratio: '16:9',
        size: '3840x2160',
        image_url: 'https://assets.example.com/generated.png',
        cost: 0.1,
        bytes: 100,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      },
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    })
  })

  it('does not fall back to the global model list when the selected key has no image models', async () => {
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [] }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect(wrapper.get('[data-testid="image-studio-generate-button"]').attributes('disabled')).toBeDefined()
    expect((wrapper.get('[data-testid="image-studio-model-select"]').element as HTMLInputElement).value).not.toContain('gpt-image')
    wrapper.unmount()
  })

  it('quotes the selected NAI model for each quality and output count without mixing group prices', async () => {
    const nai45 = pricedImageModel('nai-diffusion-4-5-full', 0.06)
    const nai5 = pricedImageModel('nai-diffusion-5-full', 0.25)
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [nai45, nai5] }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()

    for (const [modelIndex, model, expectedCosts] of [
      [0, nai45, ['$0.06', '$0.12', '$0.24']],
      [1, nai5, ['$0.25', '$0.50', '$1.00']],
    ] as const) {
      await wrapper.get('[data-testid="image-studio-model-select"]').trigger('click')
      await wrapper.findAll('.image-studio-foundation-row .p-field:last-child .p-combobox [role="option"]')[modelIndex].trigger('click')
      for (const quality of ['1K', '2K', '4K']) {
        expect(choiceLabel(wrapper, 'quality', quality)).toContain(expectedCosts[0])
        await choice(wrapper, 'quality', quality).setValue(true)
        for (const [count, cost] of [[1, expectedCosts[0]], [2, expectedCosts[1]], [4, expectedCosts[2]]] as const) {
          await choice(wrapper, 'count', count).setValue(true)
          expect(wrapper.get('.image-studio-cost-preview strong').text()).toBe(cost)
        }
        await selectRatio(wrapper, '16:9')
        expect(wrapper.get('.image-studio-ratio-picker').text()).toContain(`${model.model}-16:9-${quality}`)
        expect(wrapper.get('.image-studio-cost-preview small').text()).toContain(`${model.model}-16:9-${quality}`)
      }
    }
    expect(getOptions).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('uses legacy group quotes after switching away from a model-priced group', async () => {
    const nai = pricedImageModel('nai-diffusion-4-5-full', 0.06)
    getOptions.mockResolvedValueOnce({ ...options, groups: [
      { ...options.groups[0], models: [nai] },
      { ...options.groups[0], id: 10, name: 'Legacy image group' },
    ] })
    listKeys.mockResolvedValueOnce({ ...apiKeys, items: [...apiKeys.items, { ...apiKeys.items[0], id: 16, name: 'Legacy key', group_id: 10 }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect(wrapper.get('.image-studio-cost-preview strong').text()).toContain('$0.06')
    await wrapper.get('[data-testid="image-studio-api-key-select"]').trigger('click')
    await wrapper.findAll('.image-studio-foundation-row .p-field:first-child .p-combobox [role="option"]')[1].trigger('click')
    expect(choiceLabel(wrapper, 'quality', '1K')).toContain('$0.03')
    expect(wrapper.get('.image-studio-cost-preview strong').text()).toContain('$0.03')
    await choice(wrapper, 'quality', '4K').setValue(true)
    await selectRatio(wrapper, '16:9')
    expect(wrapper.get('.image-studio-cost-preview strong').text()).toContain('$0.16')
    expect(wrapper.get('.image-studio-ratio-picker').text()).toContain('3840x2160 / 4K')
    await wrapper.get('[data-testid="image-studio-api-key-select"]').trigger('click')
    await wrapper.findAll('.image-studio-foundation-row .p-field:first-child .p-combobox [role="option"]')[0].trigger('click')
    expect(wrapper.get('.image-studio-cost-preview strong').text()).toContain('$0.06')
    wrapper.unmount()
  })

  it('preserves explicitly free model prices instead of falling back to the group price', async () => {
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [pricedImageModel('free-image', 0)] }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    for (const quality of ['1K', '2K', '4K']) {
      expect(choiceLabel(wrapper, 'quality', quality)).toContain('$0.00')
      await choice(wrapper, 'quality', quality).setValue(true)
      await choice(wrapper, 'count', '4').setValue(true)
      expect(wrapper.get('.image-studio-cost-preview strong').text()).toContain('$0.00')
    }
    wrapper.unmount()
  })

  it('does not borrow legacy ratio prices when only model quality quotes are provided', async () => {
    const { prices: _prices, ...nai } = pricedImageModel('nai-diffusion-4-5-full', 0.06)
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [nai] }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await choice(wrapper, 'quality', '4K').setValue(true)
    await selectRatio(wrapper, '16:9')
    expect(wrapper.get('.image-studio-cost-preview strong').text()).toContain('$0.06')
    expect(wrapper.get('.image-studio-ratio-picker').text()).not.toContain('3840x2160')
    wrapper.unmount()
  })

  it.each([
    { qualities: [], prices: [] },
    { qualities: [] },
    { prices: [] },
  ])('shows an unknown estimate for an explicitly empty model quote domain: %j', async (quotes) => {
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [{
      ...options.groups[0].models[0],
      ...quotes,
    }] }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect(wrapper.get('.image-studio-cost-preview strong').text()).toBe('-')
    expect(wrapper.get('.image-studio-quality-picker').text()).not.toContain('$0.00')
    expect(wrapper.findAll('.image-studio-quality-picker small').map((item) => item.text())).not.toContain('$0.03')
    wrapper.unmount()
  })

  it('updates discovered models on key switch and preserves a model supported by both keys', async () => {
    const extra = { model: 'gpt-image-new', label: 'gpt-image-new', capabilities: ['generation', 'edit'] }
    getOptions.mockResolvedValueOnce({ ...options, groups: [
      { ...options.groups[0], models: [...options.groups[0].models, extra] },
      { ...options.groups[0], id: 10, name: 'Second group', models: [extra] },
    ] })
    listKeys.mockResolvedValueOnce({ ...apiKeys, items: [...apiKeys.items, { ...apiKeys.items[0], id: 16, name: 'Second key', group_id: 10 }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await wrapper.get('[data-testid="image-studio-model-select"]').trigger('click')
    await wrapper.findAll('.image-studio-foundation-row .p-field:last-child .p-combobox [role="option"]')[1].trigger('click')
    await wrapper.get('[data-testid="image-studio-api-key-select"]').trigger('click')
    await wrapper.findAll('.image-studio-foundation-row .p-field:first-child .p-combobox [role="option"]')[1].trigger('click')
    expect((wrapper.get('[data-testid="image-studio-model-select"]').element as HTMLInputElement).value).toContain('gpt-image-new')
    await wrapper.get('[data-testid="image-studio-api-key-select"]').trigger('click')
    await wrapper.findAll('.image-studio-foundation-row .p-field:first-child .p-combobox [role="option"]')[0].trigger('click')
    expect((wrapper.get('[data-testid="image-studio-model-select"]').element as HTMLInputElement).value).toContain('gpt-image-new')
    wrapper.unmount()
  })

  it('filters models by generation and edit capability', async () => {
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [
      { model: 'generation-only', label: 'generation-only', capabilities: ['generation'] },
      { model: 'edit-only', label: 'edit-only', capabilities: ['edit'] },
    ] }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await wrapper.get('[data-testid="image-studio-model-select"]').trigger('click')
    expect(wrapper.get('.image-studio-foundation-row .p-field:last-child [role="listbox"]').text()).not.toContain('edit-only')
    await wrapper.findAll('.image-studio-mode-switch input')[1].setValue(true)
    await flushPromises()
    expect((wrapper.get('[data-testid="image-studio-model-select"]').element as HTMLInputElement).value).toContain('edit-only')
    wrapper.unmount()
  })

  it('ignores legacy defaults and replaces incompatible models when switching key groups', async () => {
    getConfig.mockResolvedValueOnce({ ...config, default_model: 'gpt-image-legacy', allowed_models: ['gpt-image-legacy'] })
    getOptions.mockResolvedValueOnce({
      ...options,
      default_model: 'gpt-image-legacy',
      groups: [
        { ...options.groups[0], models: [
          ...options.groups[0].models,
          { model: 'gpt-image-legacy', label: 'gpt-image-legacy', capabilities: ['generation', 'edit'] },
        ] },
        { ...options.groups[0], id: 10, platform: 'grok', models: [
          { model: 'grok-imagine-image', label: 'grok-imagine-image', capabilities: ['generation', 'edit'] },
        ] },
      ],
    })
    listKeys.mockResolvedValueOnce({ ...apiKeys, items: [
      ...apiKeys.items,
      { ...apiKeys.items[0], id: 16, name: 'Grok key', group_id: 10 },
    ] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect((wrapper.get('[data-testid="image-studio-model-select"]').element as HTMLInputElement).value).toContain('gpt-image-2')
    await wrapper.get('[data-testid="image-studio-api-key-select"]').trigger('click')
    await wrapper.findAll('.image-studio-foundation-row .p-field:first-child .p-combobox [role="option"]')[1].trigger('click')
    await flushPromises()
    expect((wrapper.get('[data-testid="image-studio-model-select"]').element as HTMLInputElement).value).toContain('grok-imagine-image')
    await wrapper.get('[data-testid="image-studio-model-select"]').trigger('click')
    expect(wrapper.get('.image-studio-foundation-row .p-field:last-child [role="listbox"]').text()).not.toContain('gpt-image')
    wrapper.unmount()
  })

  it('renders enabled config controls and appends generated images to gallery', async () => {
    vi.useFakeTimers()
    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.text()).toContain('gpt-image-2')
    expect((wrapper.get('[data-testid="image-studio-api-key-select"]').element as HTMLInputElement).value).toBe('Image Key')
    expect(wrapper.text()).toContain('Image Pro')
    expect(wrapper.text()).toContain('4K')
    expect(wrapper.text()).toContain('imageStudio.quality4KRisk')
    expect(wrapper.text()).toContain('1:1')
    expect(wrapper.text()).toContain('16:9')

    await choice(wrapper, 'quality', '4K').setValue(true)
    await selectRatio(wrapper, '16:9')
    expect(wrapper.text()).toContain('imageStudio.quality4KInlineHint')
    await wrapper.get('[data-testid="image-studio-prompt"]').setValue('blue gateway')
    await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
    expect(wrapper.find('[data-testid="image-studio-generating-overlay"]').exists()).toBe(true)
    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()

    expect(createTask).toHaveBeenCalledWith({
      mode: 'generation',
      api_key_id: 15,
      group_id: 9,
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '16:9',
      quality: '4K',
    })
    expect(getTask).toHaveBeenCalledWith(22)
    expect(wrapper.find('img[src="https://assets.example.com/generated.png"]').exists()).toBe(true)
    expect(refreshUser).toHaveBeenCalled()
  })

  it('downloads generated images through the same-origin download endpoint', async () => {
    vi.useFakeTimers()
    const click = vi.fn()
    const appendChild = vi.spyOn(document.body, 'appendChild')
    const createElement = vi.spyOn(document, 'createElement')
    vi.mocked(URL.createObjectURL).mockReturnValueOnce('blob:downloaded-image')
    createElement.mockImplementation(((tagName: string) => {
      const element = document.createElementNS('http://www.w3.org/1999/xhtml', tagName) as HTMLElement
      if (tagName.toLowerCase() === 'a') {
        Object.defineProperty(element, 'click', { configurable: true, value: click })
      }
      return element
    }) as typeof document.createElement)

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()
    await wrapper.get('[data-testid="image-studio-prompt"]').setValue('blue gateway')
    await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()

    await wrapper.get('.image-studio-current-actions button:nth-child(2)').trigger('click')
    await flushPromises()

    expect(downloadImageFile).toHaveBeenCalledWith(9)
    expect(click).toHaveBeenCalled()
    const anchor = appendChild.mock.calls
      .map(([node]) => node)
      .find((node): node is HTMLAnchorElement => node instanceof HTMLAnchorElement)
    expect(anchor?.href).toBe('blob:downloaded-image')
    expect(anchor?.download).toBe('passion-api-image-9.png')
    expect(anchor?.href).not.toBe('https://assets.example.com/generated.png')

    createElement.mockRestore()
    appendChild.mockRestore()
  })

  it('shows an immediate pending reference placeholder while the image is being prepared for editing', async () => {
    const generatedImage = {
      id: 9,
      user_id: 42,
      mode: 'generation',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '1:1',
      size: '1024x1024',
      image_url: 'https://assets.example.com/generated.png',
      storage_driver: 'local',
      storage_object_key: 'images/user-42/generated.png',
      mime_type: 'image/png',
      cost: 0.1,
      bytes: 100,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    }
    let resolveDownload!: (value: { blob: Blob; filename: string }) => void
    const downloadPromise = new Promise<{ blob: Blob; filename: string }>((resolve) => {
      resolveDownload = resolve
    })
    downloadImageFile.mockReturnValue(downloadPromise)
    list.mockResolvedValueOnce({ items: [generatedImage], total: 1, page: 1, page_size: 12, pages: 1 })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    const continueButton = wrapper.findAll('button').find((button) => button.text().includes('imageStudio.useAsReference'))
    expect(continueButton).toBeTruthy()
    await continueButton!.trigger('click')

    expect(wrapper.find('[data-testid="image-studio-reference-pending"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="image-studio-reference-pending"]').text()).toContain('common.loading')
    expect(wrapper.find('[data-testid="image-studio-reference-preview"]').exists()).toBe(false)

    resolveDownload!({
      blob: new Blob(['png-bytes'], { type: 'image/png' }),
      filename: 'passion-api-image-9.png',
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="image-studio-reference-pending"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="image-studio-reference-preview"]').attributes('src')).toBe('blob:passion-api-image-9.png')
  })

  it('offers GIF only from resolved model capabilities and submits automatic dimensions', async () => {
    vi.useFakeTimers()
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [{
      model: '绘图/loop', label: 'Loop', capabilities: ['generation', 'edit'],
      output_formats: ['png', 'jpeg', 'webp', 'gif'],
    }] }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await choice(wrapper, 'format', 'gif').setValue(true)
    expect(findChoice(wrapper, 'quality', '4K').exists()).toBe(false)
    expect(wrapper.find('.image-studio-ratio-picker').exists()).toBe(false)
    expect(wrapper.text()).toContain('imageStudio.gifHint')
    await wrapper.get('[data-testid="image-studio-prompt"]').setValue('looping lantern')
    await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
    await flushPromises()
    expect(createTask).toHaveBeenCalledWith(expect.objectContaining({ model: '绘图/loop', output_format: 'gif', aspect_ratio: 'auto' }))
    expect(createTask.mock.calls[0]?.[0].quality).toBeUndefined()
    wrapper.unmount()
  })

  it.each(['gpt-image-2.6', '绘图/loop', 'gpt-image-2.6-sunburst', 'gpt-image-2.6-flare'])('disables GIF editing for %s without explicit edit capability', async (model) => {
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [{
      model, label: model, capabilities: ['generation', 'edit'], output_formats: ['png', 'gif'],
    }] }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await choice(wrapper, 'format', 'gif').setValue(true)
    await wrapper.findAll('.image-studio-mode-switch input')[1].setValue(true)
    expect(choice(wrapper, 'format', 'gif').attributes('disabled')).toBeDefined()
    expect((choice(wrapper, 'format', 'png').element as HTMLInputElement).checked).toBe(true)
    wrapper.unmount()
  })

  describe('GIF editing', () => {
    const gifModel = {
      model: '绘图/loop', label: 'Loop', capabilities: ['generation', 'edit'],
      output_formats: ['png', 'gif'], edit_output_formats: ['png', 'gif'],
    }
    const editedImage = {
      id: 13, mode: 'edit', model: gifModel.model, prompt: 'Animate the reference',
      aspect_ratio: 'auto', size: 'auto', output_format: 'gif', mime_type: 'image/gif',
      image_url: 'https://assets.example.com/loop.gif', cost: 0.07, bytes: 100,
      source_image_count: 1, created_at: '2026-06-22T00:00:00Z', updated_at: '2026-06-22T00:00:00Z',
    }
    const mountStudio = () => mount(ImageStudioView, {
      global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } },
    })

    beforeEach(() => {
      getOptions.mockResolvedValue({ ...options, groups: [{ ...options.groups[0], models: [gifModel] }] })
      edit.mockResolvedValue(editedImage)
      apiPost.mockResolvedValue({ data: editedImage })
    })

    it.each(['gpt-image-2.6', '绘图/loop'])('keeps GIF selected after uploading real files and submits %s through multipart', async (model) => {
      getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [{ ...gifModel, model }] }] })
      const { edit: realEdit } = await vi.importActual<typeof import('@/api/images')>('@/api/images')
      edit.mockImplementationOnce(realEdit)
      const wrapper = mountStudio()
      await flushPromises()
      await choice(wrapper, 'quality', '4K').setValue(true)
      await selectRatio(wrapper, '16:9')
      await wrapper.findAll('.image-studio-mode-switch input')[1].setValue(true)
      const gifButton = choice(wrapper, 'format', 'gif')
      expect(gifButton.attributes('disabled')).toBeUndefined()
      await gifButton.setValue(true)
      await wrapper.get('[data-testid="image-studio-prompt"]').setValue('Animate the reference')
      expect(wrapper.get('[data-testid="image-studio-generate-button"]').attributes('disabled')).toBeDefined()

      const files = [
        new File(['original-png'], 'reference.png', { type: 'image/png' }),
        new File(['original-webp'], 'reference.webp', { type: 'image/webp' }),
      ]
      const input = wrapper.get('input[type="file"]')
      Object.defineProperty(input.element, 'files', { value: files, configurable: true })
      await input.trigger('change')
      expect((gifButton.element as HTMLInputElement).checked).toBe(true)
      expect(wrapper.findAll('[data-testid="image-studio-reference-preview"]')).toHaveLength(2)
      expect(findChoice(wrapper, 'quality', '4K').exists()).toBe(false)
      expect(wrapper.find('.image-studio-ratio-picker').exists()).toBe(false)
      expect(wrapper.get('[data-testid="image-studio-generate-button"]').attributes('disabled')).toBeUndefined()
      await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
      await flushPromises()

      expect(edit).toHaveBeenCalledWith({
        api_key_id: 15, group_id: 9, model, prompt: 'Animate the reference',
        aspect_ratio: 'auto', output_format: 'gif', images: files,
      })
      expect(apiPost).toHaveBeenCalledTimes(1)
      const [url, form] = apiPost.mock.calls[0]!
      expect(url).toBe('/user/images/edit')
      expect(form).toBeInstanceOf(FormData)
      expect(form.get('model')).toBe(model)
      expect(form.get('output_format')).toBe('gif')
      expect(form.get('aspect_ratio')).toBe('auto')
      expect(form.get('size')).toBe('auto')
      expect(form.has('quality')).toBe(false)
      expect(form.has('background')).toBe(false)
      expect(form.has('response_format')).toBe(false)
      expect(form.getAll('image')).toEqual(files)
      expect(form.getAll('image')[0]).toBe(files[0])
      expect(createTask).not.toHaveBeenCalled()
      expect(showError).not.toHaveBeenCalled()
      wrapper.unmount()
    })

    it('uses edit_output_formats independently of generation output_formats', async () => {
      getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [{
        ...gifModel, output_formats: ['png'],
      }] }] })
      const wrapper = mountStudio()
      await flushPromises()
      const generationGIF = findChoice(wrapper, 'format', 'gif')
      if (generationGIF.exists()) expect(generationGIF.attributes('disabled')).toBeDefined()
      await wrapper.findAll('.image-studio-mode-switch input')[1].setValue(true)
      const gifButton = findChoice(wrapper, 'format', 'gif')
      expect(gifButton.exists()).toBe(true)
      expect(gifButton.attributes('disabled')).toBeUndefined()
      await gifButton.setValue(true)
      expect((gifButton.element as HTMLInputElement).checked).toBe(true)
      await wrapper.findAll('.image-studio-mode-switch input')[0].setValue(true)
      expect((choice(wrapper, 'format', 'png').element as HTMLInputElement).checked).toBe(true)
      wrapper.unmount()
    })

    it.each([true, false])('loads a history reference with GIF edit capability=%s without dropping files', async (supportsGIFEdit) => {
      getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [{
        ...gifModel, edit_output_formats: supportsGIFEdit ? ['png', 'gif'] : undefined,
      }] }] })
      list.mockResolvedValueOnce({ items: [editedImage], total: 1, page: 1, page_size: 12, pages: 1 })
      let finishDownload!: (value: { blob: Blob; filename: string }) => void
      downloadImageFile.mockReturnValueOnce(new Promise((resolve) => { finishDownload = resolve }))
      const wrapper = mountStudio()
      await flushPromises()
      await choice(wrapper, 'format', 'gif').setValue(true)
      const useReference = wrapper.findAll('button').find((button) => button.text().includes('imageStudio.useAsReference'))!
      await useReference.trigger('click')
      expect(wrapper.find('[data-testid="image-studio-reference-pending"]').exists()).toBe(true)
      const selectedFormat = supportsGIFEdit ? 'gif' : 'png'
      expect((choice(wrapper, 'format', selectedFormat).element as HTMLInputElement).checked).toBe(true)
      finishDownload({ blob: new Blob(['GIF89a-original-frames'], { type: 'image/gif' }), filename: 'loop.gif' })
      await flushPromises()
      expect((choice(wrapper, 'format', selectedFormat).element as HTMLInputElement).checked).toBe(true)
      expect(wrapper.get('[data-testid="image-studio-reference-preview"]').attributes('src')).toBe('blob:passion-api-image-13.gif')
      await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
      await flushPromises()
      const payload = edit.mock.calls[0]![0]
      expect(payload.output_format).toBe(supportsGIFEdit ? 'gif' : undefined)
      expect(payload.quality).toBe(supportsGIFEdit ? undefined : '1K')
      expect(payload.images).toHaveLength(1)
      expect(payload.images[0]).toBeInstanceOf(File)
      expect(payload.images[0]).toMatchObject({ name: 'passion-api-image-13.gif', type: 'image/gif', size: 22 })
      wrapper.unmount()
    })

    it('falls back to PNG when switching to a model without GIF edit capability', async () => {
      getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [gifModel, {
        ...gifModel, model: 'gpt-image-2.6-flare', label: 'Flare', edit_output_formats: ['png'],
      }] }] })
      const wrapper = mountStudio()
      await flushPromises()
      await wrapper.findAll('.image-studio-mode-switch input')[1].setValue(true)
      await choice(wrapper, 'format', 'gif').setValue(true)
      expect((choice(wrapper, 'format', 'gif').element as HTMLInputElement).checked).toBe(true)
      await wrapper.get('[data-testid="image-studio-model-select"]').trigger('click')
      await wrapper.findAll('.image-studio-foundation-row .p-field:last-child .p-combobox [role="option"]')[1].trigger('click')
      expect((choice(wrapper, 'format', 'png').element as HTMLInputElement).checked).toBe(true)
      expect(choice(wrapper, 'format', 'gif').attributes('disabled')).toBeDefined()
      wrapper.unmount()
    })

    it('resets a transparent background to auto and rejects transparency for GIF editing', async () => {
      const wrapper = mountStudio()
      await flushPromises()
      await wrapper.findAll('.image-studio-mode-switch input')[1].setValue(true)
      // Background controls are intentionally hidden; exercise the preserved state guard.
      const state = wrapper.vm as unknown as {
        outputBackground: string
        chooseOutputBackground: (value: string) => void
        isOutputBackgroundDisabled: (value: string) => boolean
      }
      state.chooseOutputBackground('transparent')
      await nextTick()
      expect(state.outputBackground).toBe('transparent')
      await choice(wrapper, 'format', 'gif').setValue(true)
      expect((choice(wrapper, 'format', 'gif').element as HTMLInputElement).checked).toBe(true)
      expect(state.outputBackground).toBe('auto')
      expect(state.isOutputBackgroundDisabled('transparent')).toBe(true)
      state.chooseOutputBackground('transparent')
      expect(state.outputBackground).toBe('auto')
      wrapper.unmount()
    })

    it.each([undefined, '4K'])('serializes GIF multipart without static quality=%s and forces automatic dimensions', async (quality) => {
      const { edit: realEdit } = await vi.importActual<typeof import('@/api/images')>('@/api/images')
      const file = new File(['reference-bytes'], 'reference.png', { type: 'image/png' })
      await realEdit({ model: gifModel.model, prompt: 'Animate', aspect_ratio: '16:9', quality, output_format: 'gif', images: [file] })
      const form = apiPost.mock.calls[0]![1] as FormData
      expect(form.get('aspect_ratio')).toBe('auto')
      expect(form.get('size')).toBe('auto')
      expect(form.has('quality')).toBe(false)
      expect(form.getAll('image')).toEqual([file])
    })

    it('preserves static edit multipart quality, aspect ratio and reference files', async () => {
      const { edit: realEdit } = await vi.importActual<typeof import('@/api/images')>('@/api/images')
      const file = new File(['reference-bytes'], 'reference.png', { type: 'image/png' })
      await realEdit({ model: gifModel.model, prompt: 'Edit', aspect_ratio: '16:9', quality: '4K', output_format: 'webp', images: [file] })
      const form = apiPost.mock.calls[0]![1] as FormData
      expect(form.get('aspect_ratio')).toBe('16:9')
      expect(form.get('quality')).toBe('4K')
      expect(form.get('output_format')).toBe('webp')
      expect(form.has('size')).toBe(false)
      expect(form.getAll('image')).toEqual([file])
    })
  })

  it('does not infer GIF capability from an unverified GPT image name', async () => {
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [{
      model: 'gpt-image-2.6-sunburst', label: 'Unverified alias', capabilities: ['generation', 'edit'],
    }] }] })
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect(findChoice(wrapper, 'format', 'gif').exists()).toBe(false)
    wrapper.unmount()
  })

  it('restores a GIF task, previews animation directly and downloads the original GIF blob', async () => {
    vi.useFakeTimers()
    getOptions.mockResolvedValueOnce({ ...options, groups: [{ ...options.groups[0], models: [{
      model: '绘图/loop', label: 'Loop', capabilities: ['generation', 'edit'], output_formats: ['png', 'gif'],
    }] }] })
    const task = { id: 31, mode: 'generation', status: 'running', api_key_id: 15, group_id: 9,
      model: '绘图/loop', prompt: 'loop', aspect_ratio: 'auto', size: 'auto', output_format: 'gif',
      estimated_cost: 0, source_image_count: 0, created_at: '2026-06-22T00:00:00Z', updated_at: '2026-06-22T00:00:00Z' }
    listTasks.mockResolvedValueOnce({ items: [task], total: 1, page: 1, page_size: 5, pages: 1 })
    getTask.mockResolvedValueOnce({ ...task, status: 'succeeded', image: {
      ...task, id: 13, image_url: 'https://assets.example.com/loop.gif', mime_type: 'image/gif',
      storage_object_key: 'loop.gif', size: '32x16', cost: 0.07, bytes: 100,
    } })
    const blob = new Blob(['GIF89a-original-frames'], { type: 'image/gif' })
    downloadImageFile.mockResolvedValueOnce({ blob, filename: 'passion-api-image-13.gif' })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const append = vi.spyOn(document.body, 'appendChild')
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect((choice(wrapper, 'format', 'gif').element as HTMLInputElement).checked).toBe(true)
    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()
    expect(wrapper.find('img[src="https://assets.example.com/loop.gif"]').exists()).toBe(true)
    await wrapper.get('.image-studio-current-actions button:nth-child(2)').trigger('click')
    await flushPromises()
    expect(downloadImageFile).toHaveBeenCalledWith(13)
    expect(URL.createObjectURL).toHaveBeenCalledWith(blob)
    const anchor = append.mock.calls.map(([node]) => node).find((node): node is HTMLAnchorElement => node instanceof HTMLAnchorElement)
    expect(anchor?.download).toBe('passion-api-image-13.gif')
    expect(click).toHaveBeenCalled()
    wrapper.unmount()
    append.mockRestore()
    click.mockRestore()
  })

  it('hides background options and sends output format with each generated image request', async () => {
    vi.useFakeTimers()
    getOptions.mockResolvedValueOnce({
      ...options,
      groups: [
        {
          ...options.groups[0],
          models: [
            {
              model: 'gpt-image-1',
              label: 'gpt-image-1',
              capabilities: ['generation', 'edit'],
            },
          ],
        },
      ],
    })
    createTask
      .mockResolvedValueOnce({
        id: 31,
        mode: 'generation',
        status: 'queued',
        model: 'gpt-image-1',
        prompt: 'batch neon gateway',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
      .mockResolvedValueOnce({
        id: 32,
        mode: 'generation',
        status: 'queued',
        model: 'gpt-image-1',
        prompt: 'batch neon gateway',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
    getTask
      .mockResolvedValueOnce({
        id: 31,
        mode: 'generation',
        status: 'succeeded',
        model: 'gpt-image-1',
        prompt: 'batch neon gateway',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        image: {
          id: 31,
          mode: 'generation',
          model: 'gpt-image-1',
          prompt: 'batch neon gateway',
          aspect_ratio: '16:9',
          size: '2048x1152',
          image_url: 'https://assets.example.com/batch-1.webp',
          cost: 0.07,
          bytes: 100,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:00Z',
          updated_at: '2026-06-22T00:00:00Z',
        },
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
      .mockResolvedValueOnce({
        id: 32,
        mode: 'generation',
        status: 'succeeded',
        model: 'gpt-image-1',
        prompt: 'batch neon gateway',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        image: {
          id: 32,
          mode: 'generation',
          model: 'gpt-image-1',
          prompt: 'batch neon gateway',
          aspect_ratio: '16:9',
          size: '2048x1152',
          image_url: 'https://assets.example.com/batch-2.webp',
          cost: 0.07,
          bytes: 100,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:00Z',
          updated_at: '2026-06-22T00:00:00Z',
        },
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    await choice(wrapper, 'quality', '2K').setValue(true)
    await selectRatio(wrapper, '16:9')
    await choice(wrapper, 'count', '2').setValue(true)
    await choice(wrapper, 'format', 'webp').setValue(true)
    expect(wrapper.find('[data-testid="image-studio-output-background-auto"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="image-studio-output-background-opaque"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="image-studio-output-background-transparent"]').exists()).toBe(false)
    await wrapper.get('[data-testid="image-studio-prompt"]').setValue('batch neon gateway')
    await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
    await vi.advanceTimersByTimeAsync(2600)
    await flushPromises()

    expect(createTask).toHaveBeenCalledTimes(2)
    expect(createTask).toHaveBeenNthCalledWith(1, {
      mode: 'generation',
      api_key_id: 15,
      group_id: 9,
      model: 'gpt-image-1',
      prompt: 'batch neon gateway',
      aspect_ratio: '16:9',
      quality: '2K',
      output_format: 'webp',
    })
    expect(createTask).toHaveBeenNthCalledWith(2, {
      mode: 'generation',
      api_key_id: 15,
      group_id: 9,
      model: 'gpt-image-1',
      prompt: 'batch neon gateway',
      aspect_ratio: '16:9',
      quality: '2K',
      output_format: 'webp',
    })
    expect(wrapper.find('img[src="https://assets.example.com/batch-1.webp"]').exists()).toBe(true)
    expect(wrapper.find('img[src="https://assets.example.com/batch-2.webp"]').exists()).toBe(true)
  })

  it('shows all images from a four-image generation batch in the main result canvas', async () => {
    vi.useFakeTimers()
    const batchImages = [1, 2, 3, 4].map((item) => ({
      id: 40 + item,
      mode: 'generation',
      model: 'gpt-image-1',
      prompt: 'four blue portals',
      aspect_ratio: '16:9',
      size: '2048x1152',
      image_url: `https://assets.example.com/four-${item}.png`,
      cost: 0.07,
      bytes: 100,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    }))
    createTask
      .mockResolvedValueOnce({
        id: 41,
        mode: 'generation',
        status: 'queued',
        model: 'gpt-image-1',
        prompt: 'four blue portals',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
      .mockResolvedValueOnce({
        id: 42,
        mode: 'generation',
        status: 'queued',
        model: 'gpt-image-1',
        prompt: 'four blue portals',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
      .mockResolvedValueOnce({
        id: 43,
        mode: 'generation',
        status: 'queued',
        model: 'gpt-image-1',
        prompt: 'four blue portals',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
      .mockResolvedValueOnce({
        id: 44,
        mode: 'generation',
        status: 'queued',
        model: 'gpt-image-1',
        prompt: 'four blue portals',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
    getTask
      .mockResolvedValueOnce({
        id: 41,
        mode: 'generation',
        status: 'succeeded',
        model: 'gpt-image-1',
        prompt: 'four blue portals',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        image: batchImages[0],
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
      .mockResolvedValueOnce({
        id: 42,
        mode: 'generation',
        status: 'succeeded',
        model: 'gpt-image-1',
        prompt: 'four blue portals',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        image: batchImages[1],
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
      .mockResolvedValueOnce({
        id: 43,
        mode: 'generation',
        status: 'succeeded',
        model: 'gpt-image-1',
        prompt: 'four blue portals',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        image: batchImages[2],
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
      .mockResolvedValueOnce({
        id: 44,
        mode: 'generation',
        status: 'succeeded',
        model: 'gpt-image-1',
        prompt: 'four blue portals',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        image: batchImages[3],
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    await choice(wrapper, 'quality', '2K').setValue(true)
    await selectRatio(wrapper, '16:9')
    await choice(wrapper, 'count', '4').setValue(true)
    await wrapper.get('[data-testid="image-studio-prompt"]').setValue('four blue portals')
    await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
    await vi.advanceTimersByTimeAsync(2600)
    await flushPromises()

    const resultGrid = wrapper.get('[data-testid="image-studio-current-result-grid"]')
    expect(createTask).toHaveBeenCalledTimes(4)
    expect(resultGrid.findAll('img')).toHaveLength(4)
    for (const image of batchImages) {
      expect(resultGrid.find(`img[src="${image.image_url}"]`).exists()).toBe(true)
    }
    expect(resultGrid.text()).toContain('imageStudio.batchSummaryComplete')
  })

  it('keeps a toast when a multi-image batch partially succeeds', async () => {
    vi.useFakeTimers()
    createTask.mockRejectedValueOnce(new Error('one image failed'))
    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()
    await choice(wrapper, 'count', '2').setValue(true)
    await wrapper.get('[data-testid="image-studio-prompt"]').setValue('two blue gateways')
    await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
    await vi.advanceTimersByTimeAsync(2600)
    await flushPromises()

    expect(wrapper.find('[data-testid="image-studio-failure-panel"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="image-studio-current-preview"]').find('img').exists()).toBe(true)
    expect(showError).toHaveBeenCalledOnce()
    wrapper.unmount()
  })

  it('preserves generated image aspect ratio in the current result batch', () => {
    const batchImageRule = cssRulesFor('.image-studio-result-tile-preview img')[0] ?? ''
    const batchTileRule = cssRulesFor('.image-studio-result-tile-preview')[0] ?? ''

    expect(batchImageRule).toMatch(/object-fit:\s*contain/)
    expect(batchImageRule).not.toMatch(/object-fit:\s*cover/)
    expect(batchTileRule).toMatch(/background:/)
  })

  it('does not expose background controls when jpeg output is selected', async () => {
    getOptions.mockResolvedValueOnce({
      ...options,
      groups: [
        {
          ...options.groups[0],
          models: [
            {
              model: 'gpt-image-1',
              label: 'gpt-image-1',
              capabilities: ['generation', 'edit'],
            },
          ],
        },
      ],
    })
    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    await choice(wrapper, 'format', 'jpeg').setValue(true)

    expect(wrapper.find('[data-testid="image-studio-output-background-auto"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="image-studio-output-background-transparent"]').exists()).toBe(false)
  })

  it('does not expose background controls for gpt-image-2', async () => {
    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.find('[data-testid="image-studio-output-background-auto"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="image-studio-output-background-transparent"]').exists()).toBe(false)
  })

  it.each([
    ['IMAGE_PROVIDER_UNAVAILABLE', 'imageStudio.failureProviderUnavailable'],
    ['IMAGE_PROVIDER_RATE_LIMITED', 'imageStudio.failureProviderRateLimited'],
    ['IMAGE_STUDIO_NO_AVAILABLE_ACCOUNTS', 'imageStudio.failureNoAvailableAccounts'],
    ['IMAGE_PROVIDER_REJECTED', 'imageStudio.failureProviderRejected'],
    ['IMAGE_PROVIDER_REQUEST_TOO_LARGE', 'imageStudio.failureRequestTooLarge'],
  ])('shows an actionable message for %s', async (reason, translation) => {
    vi.useFakeTimers()
    getTask.mockResolvedValueOnce({
      id: 22,
      mode: 'generation',
      status: 'failed',
      model: 'gpt-image-2',
      error_reason: reason,
      error_message: 'provider failure',
    })
    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })
    await flushPromises()
    await wrapper.get('[data-testid="image-studio-prompt"]').setValue('a blue square')
    await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()

    expect(wrapper.get('[data-testid="image-studio-failure-panel"]').text()).toContain(translation)
    expect(showError).not.toHaveBeenCalled()
    expect(createTask).toHaveBeenCalledTimes(1)
  })

  it('shows an inline recovery panel and retries failed generation at 1K', async () => {
    vi.useFakeTimers()
    getTask.mockResolvedValueOnce({
      id: 22,
      mode: 'generation',
      status: 'failed',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '16:9',
      quality: '4K',
      size: '3840x2160',
      estimated_cost: 0.16,
      source_image_count: 0,
      error_reason: 'IMAGE_PROVIDER_TIMEOUT_OR_DISCONNECT',
      error_message: 'image provider timed out or disconnected before returning an image; this request was not charged',
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    })
    createTask.mockResolvedValueOnce({
      id: 23,
      mode: 'generation',
      status: 'queued',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '16:9',
      quality: '1K',
      size: '1024x576',
      estimated_cost: 0.03,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    })
    getTask.mockResolvedValueOnce({
      id: 23,
      mode: 'generation',
      status: 'succeeded',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '16:9',
      quality: '1K',
      size: '1024x576',
      estimated_cost: 0.03,
      source_image_count: 0,
      image: {
        id: 11,
        user_id: 42,
        mode: 'generation',
        model: 'gpt-image-2',
        prompt: 'blue gateway',
        aspect_ratio: '16:9',
        size: '1024x576',
        image_url: 'https://assets.example.com/retry.png',
        storage_driver: 'local',
        storage_object_key: 'images/user-42/retry.png',
        mime_type: 'image/png',
        cost: 0.03,
        bytes: 100,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      },
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    await choice(wrapper, 'quality', '4K').setValue(true)
    await selectRatio(wrapper, '16:9')
    await wrapper.get('[data-testid="image-studio-prompt"]').setValue('blue gateway')
    await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()

    expect(wrapper.get('[data-testid="image-studio-failure-panel"]').text()).toContain('imageStudio.failureTitle')
    expect(wrapper.text()).toContain('imageStudio.failureNotCharged')
    expect(wrapper.find('[data-testid="image-studio-retry-button"]').exists()).toBe(true)

    await wrapper.get('[data-testid="image-studio-retry-1k-button"]').trigger('click')
    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()

    expect(createTask).toHaveBeenLastCalledWith({
      mode: 'generation',
      api_key_id: 15,
      group_id: 9,
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '16:9',
      quality: '1K',
    })
    expect(wrapper.find('img[src="https://assets.example.com/retry.png"]').exists()).toBe(true)
  })

  it('resumes the latest unfinished generation task after a page reload', async () => {
    vi.useFakeTimers()
    listTasks.mockResolvedValueOnce({
      items: [
        {
          id: 31,
          mode: 'generation',
          status: 'running',
          api_key_id: 15,
          group_id: 9,
          model: 'gpt-image-2',
          prompt: 'restored neon station',
          aspect_ratio: '16:9',
          quality: '2K',
          size: '2048x1152',
          estimated_cost: 0.07,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:00Z',
          updated_at: '2026-06-22T00:00:00Z',
        },
      ],
      total: 1,
      page: 1,
      page_size: 5,
      pages: 1,
    })
    getTask.mockResolvedValueOnce({
      id: 31,
      mode: 'generation',
      status: 'succeeded',
      model: 'gpt-image-2',
      prompt: 'restored neon station',
      aspect_ratio: '16:9',
      quality: '2K',
      size: '2048x1152',
      estimated_cost: 0.07,
      source_image_count: 0,
      image: {
        id: 13,
        mode: 'generation',
        model: 'gpt-image-2',
        prompt: 'restored neon station',
        aspect_ratio: '16:9',
        size: '2048x1152',
        image_url: 'https://assets.example.com/restored.png',
        cost: 0.07,
        bytes: 100,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      },
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(listTasks).toHaveBeenCalledWith({ page: 1, page_size: 5 })
    expect(wrapper.text()).toContain('imageStudio.taskRunningHint')

    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()

    expect(getTask).toHaveBeenCalledWith(31)
    expect(wrapper.find('img[src="https://assets.example.com/restored.png"]').exists()).toBe(true)
    expect(refreshUser).toHaveBeenCalled()
  })

  it('restores an active generation task from session storage after returning to the page', async () => {
    vi.useFakeTimers()
    window.sessionStorage.setItem('image-studio-active-generation-task-id', '22')
    getTask
      .mockResolvedValueOnce({
        id: 22,
        mode: 'generation',
        status: 'running',
        model: 'gpt-image-2',
        prompt: 'blue gateway',
        aspect_ratio: '16:9',
        quality: '4K',
        size: '3840x2160',
        estimated_cost: 0.16,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })
      .mockResolvedValueOnce({
        id: 22,
        mode: 'generation',
        status: 'succeeded',
        model: 'gpt-image-2',
        prompt: 'blue gateway',
        aspect_ratio: '16:9',
        quality: '4K',
        size: '3840x2160',
        estimated_cost: 0.16,
        source_image_count: 0,
        image: {
          id: 14,
          mode: 'generation',
          model: 'gpt-image-2',
          prompt: 'blue gateway',
          aspect_ratio: '16:9',
          size: '3840x2160',
          image_url: 'https://assets.example.com/resumed-session.png',
          cost: 0.16,
          bytes: 100,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:00Z',
          updated_at: '2026-06-22T00:00:00Z',
        },
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(getTask).toHaveBeenCalledWith(22)
    expect(wrapper.find('[data-testid="image-studio-generating-overlay"]').exists()).toBe(true)

    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()

    expect(wrapper.find('img[src="https://assets.example.com/resumed-session.png"]').exists()).toBe(true)
    expect(refreshUser).toHaveBeenCalled()
  })

  it('resumes every unfinished generation task after a page reload', async () => {
    vi.useFakeTimers()
    listTasks.mockResolvedValueOnce({
      items: [
        {
          id: 42,
          mode: 'generation',
          status: 'running',
          api_key_id: 15,
          group_id: 9,
          model: 'gpt-image-2',
          prompt: 'restored batch station',
          aspect_ratio: '16:9',
          quality: '2K',
          size: '2048x1152',
          estimated_cost: 0.07,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:01Z',
          updated_at: '2026-06-22T00:00:01Z',
        },
        {
          id: 41,
          mode: 'generation',
          status: 'queued',
          api_key_id: 15,
          group_id: 9,
          model: 'gpt-image-2',
          prompt: 'restored batch station',
          aspect_ratio: '16:9',
          quality: '2K',
          size: '2048x1152',
          estimated_cost: 0.07,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:00Z',
          updated_at: '2026-06-22T00:00:00Z',
        },
      ],
      total: 2,
      page: 1,
      page_size: 5,
      pages: 1,
    })
    getTask
      .mockResolvedValueOnce({
        id: 42,
        mode: 'generation',
        status: 'succeeded',
        model: 'gpt-image-2',
        prompt: 'restored batch station',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        image: {
          id: 42,
          mode: 'generation',
          model: 'gpt-image-2',
          prompt: 'restored batch station',
          aspect_ratio: '16:9',
          size: '2048x1152',
          image_url: 'https://assets.example.com/restored-batch-2.png',
          cost: 0.07,
          bytes: 100,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:01Z',
          updated_at: '2026-06-22T00:00:01Z',
        },
        created_at: '2026-06-22T00:00:01Z',
        updated_at: '2026-06-22T00:00:01Z',
      })
      .mockResolvedValueOnce({
        id: 41,
        mode: 'generation',
        status: 'succeeded',
        model: 'gpt-image-2',
        prompt: 'restored batch station',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        image: {
          id: 41,
          mode: 'generation',
          model: 'gpt-image-2',
          prompt: 'restored batch station',
          aspect_ratio: '16:9',
          size: '2048x1152',
          image_url: 'https://assets.example.com/restored-batch-1.png',
          cost: 0.07,
          bytes: 100,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:00Z',
          updated_at: '2026-06-22T00:00:00Z',
        },
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:00Z',
      })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.text()).toContain('imageStudio.taskBatchRunningHint')

    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()

    expect(getTask).toHaveBeenCalledWith(42)
    expect(getTask).toHaveBeenCalledWith(41)
    const resultGrid = wrapper.get('[data-testid="image-studio-current-result-grid"]')
    expect(resultGrid.find('img[src="https://assets.example.com/restored-batch-2.png"]').exists()).toBe(true)
    expect(resultGrid.find('img[src="https://assets.example.com/restored-batch-1.png"]').exists()).toBe(true)
    expect(resultGrid.text()).toContain('imageStudio.batchSummaryComplete')
  })

  it('shows recovered batch images on the canvas as soon as one task finishes', async () => {
    vi.useFakeTimers()
    listTasks.mockResolvedValueOnce({
      items: [
        {
          id: 52,
          mode: 'generation',
          status: 'running',
          api_key_id: 15,
          group_id: 9,
          model: 'gpt-image-2',
          prompt: 'partial restored batch',
          aspect_ratio: '16:9',
          quality: '2K',
          size: '2048x1152',
          estimated_cost: 0.07,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:01Z',
          updated_at: '2026-06-22T00:00:01Z',
        },
        {
          id: 51,
          mode: 'generation',
          status: 'running',
          api_key_id: 15,
          group_id: 9,
          model: 'gpt-image-2',
          prompt: 'partial restored batch',
          aspect_ratio: '16:9',
          quality: '2K',
          size: '2048x1152',
          estimated_cost: 0.07,
          source_image_count: 0,
          created_at: '2026-06-22T00:00:00Z',
          updated_at: '2026-06-22T00:00:00Z',
        },
      ],
      total: 2,
      page: 1,
      page_size: 5,
      pages: 1,
    })
    getTask.mockImplementation(async (taskID: number) => {
      if (taskID === 52) {
        return {
          id: 52,
          mode: 'generation',
          status: 'succeeded',
          model: 'gpt-image-2',
          prompt: 'partial restored batch',
          aspect_ratio: '16:9',
          quality: '2K',
          size: '2048x1152',
          estimated_cost: 0.07,
          source_image_count: 0,
          image: {
            id: 52,
            mode: 'generation',
            model: 'gpt-image-2',
            prompt: 'partial restored batch',
            aspect_ratio: '16:9',
            size: '2048x1152',
            image_url: 'https://assets.example.com/restored-partial.png',
            cost: 0.07,
            bytes: 100,
            source_image_count: 0,
            created_at: '2026-06-22T00:00:01Z',
            updated_at: '2026-06-22T00:00:01Z',
          },
          created_at: '2026-06-22T00:00:01Z',
          updated_at: '2026-06-22T00:00:01Z',
        }
      }
      return {
        id: 51,
        mode: 'generation',
        status: 'running',
        model: 'gpt-image-2',
        prompt: 'partial restored batch',
        aspect_ratio: '16:9',
        quality: '2K',
        size: '2048x1152',
        estimated_cost: 0.07,
        source_image_count: 0,
        created_at: '2026-06-22T00:00:00Z',
        updated_at: '2026-06-22T00:00:02Z',
      }
    })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()
    await vi.advanceTimersByTimeAsync(1300)
    await flushPromises()

    const frame = wrapper.get('.image-studio-preview-frame')
    expect(frame.find('img[src="https://assets.example.com/restored-partial.png"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="image-studio-generating-overlay"]').exists()).toBe(true)
  })

  it('uses public controls and separates the parameters, canvas and history', async () => {
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect(wrapper.findAll('.p-combobox')).toHaveLength(2)
    expect(wrapper.find('.image-studio-mode-switch[role="radiogroup"]').exists()).toBe(true)
    expect(wrapper.find('.image-studio-workbench > .image-studio-gallery-rail').exists()).toBe(true)
    expect(wrapper.find('.image-studio-canvas-stage .image-studio-gallery-rail').exists()).toBe(false)
    expect(wrapper.get('[data-testid="image-studio-gallery-retention"]').text()).toContain('imageStudio.galleryRetentionDays')
    expect(wrapper.find('.image-studio-workspace > .image-studio-action-bar').exists()).toBe(true)
    expect(vueSource()).not.toContain('image-studio-surfaces.css')
    expect(vueSource()).not.toContain('image-studio-mobile.css')
    expect(vueSource()).not.toContain('linear-gradient(')
  })

  it('uses content-width breakpoints and contained images', () => {
    expect(vueSource()).toContain('@container image-studio-workspace (min-width: 1120px)')
    expect(vueSource()).toContain('@container image-studio-workspace (max-width: 760px)')
    expect(cssRulesFor('.image-studio-result-tile-preview img')[0]).toMatch(/object-fit:\s*contain/)
    expect(cssRulesFor('.image-studio-image-thumb img')[0]).toMatch(/object-fit:\s*contain/)
    expect(cssRulesFor('.image-studio-result-index')[0]).toContain('var(--p-color-surface)')
    expect(cssRulesFor('.image-studio-action-bar')[0]).not.toMatch(/position:\s*(sticky|fixed)/)
  })

  it('keeps history available when refresh fails and offers an inline retry', async () => {
    list.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mount(ImageStudioView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect(wrapper.get('.image-studio-gallery [role="alert"]').text()).toContain('offline')
    await wrapper.get('.image-studio-gallery [role="alert"] button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.image-studio-gallery [role="alert"]').exists()).toBe(false)
  })

  it('attaches the current generated image when continuing edit mode', async () => {
    const generatedImage = {
      id: 9,
      user_id: 42,
      mode: 'generation',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '1:1',
      size: '1024x1024',
      image_url: '/api/v1/user/images/files/images/user-42/2026/06/generated.png',
      storage_driver: 'local',
      storage_object_key: 'images/user-42/2026/06/generated.png',
      mime_type: 'image/png',
      cost: 0.1,
      bytes: 100,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    }
    const downloadMock = vi.fn().mockResolvedValue({
      blob: new Blob(['png-bytes'], { type: 'image/png' }),
      filename: 'passion-api-image-9.png',
    })
    downloadImageFile.mockImplementation(downloadMock)
    list.mockResolvedValueOnce({ items: [generatedImage], total: 1, page: 1, page_size: 12, pages: 1 })
    edit.mockResolvedValue({ ...generatedImage, id: 10, mode: 'edit', source_image_count: 1 })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    const continueButton = wrapper.findAll('button').find((button) => button.text().includes('imageStudio.useAsReference'))
    expect(continueButton).toBeTruthy()
    await continueButton!.trigger('click')
    await flushPromises()

    expect(downloadMock).toHaveBeenCalledWith(9)
    expect(wrapper.get('.image-studio-reference-item').text()).toContain('passion-api-image-9.png')
    const referencePreview = wrapper.get('[data-testid="image-studio-reference-preview"]')
    expect(referencePreview.attributes('src')).toBe('blob:passion-api-image-9.png')
    expect(wrapper.get('.image-studio-reference-item').text()).toContain('9 Bytes')

    await wrapper.get('[data-testid="image-studio-submit"]').trigger('submit')
    await flushPromises()

    expect(edit).toHaveBeenCalledWith(
      expect.objectContaining({
        api_key_id: 15,
        group_id: 9,
        model: 'gpt-image-2',
        prompt: 'blue gateway',
        aspect_ratio: '1:1',
        quality: '1K',
        images: [expect.objectContaining({ name: 'passion-api-image-9.png', type: 'image/png' })],
      }),
    )
  })

  it('keeps reference images compact and fully visible', () => {
    expect(cssRulesFor('.image-studio-reference-thumb')[0]).toMatch(/object-fit:\s*contain/)
    expect(cssRulesFor('.image-studio-reference-item > span')[0]).toContain('min-width: 0')
  })

  it('opens an image preview dialog from the latest result and closes it with escape', async () => {
    const generatedImage = {
      id: 9,
      user_id: 42,
      mode: 'generation',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '16:9',
      size: '1536x864',
      image_url: 'https://assets.example.com/generated.png',
      storage_driver: 'r2',
      storage_object_key: 'images/user-42/2026/06/generated.png',
      mime_type: 'image/png',
      cost: 0.16,
      bytes: 100,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    }
    list.mockResolvedValueOnce({ items: [generatedImage], total: 1, page: 1, page_size: 12, pages: 1 })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    await wrapper.get('[data-testid="image-studio-current-preview"]').trigger('click')
    await flushPromises()

    const dialog = wrapper.get('[data-testid="image-studio-image-preview-dialog"]')
    expect(dialog.element.tagName).toBe('DIALOG')
    expect(dialog.text()).toContain('gpt-image-2')
    expect(dialog.text()).toContain('16:9')
    expect(dialog.find('img').attributes('src')).toBe(generatedImage.image_url)
    expect(wrapper.find('[data-testid="image-studio-preview-copy"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="image-studio-preview-download"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="image-studio-preview-reference"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="image-studio-preview-delete"]').exists()).toBe(true)
    expect(wrapper.find('.image-studio-gallery-rail .image-studio-image-card-actions').exists()).toBe(true)
    expect(wrapper.findAll('.image-studio-gallery-rail .image-studio-image-card-actions button')).toHaveLength(3)

    await dialog.trigger('cancel')
    await flushPromises()

    expect(wrapper.find('[data-testid="image-studio-image-preview-dialog"]').exists()).toBe(false)
  })

  it('switches between images in the active generation batch from the preview dialog', async () => {
    const batchImages = [1, 2].map((id) => ({
      id,
      user_id: 42,
      mode: 'generation',
      model: 'gpt-image-2',
      prompt: 'batch preview',
      aspect_ratio: '1:1',
      size: '1024x1024',
      image_url: `https://assets.example.com/batch-${id}.png`,
      storage_driver: 'local',
      storage_object_key: `images/batch-${id}.png`,
      mime_type: 'image/png',
      cost: 0.1,
      bytes: 100,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    }))
    list.mockResolvedValueOnce({ items: batchImages, total: 2, page: 1, page_size: 12, pages: 1 })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()
    const vm = wrapper.vm as any
    vm.currentResultImages = batchImages
    vm.currentImage = batchImages[0]
    await flushPromises()

    await wrapper.findAll('.image-studio-result-tile-preview')[0].trigger('click')
    expect(wrapper.get('[data-testid="image-studio-preview-position"]').text()).toBe('1 / 2')
    expect(wrapper.get('.image-studio-preview-canvas img').attributes('src')).toBe(batchImages[0].image_url)
    expect(wrapper.get('[data-testid="image-studio-preview-previous"]').attributes('disabled')).toBeDefined()

    await wrapper.get('[data-testid="image-studio-preview-next"]').trigger('click')
    expect(wrapper.get('[data-testid="image-studio-preview-position"]').text()).toBe('2 / 2')
    expect(wrapper.get('.image-studio-preview-canvas img').attributes('src')).toBe(batchImages[1].image_url)
    expect(wrapper.get('[data-testid="image-studio-preview-next"]').attributes('disabled')).toBeDefined()

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft' }))
    await flushPromises()
    expect(wrapper.get('[data-testid="image-studio-preview-position"]').text()).toBe('1 / 2')
  })

  it('switches between history images and keeps navigation visible for a single image', async () => {
    const historyImages = [1, 2, 3].map((id) => ({
      id,
      user_id: 42,
      mode: 'generation',
      model: 'gpt-image-2',
      prompt: `history ${id}`,
      aspect_ratio: '1:1',
      size: '1024x1024',
      image_url: `https://assets.example.com/history-${id}.png`,
      storage_driver: 'local',
      storage_object_key: `images/history-${id}.png`,
      mime_type: 'image/png',
      cost: 0.1,
      bytes: 100,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    }))
    list.mockResolvedValueOnce({ items: historyImages, total: 3, page: 1, page_size: 12, pages: 1 })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()
    await wrapper.findAll('.image-studio-image-thumb')[0].trigger('click')

    expect(wrapper.get('[data-testid="image-studio-preview-position"]').text()).toBe('1 / 3')
    await wrapper.get('[data-testid="image-studio-preview-next"]').trigger('click')
    expect(wrapper.get('[data-testid="image-studio-preview-position"]').text()).toBe('2 / 3')
    expect(wrapper.get('.image-studio-preview-canvas img').attributes('src')).toBe(historyImages[1].image_url)

    await wrapper.get('[data-testid="image-studio-preview-previous"]').trigger('click')
    expect(wrapper.get('[data-testid="image-studio-preview-position"]').text()).toBe('1 / 3')

    const historyVm = wrapper.vm as any
    historyVm.images = [historyImages[0]]
    await flushPromises()
    expect(wrapper.find('[data-testid="image-studio-preview-previous"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="image-studio-preview-next"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="image-studio-preview-previous"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="image-studio-preview-next"]').attributes('disabled')).toBeDefined()
  })

  it('keeps preview prompts collapsed and bounds expanded text separately from actions', () => {
    expect(vueSource()).toContain('<details class="image-studio-preview-details">')
    expect(cssRulesFor('.image-studio-preview-details p')[0]).toContain('max-height: 160px')
    expect(cssRulesFor('.image-studio-preview-details p')[0]).toContain('overflow: auto')
    expect(vueSource()).toContain('<template #footer>')
  })

  it('uses a themed confirmation dialog before deleting a generated image', async () => {
    const generatedImage = {
      id: 9,
      user_id: 42,
      mode: 'generation',
      model: 'gpt-image-2',
      prompt: 'blue gateway',
      aspect_ratio: '16:9',
      size: '1536x864',
      image_url: 'https://assets.example.com/generated.png',
      storage_driver: 'r2',
      storage_object_key: 'images/user-42/2026/06/generated.png',
      mime_type: 'image/png',
      cost: 0.16,
      bytes: 100,
      source_image_count: 0,
      created_at: '2026-06-22T00:00:00Z',
      updated_at: '2026-06-22T00:00:00Z',
    }
    list.mockResolvedValueOnce({ items: [generatedImage], total: 1, page: 1, page_size: 12, pages: 1 })
    deleteImage.mockResolvedValue(undefined)

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    await wrapper.get('.image-studio-gallery-rail .image-studio-image-thumb').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="image-studio-preview-delete"]').trigger('click')
    await flushPromises()

    expect(deleteImage).not.toHaveBeenCalled()
    const dialog = wrapper.get('[data-testid="image-studio-delete-dialog"]')
    expect(dialog.element.tagName).toBe('DIALOG')
    expect(dialog.text()).toContain('imageStudio.deleteTitle')
    expect(dialog.text()).toContain('blue gateway')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab' }))
    await nextTick()
    expect(wrapper.find('[data-testid="image-studio-delete-dialog"]').exists()).toBe(true)

    await wrapper.get('[data-testid="image-studio-delete-confirm"]').trigger('click')
    await flushPromises()

    expect(deleteImage).toHaveBeenCalledWith(9)
    expect(wrapper.find('[data-testid="image-studio-delete-dialog"]').exists()).toBe(false)
  })

  it('shows a disabled state when image studio is off', async () => {
    getConfig.mockResolvedValueOnce({ ...config, enabled: false })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.text()).toContain('imageStudio.disabledTitle')
    expect(wrapper.get('[data-testid="image-studio-generate-button"]').attributes('disabled')).toBeDefined()
  })

  it('keeps the unavailable-group notice in normal flow above the prompt', async () => {
    getOptions.mockResolvedValueOnce({ ...options, groups: [] })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    const commandSurface = wrapper.get('.image-studio-command-surface')
    const unavailableNotice = wrapper.get('.image-studio-disabled')
    const promptSection = wrapper.get('.image-studio-prompt-section')

    expect(commandSurface.element.contains(unavailableNotice.element)).toBe(true)
    expect(unavailableNotice.element.compareDocumentPosition(promptSection.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(wrapper.text()).toContain('imageStudio.noGroupsTitle')
  })

  it('requires an active image-enabled API key before generating', async () => {
    listKeys.mockResolvedValueOnce({ ...apiKeys, items: [], total: 0, pages: 0 })

    const wrapper = mount(ImageStudioView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.text()).toContain('imageStudio.noApiKeysTitle')
    expect(wrapper.get('[data-testid="image-studio-generate-button"]').attributes('disabled')).toBeDefined()
  })
})
