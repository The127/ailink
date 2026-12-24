import { useIsMutating, useMutation } from '@tanstack/vue-query'
import { computed, inject, type InjectionKey, type Ref } from 'vue'
import { useApi } from '../api'
import type { DraftImage } from './drafts'
import { toNewImage } from './images'

export interface Sending {
  text: string
  // The ID of the message that this one answers.
  replyTo?: string
  images: DraftImage[]
}

// The message shows up through useThread, so there is nothing to read again.
// Both busy and onSent hold for the room, also when you left it while a message
// was being sent.
export function usePostMessage(roomId: Ref<string>, onSent: (sent: Sending) => void) {
  const api = useApi()
  const mutationKey = computed(() => ['post', roomId.value])
  const { mutate: send, error } = useMutation({
    mutationKey,
    mutationFn: async ({ text, replyTo, images }: Sending) => {
      const room = roomId.value
      return api.post(room, text, replyTo, await Promise.all(images.map(toNewImage)))
    },
    onSuccess: (_, sent) => onSent(sent),
  })
  const sending = useIsMutating({ mutationKey })
  return { send, error, busy: computed(() => sending.value > 0) }
}

// The room whose thread is shown, for what is deep inside it.
export const roomIdKey: InjectionKey<Readonly<Ref<string>>> = Symbol('roomId')

// Picks one of the choices that my AI offers. The answer shows up through useThread.
export function useChoose() {
  const api = useApi()
  const roomId = inject(roomIdKey)
  return useMutation({
    mutationFn: ({ messageId, choice }: { messageId: string; choice: string }) => {
      if (!roomId) throw new Error('there is no room to answer in')
      return api.choose(roomId.value, messageId, choice)
    },
  })
}

// The text goes away through useThread too.
export function useDeleteMessage(roomId: Ref<string>, onDeleted: () => void) {
  const api = useApi()
  return useMutation({ mutationFn: (messageId: string) => api.deleteMessage(roomId.value, messageId), onSuccess: onDeleted })
}
