import { createI18n } from 'vue-i18n'
import zh from '@/i18n/locales/zh'

import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const apiMocks = vi.hoisted(() => ({
  list: vi.fn(),
  candidates: vi.fn(),
  create: vi.fn(),
  update: vi.fn(),
  delete: vi.fn(),
}))

vi.mock('@/api/customGroups', () => ({
  customGroupsAPI: apiMocks,
}))

import CustomGroupsManager from '../CustomGroupsManager.vue'
import { useAppStore } from '@/stores/app'

const candidates = [
  { id: 11, name: 'Claude 满血', platform: 'anthropic', models: ['claude-sonnet-4-6', 'claude-opus-4-6'] },
  { id: 12, name: 'Gemini 反重力', platform: 'gemini', models: ['gemini-3.1-pro-preview'] },
]

const groups = [{
  id: 21,
  user_id: 7,
  name: '酒馆统一模型',
  status: 'active',
  models: [{
    id: 31,
    custom_group_id: 21,
    public_model: 'claude-sonnet-4-6',
    source_group_id: 11,
    source_model: 'claude-sonnet-4-6',
  }],
  created_at: '2026-08-08T00:00:00Z',
  updated_at: '2026-08-08T00:00:00Z',
}]

const groupsWithPausedSource = [{ ...groups[0], suspended_model_ids: [32] }]

const mountManager = async () => {
  const i18n = createI18n({ legacy: false, locale: 'zh', messages: { zh } })
  const wrapper = mount(CustomGroupsManager, { global: { plugins: [i18n] } })
  await flushPromises()
  return wrapper
}

const requestDelete = async (wrapper: Awaited<ReturnType<typeof mountManager>>) => {
  await wrapper.get('[data-test="custom-groups-delete-21"]').trigger('click')
  expect(apiMocks.delete).not.toHaveBeenCalled()
  expect(wrapper.get('[role="alert"]').text()).toContain(groups[0].name)
  await wrapper.get('[data-test="confirm-removal"]').trigger('click')
  await flushPromises()
}

describe('CustomGroupsManager', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    apiMocks.list.mockResolvedValue(groups)
    apiMocks.candidates.mockResolvedValue(candidates)
  })

  it('recovers a failed load and keeps the list on a failed status change', async () => {
    apiMocks.candidates.mockRejectedValueOnce(new Error('offline'))
    const wrapper = await mountManager()
    expect(wrapper.get('[data-test="custom-groups-create"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-test="custom-groups-retry"]').trigger('click')
    await flushPromises()
    apiMocks.update.mockRejectedValueOnce(new Error('status error'))
    await wrapper.get('[data-test="custom-groups-toggle-21"]').trigger('click')
    await flushPromises()
    expect(apiMocks.update).toHaveBeenCalledWith(21, { status: 'disabled' })
    expect(useAppStore().toasts.some(toast => toast.message === 'status error')).toBe(true)
    expect(wrapper.emitted('changed')).toBeUndefined()
    expect(wrapper.get('[data-test="custom-groups-toggle-21"]').text()).toBe('停用')
  })

  it('exposes custom groups as a labelled workspace record list', async () => {
    const wrapper = await mountManager()
    const list = wrapper.get('[role="list"]')

    expect(list.attributes('aria-label')).toContain('分组')
    expect(list.findAll('[role="listitem"]')).toHaveLength(1)
    expect(list.text()).toContain(groups[0].name)
  })

  it('reveals an invalid alias even after filtering it out', async () => {
    const wrapper = await mountManager()
    await wrapper.get('[data-test="custom-groups-edit-21"]').trigger('click')
    await wrapper.get('[data-test="custom-group-source-toggle-11"]').trigger('click')
    const row = wrapper.get('.model-row')
    expect(row.text()).toContain('真实模型')
    expect(row.text()).toContain('来源分组')
    expect(row.text()).toContain('调用名称')
    await row.get('input.font-mono').setValue(' ')
    await wrapper.get('input[type="search"]').setValue('gemini')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get('button.alias-error').trigger('click')
    expect(wrapper.get('input.font-mono').attributes('aria-invalid')).toBe('true')
    expect(wrapper.text()).toContain('调用名称不能为空')
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })

  it('keeps every source group collapsed by default and expands one group at a time', async () => {
    const wrapper = await mountManager()

    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')

    const claudeToggle = wrapper.get('[data-test="custom-group-source-toggle-11"]')
    expect(claudeToggle.attributes('aria-expanded')).toBe('false')
    expect(claudeToggle.text()).toContain('2 个模型')
    expect(wrapper.find('[data-test="custom-group-source-models-11"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="custom-group-source-models-12"]').exists()).toBe(false)

    await claudeToggle.trigger('click')

    expect(claudeToggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-test="custom-group-source-models-11"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="custom-group-source-models-12"]').exists()).toBe(false)
  })

  it('shows source descriptions while collapsed and expanded, omitting empty descriptions', async () => {
    const description = 'Source details\n' + 'LongDescription'.repeat(20)
    apiMocks.candidates.mockResolvedValue([
      { ...candidates[0], description },
      candidates[1],
      { id: 13, name: 'Blank source', platform: 'gemini', models: [], description: '  \n  ' },
      { id: 14, name: 'Null source', platform: 'gemini', models: [], description: null },
    ])
    const wrapper = await mountManager()
    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')

    const toggle = wrapper.get('[data-test="custom-group-source-toggle-11"]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    const details = wrapper.get('[data-test="custom-group-source-description-11"]')
    expect(details.text()).toBe(description)
    expect(details.classes()).toContain('whitespace-pre-line')
    expect(details.classes()).toContain('[overflow-wrap:anywhere]')
    for (const id of [12, 13, 14]) {
      expect(wrapper.find(`[data-test="custom-group-source-description-${id}"]`).exists()).toBe(false)
    }

    await toggle.trigger('click')
    expect(wrapper.get('[data-test="custom-group-source-description-11"]').text()).toBe(description)
  })

  it('keeps create and edit forms renderable when an older backend returns null models', async () => {
    apiMocks.candidates.mockResolvedValue([
      { id: 13, name: '暂无可用模型', platform: 'anthropic', models: null },
    ])
    const wrapper = await mountManager()

    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')

    expect(wrapper.get('input[placeholder="例如：酒馆统一模型"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="custom-group-source-toggle-13"]').text()).toContain('0 个模型')

    await wrapper.get('[data-test="custom-groups-back"]').trigger('click')
    await wrapper.get('[data-test="custom-groups-edit-21"]').trigger('click')

    expect((wrapper.get('input[placeholder="例如：酒馆统一模型"]').element as HTMLInputElement).value).toBe('酒馆统一模型')
    expect(wrapper.get('[data-test="custom-group-source-toggle-13"]').text()).toContain('0 个模型')
  })

  it('expands and collapses all source groups from one mobile-friendly control', async () => {
    const wrapper = await mountManager()

    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')
    const expandAll = wrapper.get('[data-test="custom-group-sources-toggle-all"]')
    expect(expandAll.text()).toContain('全部展开')

    await expandAll.trigger('click')

    expect(wrapper.find('[data-test="custom-group-source-models-11"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="custom-group-source-models-12"]').exists()).toBe(true)
    expect(expandAll.text()).toContain('全部折叠')

    await expandAll.trigger('click')

    expect(wrapper.find('[data-test="custom-group-source-models-11"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="custom-group-source-models-12"]').exists()).toBe(false)
  })

  it('renders global and per-source bulk selectors as checkboxes for mobile use', async () => {
    const wrapper = await mountManager()

    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')

    const globalSelectAll = wrapper.get('[data-test="custom-group-sources-select-all"]')
    expect(globalSelectAll.find('input[type="checkbox"]').exists()).toBe(true)
    expect(globalSelectAll.text()).toContain('全选全部')

    const claudeSelectAll = wrapper.get('[data-test="custom-group-source-select-all-11"]')
    expect(claudeSelectAll.find('input[type="checkbox"]').exists()).toBe(true)
    expect(claudeSelectAll.text()).toContain('全选本组')
  })

  it('selects and saves models from an ordinary composite source', async () => {
    apiMocks.candidates.mockResolvedValue([
      { id: 42, name: 'Gemini 按次', platform: 'composite', models: ['flash-per-call'] },
    ])
    const wrapper = await mountManager()

    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')
    await wrapper.get('input[placeholder="例如：酒馆统一模型"]').setValue('我的按次模型')
    expect(wrapper.get('[data-test="custom-group-source-toggle-42"]').text()).toContain('Gemini 按次')
    await wrapper.get('[data-test="custom-group-source-select-all-42"] input[type="checkbox"]').setValue(true)
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(apiMocks.create).toHaveBeenCalledWith('我的按次模型', [
      { public_model: 'flash-per-call', source_group_id: 42, source_model: 'flash-per-call' },
    ])
  })

  it('selects and clears all available source models from the form toolbar', async () => {
    const wrapper = await mountManager()

    await wrapper.get('[data-test="custom-groups-edit-21"]').trigger('click')
    const selectAll = wrapper.get('[data-test="custom-group-sources-select-all"] input[type="checkbox"]')
    expect((selectAll.element as HTMLInputElement).checked).toBe(false)
    expect(wrapper.text()).toContain('已选 1')

    await selectAll.setValue(true)

    expect(wrapper.text()).toContain('已选 3')
    expect((selectAll.element as HTMLInputElement).checked).toBe(true)
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(apiMocks.update).toHaveBeenCalledWith(21, {
      name: '酒馆统一模型',
      models: expect.arrayContaining([
        { public_model: 'claude-sonnet-4-6', source_group_id: 11, source_model: 'claude-sonnet-4-6' },
        { public_model: expect.any(String), source_group_id: 11, source_model: 'claude-opus-4-6' },
        { public_model: expect.any(String), source_group_id: 12, source_model: 'gemini-3.1-pro-preview' },
      ]),
    })

    await wrapper.get('[data-test="custom-groups-edit-21"]').trigger('click')
    await wrapper.get('[data-test="custom-group-sources-select-all"] input[type="checkbox"]').setValue(true)
    await wrapper.get('[data-test="custom-group-sources-select-all"] input[type="checkbox"]').setValue(false)

    expect(wrapper.text()).toContain('已选 0')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
  })

  it('saves all models when bulk selection exceeds the former model limit', async () => {
    apiMocks.list.mockResolvedValue([])
    apiMocks.candidates.mockResolvedValue([
      {
        id: 18,
        name: '超大模型池',
        platform: 'openai',
        models: Array.from({ length: 501 }, (_, index) => `bulk-model-${index}`),
      },
    ])
    const wrapper = await mountManager()
    const app = useAppStore()
    const showError = vi.spyOn(app, 'showError')

    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')
    await wrapper.get('input[placeholder="例如：酒馆统一模型"]').setValue('全选测试')
    await wrapper.get('[data-test="custom-group-sources-select-all"] input[type="checkbox"]').setValue(true)
    expect(wrapper.text()).toContain('已选 501')

    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(apiMocks.create).toHaveBeenCalledTimes(1)
    expect(apiMocks.create.mock.calls[0][1]).toHaveLength(501)
    expect(showError).not.toHaveBeenCalled()
  })

  it('selects and clears models independently from each source group header', async () => {
    const wrapper = await mountManager()

    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')

    const claudeSelectAll = wrapper.get('[data-test="custom-group-source-select-all-11"] input[type="checkbox"]')
    const geminiSelectAll = wrapper.get('[data-test="custom-group-source-select-all-12"] input[type="checkbox"]')
    expect((claudeSelectAll.element as HTMLInputElement).checked).toBe(false)

    await claudeSelectAll.setValue(true)

    expect(wrapper.text()).toContain('已选 2')
    expect((claudeSelectAll.element as HTMLInputElement).checked).toBe(true)
    expect((geminiSelectAll.element as HTMLInputElement).checked).toBe(false)
    expect(wrapper.find('[data-test="custom-group-source-models-11"]').exists()).toBe(false)

    await geminiSelectAll.setValue(true)

    expect(wrapper.text()).toContain('已选 3')
    expect((geminiSelectAll.element as HTMLInputElement).checked).toBe(true)

    await claudeSelectAll.setValue(false)

    expect(wrapper.text()).toContain('已选 1')
    expect((claudeSelectAll.element as HTMLInputElement).checked).toBe(false)
    expect((geminiSelectAll.element as HTMLInputElement).checked).toBe(true)
  })

  it('shows selected counts while keeping edit mode collapsed', async () => {
    const wrapper = await mountManager()

    await wrapper.get('[data-test="custom-groups-edit-21"]').trigger('click')

    const claudeToggle = wrapper.get('[data-test="custom-group-source-toggle-11"]')
    expect(claudeToggle.attributes('aria-expanded')).toBe('false')
    expect(claudeToggle.text()).toContain('已选 1')
    expect(wrapper.find('[data-test="custom-group-source-models-11"]').exists()).toBe(false)
  })

  it('counts only currently available models', async () => {
    apiMocks.list.mockResolvedValue(groupsWithPausedSource)
    const wrapper = await mountManager()
    expect(wrapper.text()).toContain('1 个模型')
    expect(wrapper.text()).not.toContain('失效')
  })

  it.each([
    ['  OPUS  ', 11, ['claude-opus-4-6']],
    ['满血', 11, candidates[0].models],
    ['ANTHROPIC', 11, candidates[0].models],
    ['满血 opus', 11, ['claude-opus-4-6']],
    ['反重力', 12, candidates[1].models],
  ])('searches model, source and platform using %s', async (query, sourceId, models) => {
    const wrapper = await mountManager()
    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')
    await wrapper.get('input[aria-label="搜索模型及来源"]').setValue(query)

    expect(wrapper.findAll('[data-test^="custom-group-source-toggle-"]')).toHaveLength(1)
    const results = wrapper.get(`[data-test="custom-group-source-models-${sourceId}"]`)
    expect(results.findAll('article')).toHaveLength(models.length)
    for (const model of models) expect(results.text()).toContain(model)
    expect(apiMocks.candidates).toHaveBeenCalledTimes(1)
  })

  it('limits bulk changes to search results and saves hidden selections and aliases', async () => {
    const wrapper = await mountManager()
    await wrapper.get('[data-test="custom-groups-edit-21"]').trigger('click')
    await wrapper.get('[data-test="custom-group-source-toggle-11"]').trigger('click')
    await wrapper.get('[data-test="custom-group-source-models-11"] input.font-mono').setValue('my-sonnet')
    await wrapper.get('[data-test="custom-group-source-select-all-12"] input').setValue(true)
    await wrapper.get('input[aria-label="搜索模型及来源"]').setValue('opus')

    const sourceSelectAll = wrapper.get('[data-test="custom-group-source-select-all-11"] input')
    expect((sourceSelectAll.element as HTMLInputElement).indeterminate).toBe(false)
    await sourceSelectAll.setValue(true)
    expect(wrapper.text()).toContain('已选 3')
    await sourceSelectAll.setValue(false)
    expect(wrapper.text()).toContain('已选 2')

    const globalSelectAll = wrapper.get('[data-test="custom-group-sources-select-all"] input')
    expect(globalSelectAll.attributes('aria-label')).toBe('全选搜索结果')
    await globalSelectAll.setValue(true)
    expect(wrapper.text()).toContain('已选 3')
    await globalSelectAll.setValue(false)
    expect(wrapper.text()).toContain('已选 2')

    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()
    expect(apiMocks.update).toHaveBeenCalledWith(21, {
      name: '酒馆统一模型',
      models: [
        { public_model: 'my-sonnet', source_group_id: 11, source_model: 'claude-sonnet-4-6' },
        { public_model: 'gemini-3.1-pro-preview', source_group_id: 12, source_model: 'gemini-3.1-pro-preview' },
      ],
    })
  })

  it('shows an empty search state and restores the previous expansion when cleared', async () => {
    const wrapper = await mountManager()
    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')
    await wrapper.get('[data-test="custom-group-source-toggle-12"]').trigger('click')
    const search = wrapper.get('input[aria-label="搜索模型及来源"]')
    await search.setValue('opus')
    await wrapper.get('[data-test="custom-group-sources-toggle-all"]').trigger('click')
    expect(wrapper.find('[data-test="custom-group-source-models-11"]').exists()).toBe(false)
    await wrapper.get('[data-test="custom-group-sources-toggle-all"]').trigger('click')
    expect(wrapper.find('[data-test="custom-group-source-models-11"]').exists()).toBe(true)

    await search.setValue('does-not-exist')
    expect(wrapper.get('[data-test="custom-group-search-empty"]').text()).toContain('未找到匹配的模型或来源')
    expect(wrapper.get('[data-test="custom-group-sources-select-all"] input').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-test="custom-group-sources-toggle-all"]').attributes('disabled')).toBeDefined()
    await wrapper.get('button[aria-label="清空搜索"]').trigger('click')
    expect((search.element as HTMLInputElement).value).toBe('')
    expect(wrapper.findAll('[data-test^="custom-group-source-toggle-"]')).toHaveLength(2)
    expect(wrapper.find('[data-test="custom-group-source-models-11"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="custom-group-source-models-12"]').exists()).toBe(true)
    await search.setValue('   ')
    expect(wrapper.findAll('[data-test^="custom-group-source-toggle-"]')).toHaveLength(2)
  })

  it('resets search on form entry', async () => {
    apiMocks.list.mockResolvedValue(groupsWithPausedSource)
    const wrapper = await mountManager()
    await wrapper.get('[data-test="custom-groups-edit-21"]').trigger('click')
    await wrapper.get('input[aria-label="搜索模型及来源"]').setValue('gemini')
    await wrapper.get('[data-test="custom-groups-back"]').trigger('click')
    await wrapper.get('[data-test="custom-groups-create"]').trigger('click')
    expect((wrapper.get('input[aria-label="搜索模型及来源"]').element as HTMLInputElement).value).toBe('')
    await wrapper.get('input[aria-label="搜索模型及来源"]').setValue('opus')
    await wrapper.get('[data-test="custom-groups-back"]').trigger('click')
    await wrapper.get('[data-test="custom-groups-edit-21"]').trigger('click')
    expect((wrapper.get('input[aria-label="搜索模型及来源"]').element as HTMLInputElement).value).toBe('')
  })

  it('preserves suspended selections when editing a group with no visible models', async () => {
    apiMocks.list.mockResolvedValue([{ ...groupsWithPausedSource[0], models: [] }])
    const wrapper = await mountManager()
    await wrapper.get('[data-test="custom-groups-edit-21"]').trigger('click')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()
    expect(apiMocks.update).toHaveBeenCalledWith(21, {
      name: '酒馆统一模型', models: [], preserve_model_ids: [32],
    })
  })

  it('confirms the affected API keys before forcing a bound custom group deletion', async () => {
    apiMocks.delete
      .mockRejectedValueOnce({
        status: 409,
        code: 409,
        reason: 'CUSTOM_GROUP_IN_USE',
        metadata: { bound_api_key_count: '2' },
        message: 'custom group is bound to one or more API keys',
      })
      .mockResolvedValueOnce({ deleted: true, unbound_api_key_count: 2 })
    const wrapper = await mountManager()

    await requestDelete(wrapper)
    expect(apiMocks.delete).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[role="alert"]').text()).toContain('2 个 API 密钥')
    expect(wrapper.get('[role="alert"]').text()).toContain('恢复使用原分组')
    await wrapper.get('[data-test="confirm-removal"]').trigger('click')
    await flushPromises()

    expect(apiMocks.delete).toHaveBeenNthCalledWith(1, 21)
    expect(apiMocks.delete).toHaveBeenNthCalledWith(2, 21, true)
    expect(wrapper.emitted('changed')).toHaveLength(1)
  })

  it('does not force deletion when the affected-key confirmation is cancelled', async () => {
    apiMocks.delete.mockRejectedValueOnce({
      status: 409,
      code: 409,
      reason: 'CUSTOM_GROUP_IN_USE',
      metadata: { bound_api_key_count: '3' },
    })
    const wrapper = await mountManager()

    await requestDelete(wrapper)
    await wrapper.get('[data-test="cancel-removal"]').trigger('click')
    expect(wrapper.find('[data-test="confirm-removal"]').exists()).toBe(false)
    await flushPromises()

    expect(apiMocks.delete).toHaveBeenCalledTimes(1)
    expect(apiMocks.delete).toHaveBeenCalledWith(21)
    expect(wrapper.emitted('changed')).toBeUndefined()
  })

  it('shows a forced deletion failure instead of reporting success', async () => {
    apiMocks.delete
      .mockRejectedValueOnce({
        status: 409,
        code: 409,
        reason: 'CUSTOM_GROUP_IN_USE',
        metadata: { bound_api_key_count: '1' },
      })
      .mockRejectedValueOnce({ message: '解绑失败，请重试' })
    const wrapper = await mountManager()

    await requestDelete(wrapper)
    await wrapper.get('[data-test="confirm-removal"]').trigger('click')
    await flushPromises()

    const app = useAppStore()
    expect(app.toasts.some(toast => toast.type === 'error' && toast.message === '解绑失败，请重试')).toBe(true)
    expect(wrapper.emitted('changed')).toBeUndefined()
  })
})
