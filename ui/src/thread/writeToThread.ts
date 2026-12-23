import { useMutation } from '@tanstack/vue-query'
import type { Ref } from 'vue'
import { useApi } from '../api'

// The message shows up through useThread, so there is nothing to read again.
export function usePostMessage(roomId: Ref<string>) {
  const api = useApi()
  return useMutation({ mutationFn: (text: string) => api.post(roomId.value, text) })
}

// The text goes away through useThread too.
export function useDeleteMessage(roomId: Ref<string>, onDeleted: () => void) {
  const api = useApi()
  return useMutation({ mutationFn: (messageId: string) => api.deleteMessage(roomId.value, messageId), onSuccess: onDeleted })
}
