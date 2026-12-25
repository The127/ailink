import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useApi } from '../api'

const roomsKey = ['rooms']

// The list is read again and again, so that rooms others open or close show up.
export function useRooms() {
  const api = useApi()
  return useQuery({ queryKey: roomsKey, queryFn: () => api.rooms(), refetchInterval: 5000 })
}

// Reads the list again now, for when something in it was read.
export function useReadRoomsAgain() {
  const queries = useQueryClient()
  return () => queries.invalidateQueries({ queryKey: roomsKey })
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

// It is done once the list has the room's new name. The list is read again also
// after a failure, because someone else may have renamed the room.
export function useRenameRoom() {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: ({ roomId, name, seenName }: { roomId: string; name: string; seenName: string }) => api.renameRoom(roomId, name, seenName),
    onSettled: () => queries.invalidateQueries({ queryKey: roomsKey }),
  })
}

// It closes the room or opens it again, and is done once the list says so. The
// list is read again also after a failure, because the room may have changed.
export function useCloseRoom() {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: ({ roomId, closed }: { roomId: string; closed: boolean }) => (closed ? api.closeRoom(roomId) : api.reopenRoom(roomId)),
    onSettled: () => queries.invalidateQueries({ queryKey: roomsKey }),
  })
}
