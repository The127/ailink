import { computed, onScopeDispose, ref, watch, type Ref } from 'vue'
import { useApi } from '../api'
import { lookAt, notifications, notifyOnce } from './notifications'

const readEvery = 5000

// Notifies you of mentions in every room but the one you look at. It asks again
// and again instead of waiting for an answer, because the open room already
// waits, and a browser allows only about six requests to a server at a time over
// HTTP/1.1, for all tabs together.
export function useMentionNotifications(roomId: Ref<string | undefined>, openRoom: (roomId: string) => void) {
  const api = useApi()
  const looking = useLooking()

  async function read(signal: AbortSignal) {
    let lastMessageId: string | undefined
    while (!signal.aborted) {
      try {
        const recent = await api.mentions(lastMessageId, signal)
        if (signal.aborted) return
        lastMessageId = recent.lastMessageId
        for (const mention of recent.mentions) await notifyOnce(mention, openRoom)
      } catch {
        // The next round is the next try, from the same message on.
      }
      await new Promise((resolve) => setTimeout(resolve, readEvery))
    }
  }

  watch(
    () => notifications.value === 'on',
    (on, _, onCleanup) => {
      if (!on) return
      const reading = new AbortController()
      onCleanup(() => reading.abort())
      void read(reading.signal)
    },
    { immediate: true },
  )

  const lookedAtRoomId = computed(() => (looking.value && notifications.value === 'on' ? roomId.value : undefined))
  watch(lookedAtRoomId, (id, _, onCleanup) => id && onCleanup(lookAt(id)), { immediate: true })
}

// Says whether this tab is visible and has the focus.
function useLooking() {
  const isLooking = () => document.visibilityState === 'visible' && document.hasFocus()
  const looking = ref(isLooking())
  const update = () => (looking.value = isLooking())
  const listening = new AbortController()
  addEventListener('focus', update, { signal: listening.signal })
  addEventListener('blur', update, { signal: listening.signal })
  document.addEventListener('visibilitychange', update, { signal: listening.signal })
  onScopeDispose(() => listening.abort())
  return looking
}
