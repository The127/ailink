import { useIsMutating, useMutation } from '@tanstack/vue-query'
import { computed, type Ref } from 'vue'
import { useApi } from '../api'

// The message shows up through useThread, so there is nothing to read again.
// Both busy and onSent hold for the room, also when you left it while a message
// was being sent.
export function usePostMessage(roomId: Ref<string>, onSent: (text: string) => void) {
  const api = useApi()
  const mutationKey = computed(() => ['post', roomId.value])
  const { mutate: send, error } = useMutation({
    mutationKey,
    mutationFn: (text: string) => api.post(roomId.value, text),
    onSuccess: (_, text) => onSent(text),
  })
  const sending = useIsMutating({ mutationKey })
  return { send, error, busy: computed(() => sending.value > 0) }
}

// The text goes away through useThread too.
export function useDeleteMessage(roomId: Ref<string>, onDeleted: () => void) {
  const api = useApi()
  return useMutation({ mutationFn: (messageId: string) => api.deleteMessage(roomId.value, messageId), onSuccess: onDeleted })
}
