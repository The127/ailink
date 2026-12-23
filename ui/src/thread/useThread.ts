import { onScopeDispose, ref, watch, type Ref } from 'vue'
import type { Api, Message } from '../api'

const retryAfter = 2000

// useThread keeps reading a room for as long as it is shown. It isn't a query,
// because each request waits for news and adds to what is there.
export function useThread(api: Pick<Api, 'messages'>, roomId: Ref<string>) {
  const messages = ref<Message[]>([])
  const lost = ref(false)
  let reading = new AbortController()

  async function read(room: string, signal: AbortSignal) {
    let after = ''
    while (!signal.aborted) {
      try {
        const news = await api.messages(room, after, signal)
        if (signal.aborted) return
        lost.value = false
        if (news.length > 0) {
          messages.value = [...messages.value, ...news]
          after = news[news.length - 1].id
        }
      } catch {
        if (signal.aborted) return
        lost.value = true
        await new Promise((resolve) => setTimeout(resolve, retryAfter))
      }
    }
  }

  watch(
    roomId,
    (room) => {
      reading.abort()
      reading = new AbortController()
      messages.value = []
      lost.value = false
      void read(room, reading.signal)
    },
    { immediate: true },
  )
  onScopeDispose(() => reading.abort())

  return { messages, lost }
}
