import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import type { Ref } from 'vue'
import { useApi } from '../api'

const membersKey = (roomId: string) => ['members', roomId]

// The list is read again and again, so that people who join or leave show up.
export function useMembers(roomId: string) {
  const api = useApi()
  return useQuery({ queryKey: membersKey(roomId), queryFn: () => api.members(roomId), refetchInterval: 5000 })
}

export function useInvitePerson(roomId: Ref<string>, onInvited: () => void) {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: (username: string) => api.invitePerson(roomId.value, username),
    onSuccess: onInvited,
    onSettled: () => queries.invalidateQueries({ queryKey: membersKey(roomId.value) }),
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
