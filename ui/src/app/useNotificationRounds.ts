import { watch } from 'vue'
import { notifications } from './notifications'

const readEvery = 5000

// While notifications are on, it reads what is new again and again. It doesn't wait
// for an answer like the open room does, because a browser allows only about six
// requests to a server at a time over HTTP/1.1, for all tabs together. start is called
// each time notifications are turned on, and returns what one round does. A round that
// fails is tried again with the next one.
export function useNotificationRounds(start: () => (signal: AbortSignal) => Promise<void>) {
  async function repeat(signal: AbortSignal) {
    const readOnce = start()
    while (!signal.aborted) {
      await readOnce(signal).catch(() => {})
      await new Promise((resolve) => setTimeout(resolve, readEvery))
    }
  }

  watch(
    () => notifications.value === 'on',
    (on, _, onCleanup) => {
      if (!on) return
      const reading = new AbortController()
      onCleanup(() => reading.abort())
      void repeat(reading.signal)
    },
    { immediate: true },
  )
}
