import { watch } from 'vue'
import type { ChangedList } from '../api'
import { notifications } from './notifications'
import type { Changes } from './useChanges'

// While notifications are on, it reads what is new each time the server says that the
// list changed. start is called each time notifications are turned on, and returns what
// one round does. A round that fails is tried again.
export function useNotificationRounds({ onChange }: Changes, list: ChangedList, start: () => (signal: AbortSignal) => Promise<void>) {
  watch(
    () => notifications.value === 'on',
    (on, _, onCleanup) => {
      if (!on) return
      const reading = new AbortController()
      const readOnce = start()
      const stopReading = onChange(list, () => readOnce(reading.signal))
      onCleanup(() => {
        reading.abort()
        stopReading()
      })
    },
    { immediate: true },
  )
}
