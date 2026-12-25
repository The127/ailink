import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import type { Ref } from 'vue'
import { useApi } from '../api'

const membersKey = (roomId: string) => ['members', roomId]

// The list is read again and again, so that people who join or leave show up.
export function useMembers(roomId: string) {
  const api = useApi()
  return useQuery({ queryKey: membersKey(roomId), queryFn: () => api.members(roomId), refetchInterval: 5000 })
}

// Unless told to invite them anyway, it first looks whether anyone with that name has
// used ailink. If not, it invites nobody and its result is false.
export function useInvitePerson(roomId: Ref<string>, onInvited: () => void) {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: async ({ username, anyway }: { username: string; anyway: boolean }) => {
      if (!anyway && !(await api.checkUsername(username)).hasUsedAilink) return false
      await api.invitePerson(roomId.value, username)
      return true
    },
    onSuccess: (invited) => {
      if (invited) onInvited()
    },
    // It stays pending until the list is there. If nobody was invited, that would only
    // hold up the answer to the question whether to invite them anyway.
    onSettled: (invited) => (invited === false ? undefined : queries.invalidateQueries({ queryKey: membersKey(roomId.value) })),
  })
}

// The list is read again also after a failure, because the person may be gone already.
export function useRemoveMember(roomId: Ref<string>, onRemoved: (memberId: string) => void) {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: (memberId: string) => api.removeMember(roomId.value, memberId),
    onSuccess: (_, memberId) => onRemoved(memberId),
    onSettled: () => queries.invalidateQueries({ queryKey: membersKey(roomId.value) }),
  })
}

export function useHandOverRoom(roomId: Ref<string>, onHandedOver: () => void) {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: (memberId: string) => api.handOverRoom(roomId.value, memberId),
    onSuccess: onHandedOver,
    onSettled: () => queries.invalidateQueries({ queryKey: membersKey(roomId.value) }),
  })
}

export function useTakeOverRoom(roomId: Ref<string>, onTakenOver: () => void) {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: () => api.takeOverRoom(roomId.value),
    onSuccess: onTakenOver,
    onSettled: () => queries.invalidateQueries({ queryKey: membersKey(roomId.value) }),
  })
}

// It reads nothing again, because nobody is in the room anymore.
export function useDeleteRoom(onDeleted: (roomId: string) => void) {
  const api = useApi()
  return useMutation({ mutationFn: (roomId: string) => api.deleteRoom(roomId), onSuccess: (_, roomId) => onDeleted(roomId) })
}
