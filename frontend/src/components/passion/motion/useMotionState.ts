import { computed, onBeforeUnmount, onMounted, ref, type Ref } from 'vue'

/** Combines user, system and page visibility controls for decorative motion. */
export function useMotionState(target: Ref<HTMLElement | undefined>) {
  const paused = ref(false)
  const reduced = ref(false)
  const visible = ref(true)
  const inView = ref(true)
  const running = computed(() => !paused.value && !reduced.value && visible.value && inView.value)
  let media: MediaQueryList | undefined
  let observer: IntersectionObserver | undefined
  const syncMedia = () => { reduced.value = media?.matches ?? false }
  const syncVisibility = () => { visible.value = !document.hidden }

  onMounted(() => {
    media = window.matchMedia?.('(prefers-reduced-motion: reduce)')
    syncMedia()
    syncVisibility()
    media?.addEventListener('change', syncMedia)
    document.addEventListener('visibilitychange', syncVisibility)
    if (target.value && 'IntersectionObserver' in window) {
      observer = new IntersectionObserver(([entry]) => { inView.value = entry.isIntersecting })
      observer.observe(target.value)
    }
  })
  onBeforeUnmount(() => {
    media?.removeEventListener('change', syncMedia)
    document.removeEventListener('visibilitychange', syncVisibility)
    observer?.disconnect()
  })
  return { paused, reduced, running }
}
