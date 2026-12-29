import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const panelPath = resolve(dirname(fileURLToPath(import.meta.url)), '../SidebarItemsPanel.vue')
const panelSource = readFileSync(panelPath, 'utf8')

describe('SidebarItemsPanel navigation preferences', () => {
  it('groups entries by their sidebar section and only controls visibility', () => {
    expect(panelSource).toContain("section: SidebarSectionKey")
    expect(panelSource).toContain('v-for="section in sections"')
    expect(panelSource).toContain('section.label')
    expect(panelSource).toContain('@click="emit(\'visibility\', item.path, !item.visible)"')
    expect(panelSource).toContain("'nav.sidebarHide' : 'nav.sidebarVisible'")
    expect(panelSource).not.toContain('VueDraggable')
    expect(panelSource).not.toContain('reorder:')
    expect(panelSource).not.toContain('item-grip')
    expect(panelSource).not.toContain('sidebarReorder')
    expect(panelSource).not.toContain('role="dialog"')
    expect(panelSource).toContain('sidebar-items-toolbar')
    expect(panelSource).toContain('showToolbar?: boolean')
    expect(panelSource).toContain('v-if="props.showToolbar"')
  })
})
