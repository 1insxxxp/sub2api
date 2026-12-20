import { mount } from '@vue/test-utils'
import { defineComponent, nextTick, ref } from 'vue'
import { afterEach, describe, expect, it } from 'vitest'
import { useAdminDesignScope } from '../useAdminDesignScope'
import { usePassionPreferences } from '../usePassionAppearance'

afterEach(() => {
  document.documentElement.className = ''
  document.documentElement.removeAttribute('data-theme')
  document.documentElement.removeAttribute('data-palette')
})

describe('admin design scope', () => {
  it('follows the route, existing dark mode and shared palette, then restores the previous scope', async () => {
    const enabled = ref(false)
    const view = mount(defineComponent({
      setup() { useAdminDesignScope(enabled); return () => null }
    }))
    const root = document.documentElement
    expect(root.classList.contains('passion-ui')).toBe(false)
    enabled.value = true
    await nextTick()
    expect(root.classList.contains('passion-ui')).toBe(true)
    expect(root.classList.contains('workspace-console-theme')).toBe(true)
    expect(root.dataset.theme).toBe('light')
    root.classList.add('dark')
    await nextTick()
    await nextTick()
    expect(root.dataset.theme).toBe('dark')
    const { palette } = usePassionPreferences()
    palette.value = 'coral'
    await nextTick()
    expect(root.dataset.palette).toBe('coral')
    enabled.value = false
    await nextTick()
    expect(root.classList.contains('passion-ui')).toBe(false)
    expect(root.classList.contains('workspace-console-theme')).toBe(false)
    expect(root.dataset.theme).toBeUndefined()
    expect(root.dataset.palette).toBeUndefined()
    expect(root.classList.contains('dark')).toBe(true)
    palette.value = 'blue'
    view.unmount()
  })

  it('preserves pre-existing document attributes when the app unmounts', () => {
    const root = document.documentElement
    root.classList.add('passion-ui')
    root.classList.add('workspace-console-theme')
    root.dataset.theme = 'custom'
    root.dataset.palette = 'custom'
    const view = mount(defineComponent({
      setup() { useAdminDesignScope(ref(true)); return () => null }
    }))
    view.unmount()
    expect(root.dataset.theme).toBe('custom')
    expect(root.dataset.palette).toBe('custom')
    expect(root.classList.contains('passion-ui')).toBe(true)
    expect(root.classList.contains('workspace-console-theme')).toBe(true)
  })
})
