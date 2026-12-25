import { useQueryClient } from '@tanstack/vue-query'
import { onMounted, ref, watch } from 'vue'
import { useApi, type ChangedList } from '../api'
import { useListening } from './useListening'

const retryAfter = 2000

export type Changes = ReturnType<typeof useChanges>

// useChanges waits for the server to say which lists changed, and loads those again.
// A list's name is the first part of its query's key. What isn't a query is loaded by
// what was passed to onChange.
export function useChanges() {
  const api = useApi()
  const queries = useQueryClient()
  const listening = useListening()
  const readers = new Map<ChangedList, () => Promise<void>>()
  // Where the last wait ended. A tab that stops listening for a while goes on from there.
  let mark: string | undefined
  const starts = ref(0)

  // Without a mark, the server says that everything changed.
  function startOver() {
    mark = undefined
    starts.value++
  }

  function onChange(list: ChangedList, read: () => Promise<void>) {
    readers.set(list, read)
    startOver()
    return () => readers.delete(list)
  }

  const load = (list: ChangedList) =>
    readers.get(list)?.() ?? queries.invalidateQueries({ queryKey: [list] }, { throwOnError: true })

  async function follow(signal: AbortSignal) {
    while (!signal.aborted) {
      try {
        const changes = await api.changes(mark, signal)
        if (signal.aborted) return
        // The lists come before the next wait, so many changes at once don't load them all the time.
        await Promise.all(changes.lists.map(load))
        // Something may have started over in the meantime.
        if (signal.aborted) return
        mark = changes.mark
      } catch {
        if (signal.aborted) return
        // A list that failed to load may have been told of already.
        mark = undefined
        await new Promise((resolve) => setTimeout(resolve, retryAfter))
      }
    }
  }

  // Whoever calls onChange while the page is set up is then part of the first request.
  onMounted(() =>
    watch(
      [listening, starts],
      ([isListening], _, onCleanup) => {
        if (!isListening) return
        const following = new AbortController()
        onCleanup(() => following.abort())
        void follow(following.signal)
      },
      { immediate: true },
    ),
  )

  return { onChange }
}
