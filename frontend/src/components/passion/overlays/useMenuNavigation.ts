import { ref, type Ref } from 'vue'

export function useMenuNavigation(panel: Ref<HTMLElement | null | undefined>, dismiss: () => void) {
  const keyboard = ref(true)
  let prefix = ''
  let typedAt = 0

  function focusAt(index: number) {
    const nodes = panel.value?.querySelectorAll<HTMLElement>('[role=menuitem]')
    if (!nodes?.length) return
    const item = nodes[(index + nodes.length) % nodes.length]
    item.focus({ preventScroll: true })
    item.scrollIntoView?.({ block: 'nearest' })
  }

  function navigate(event: KeyboardEvent) {
    keyboard.value = true
    if (event.key === 'Tab') return dismiss()
    if (event.altKey || event.ctrlKey || event.metaKey || event.isComposing) return
    const entries = Array.from(panel.value?.querySelectorAll('[role=menuitem]') ?? [])
    const index = entries.indexOf(document.activeElement as Element)
    const targets: Record<string, number> = { ArrowUp: index - 1, ArrowDown: index + 1, Home: 0, End: -1 }
    if (event.key === 'Escape') dismiss()
    else if (Object.prototype.hasOwnProperty.call(targets, event.key)) focusAt(targets[event.key])
    else if (event.key === ' ' && event.target instanceof HTMLAnchorElement) event.target.click()
    else if (event.key.length === 1 && event.key !== ' ') {
      const now = Date.now()
      const char = event.key.toLocaleLowerCase()
      prefix = now - typedAt > 500 || prefix === char ? char : prefix + char
      typedAt = now
      for (let step = 1; step <= entries.length; step++) {
        const next = (index + step) % entries.length
        if ((entries[next].textContent || '').trim().toLocaleLowerCase().startsWith(prefix)) {
          focusAt(next)
          break
        }
      }
    } else return
    event.stopPropagation()
    event.preventDefault()
  }

  function resetSearch() {
    prefix = ''
  }
  return { keyboard, focusAt, navigate, resetSearch }
}
