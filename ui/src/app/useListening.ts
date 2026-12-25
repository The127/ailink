import { computed, onScopeDispose, ref, watch, type Ref } from 'vue'
import { notifications } from './notifications'

// Says whether this tab waits for changes. Over HTTP/1.1 a browser allows only about six
// requests to a server at a time, for all tabs together, so not every tab can wait. The
// visible ones do. If notifications are on, one of the hidden ones does it for all.
export function useListening(): Ref<boolean> {
  const visible = useVisible()
  const isChosen = useChosenTab(computed(() => !visible.value && notifications.value === 'on'))
  return computed(() => visible.value || isChosen.value)
}

function useVisible() {
  const isVisible = () => document.visibilityState === 'visible'
  const visible = ref(isVisible())
  const listening = new AbortController()
  document.addEventListener('visibilitychange', () => (visible.value = isVisible()), { signal: listening.signal })
  onScopeDispose(() => listening.abort())
  return visible
}

// Of all tabs that are candidates, one is chosen. When it closes or crashes, the browser
// gives its lock to the next one. A browser that can notify also has locks.
function useChosenTab(isCandidate: Ref<boolean>) {
  const isChosen = ref(false)
  watch(
    isCandidate,
    (is, _, onCleanup) => {
      if (!is) return
      const waiting = new AbortController()
      let release = () => {}
      const holdLock = () => {
        isChosen.value = true
        return new Promise<void>((resolve) => (release = resolve))
      }
      // It rejects if this tab stops being a candidate before it is chosen.
      navigator.locks.request('ailink.hiddenTab', { signal: waiting.signal }, holdLock).catch(() => {})
      onCleanup(() => {
        waiting.abort()
        isChosen.value = false
        release()
      })
    },
    { immediate: true },
  )
  return isChosen
}
