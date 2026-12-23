import { useMutation } from '@tanstack/vue-query'
import type { Ref } from 'vue'
import { useApi } from '../api'

// What these two write shows up through useThread, so there is nothing to read again.

export function usePostMessage(roomId: Ref<string>) {
  const api = useApi()
  return useMutation({ mutationFn: (text: string) => api.post(roomId.value, text) })
}

export function useApproveQuestion(roomId: Ref<string>) {
  const api = useApi()
  return useMutation({
    mutationFn: ({ messageId, agent }: { messageId: string; agent: string }) => api.approve(roomId.value, messageId, agent),
  })
}
