import { computed, onScopeDispose, ref, watch, type Ref } from 'vue'
import { useApi } from '../api'
import { lookAt, notifications, notifyOnce } from './notifications'
import type { Changes } from './useChanges'
import { useNotificationRounds } from './useNotificationRounds'

// Notifies you of mentions in every room but the one you look at.
export function useMentionNotifications(changes: Changes, roomId: Ref<string | undefined>, openRoom: (roomId: string) => void) {
  const api = useApi()
  const looking = useLooking()

  useNotificationRounds(changes, 'mentions', () => {
    let lastMessageId: string | undefined
    return async (signal) => {
      const recent = await api.mentions(lastMessageId, signal)
      if (signal.aborted) return
      lastMessageId = recent.lastMessageId
      for (const { messageId, roomId, roomName, author } of recent.mentions) {
        await notifyOnce({ id: messageId, roomId, title: `${author} mentioned you`, body: `In ${roomName}`, open: () => openRoom(roomId) })
      }
    }
  })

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
