import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useApi } from '../api'

const roomsKey = ['rooms']

// The list is read again and again, so that rooms others open show up.
export function useRooms() {
  const api = useApi()
  return useQuery({ queryKey: roomsKey, queryFn: () => api.rooms(), refetchInterval: 5000 })
}

// It is done once the list holds the new room, so that the room can be shown.
export function useOpenRoom() {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: (name: string) => api.openRoom(name),
    onSuccess: () => queries.invalidateQueries({ queryKey: roomsKey }),
  })
}
