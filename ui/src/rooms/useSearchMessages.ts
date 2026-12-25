import { useMutation } from '@tanstack/vue-query'
import { onScopeDispose } from 'vue'
import { useApi } from '../api'

// It only knows the latest search. Starting another one, or leaving, cancels the
// one that runs, so that the server doesn't go on for nobody.
export function useSearchMessages() {
  const api = useApi()
  let running = new AbortController()
  onScopeDispose(() => running.abort())
  return useMutation({
    mutationFn: (text: string) => {
      running.abort()
      running = new AbortController()
      return api.searchMessages(text, running.signal)
    },
    // The text and what was found can be secret, so they don't outlive the dialog.
    gcTime: 0,
  })
}
