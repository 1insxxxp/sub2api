import { onScopeDispose, watch, type Ref } from 'vue'
import { usePassionAppearance } from './usePassionAppearance'

// The shell owns one document scope, including menus teleported outside the page.
export function useWorkspaceDesignScope(enabled: Readonly<Ref<boolean>>) {
  const appearance = usePassionAppearance()
  const root = document.documentElement
  let previous: { passion: boolean; workspace: boolean; theme: string | null; palette: string | null } | undefined
  function release() {
    if (!previous) return
    root.classList.toggle('passion-ui', previous.passion)
    root.classList.toggle('workspace-console-theme', previous.workspace)
    for (const [name, value] of Object.entries({ 'data-theme': previous.theme, 'data-palette': previous.palette })) {
      if (value === null) root.removeAttribute(name)
      else root.setAttribute(name, value)
    }
    previous = undefined
  }
  watch([enabled, appearance], ([active, attributes]) => {
    if (!active) return release()
    previous ??= {
      passion: root.classList.contains('passion-ui'),
      workspace: root.classList.contains('workspace-console-theme'),
      theme: root.getAttribute('data-theme'),
      palette: root.getAttribute('data-palette'),
    }
    root.classList.add('passion-ui', 'workspace-console-theme')
    for (const [name, value] of Object.entries(attributes)) root.setAttribute(name, value)
  }, { immediate: true, flush: 'post' })
  onScopeDispose(release)
}
