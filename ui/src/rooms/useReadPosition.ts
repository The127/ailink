import { onScopeDispose } from 'vue'
import { useApi } from '../api'
import { useReadRoomsAgain } from './useRooms'

const retryAfter = 2000

// useReadPosition returns a function that tells the server how far I have read a
// room. It can be called again and again, like on every scroll, and sends each
// message once. After a failure it tries again until I have read something newer.
export function useReadPosition() {
  const api = useApi()
  const readRoomsAgain = useReadRoomsAgain()
  let newestReadId = ''
  onScopeDispose(() => (newestReadId = ''))

  return async (roomId: string, messageId: string) => {
    if (messageId === newestReadId) return
    newestReadId = messageId
    while (messageId === newestReadId) {
      try {
        await api.markRead(roomId, messageId)
        // The list then drops the mark.
        await readRoomsAgain()
        return
      } catch {
        await new Promise((resolve) => setTimeout(resolve, retryAfter))
      }
    }
  }
}
