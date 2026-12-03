import { computed, onBeforeUnmount, ref, watch, type Ref } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { getStatus, type SupportStatus } from '@/api/support'
import { isSupportSessionCurrent } from './supportSession'

const NEW_USER_WINDOW = 7 * 24 * 60 * 60 * 1000
const STORAGE_PREFIX = 'onsite-support:trial-welcome:v1:'

export function useTrialOnboarding(blocked: Readonly<Ref<boolean>>, visible: Readonly<Ref<boolean>>) {
  const auth = useAuthStore()
  const route = useRoute()
  const presenting = ref(false)
  const status = ref<SupportStatus | null>(null)
  const sessionCurrent = ref(isSupportSessionCurrent(auth.token))
  const preview = computed(() => import.meta.env.DEV && auth.user?.role === 'admin' && route.query.trial_welcome === 'preview')
  const seenInSession = new Set<number>()
  let timer: ReturnType<typeof setTimeout> | undefined
  let controller: AbortController | undefined

  function isNewUser() {
    if (auth.user?.role !== 'user' || !auth.user.created_at) return false
    const age = Date.now() - Date.parse(auth.user.created_at)
    return Number.isFinite(age) && age >= 0 && age < NEW_USER_WINDOW
  }
  function canPresent() {
    return sessionCurrent.value && isSupportSessionCurrent(auth.token) &&
      (preview.value || isNewUser()) && route.meta.requiresAuth === true && visible.value && !blocked.value
  }
  function hasSeen(userId: number) {
    if (seenInSession.has(userId)) return true
    if (preview.value) return false
    try {
      return localStorage.getItem(`${STORAGE_PREFIX}${userId}`) === '1'
    } catch {
      return false
    }
  }
  function cancelCheck() {
    clearTimeout(timer)
    controller?.abort()
    controller = undefined
  }
  async function checkStatus() {
    const userId = auth.user?.id
    if (!userId || !canPresent() || hasSeen(userId)) return
    const request = new AbortController()
    controller = request
    try {
      const result = await getStatus(request.signal)
      if (!preview.value && (!result.enabled || result.application)) return
      const present = () => {
        if (request.signal.aborted || controller !== request || auth.user?.id !== userId || !canPresent() || hasSeen(userId)) return
        seenInSession.add(userId)
        if (!preview.value) {
          try {
            localStorage.setItem(`${STORAGE_PREFIX}${userId}`, '1')
          } catch {
            // Keep the current session usable when browser storage is unavailable.
          }
        }
        status.value = result
        presenting.value = true
      }
      if (navigator.locks?.request) {
        await navigator.locks.request(`${STORAGE_PREFIX}${userId}`, { ifAvailable: true }, lock => {
          if (lock) present()
        })
      } else {
        present()
      }
    } catch {
      // A later navigation or login may retry an unsuccessful eligibility check.
    } finally {
      if (controller === request) controller = undefined
    }
  }

  watch([() => auth.user?.id, () => auth.user?.role, () => auth.user?.created_at], () => {
    cancelCheck()
    presenting.value = false
    status.value = null
    sessionCurrent.value = isSupportSessionCurrent(auth.token)
  }, { flush: 'sync' })
  watch(() => auth.token, () => {
    sessionCurrent.value = isSupportSessionCurrent(auth.token)
    if (!sessionCurrent.value) {
      cancelCheck()
      presenting.value = false
      status.value = null
    }
  }, { flush: 'sync' })

  watch([
    () => auth.user?.id, () => auth.user?.role, () => auth.user?.created_at,
    () => auth.token, () => route.fullPath, blocked, visible, sessionCurrent,
  ], () => {
    cancelCheck()
    if (canPresent() && !presenting.value && auth.user?.id && !hasSeen(auth.user.id)) {
      timer = setTimeout(() => { void checkStatus() }, 800)
    }
  }, { immediate: true })

  function storageChanged(event: StorageEvent) {
    if (event.key === 'auth_token' || event.key === null) {
      sessionCurrent.value = isSupportSessionCurrent(auth.token)
      if (!sessionCurrent.value) {
        cancelCheck()
        presenting.value = false
        status.value = null
      }
    }
    if (!preview.value && event.key === `${STORAGE_PREFIX}${auth.user?.id}` && event.newValue === '1') {
      cancelCheck()
      presenting.value = false
    }
  }
  window.addEventListener('storage', storageChanged)
  onBeforeUnmount(() => {
    cancelCheck()
    window.removeEventListener('storage', storageChanged)
  })

  return {
    show: computed(() => presenting.value && canPresent()),
    status,
    acceptStatus(value: SupportStatus) { status.value = value },
    dismiss() { presenting.value = false },
  }
}
