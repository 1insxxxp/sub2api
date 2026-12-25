/** Limit Tab to the current dialog without intercepting a nested modal's keystrokes. */
export function cycleDialogFocus(event: KeyboardEvent, root: HTMLElement, fallback: HTMLElement) {
  if (event.defaultPrevented || event.key !== 'Tab' || event.isComposing) return
  const selector = 'dialog, [role="dialog"], [role="alertdialog"]'
  if (!(event.target instanceof Element) || event.target.closest(selector) !== root) return
  const controls = Array.from(root.querySelectorAll<HTMLElement>(
    'a[href], button, input, select, textarea, [tabindex], [contenteditable="true"]'
  )).filter(el => el.tabIndex >= 0 && !el.closest('[hidden], [inert], :disabled')
    && el.closest(selector) === root && el.getClientRects().length > 0 && getComputedStyle(el).visibility !== 'hidden')
  const first = controls[0]
  const last = controls[controls.length - 1]
  const focused = document.activeElement
  if (!first || (event.shiftKey && (focused === first || !controls.includes(focused as HTMLElement)))) {
    event.preventDefault()
    const target = last ?? fallback
    target.focus({ preventScroll: true })
  } else if (!event.shiftKey && focused === last) {
    event.preventDefault()
    first.focus({ preventScroll: true })
  }
}
