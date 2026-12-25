import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useApi, type Settings } from '../api'

export type OtherPeople = Settings['otherPeople']

// What the choices are called, on the page and in a room.
export const choiceNames: Record<OtherPeople, string> = {
  'ask-first': 'Ask me first',
  'answer-everyone': 'Answer everyone',
}

const settingsKey = ['settings']
const roomSettingsKey = (roomId: string) => ['settings', roomId]

export function useSettings() {
  const api = useApi()
  return useQuery({ queryKey: settingsKey, queryFn: () => api.settings() })
}

// The scope sends quick changes one after the other, so the last one stays. The
// settings are read again before a save counts as done, so nothing old shows.
export function useSaveSettings() {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    scope: { id: 'settings' },
    mutationFn: (otherPeople: OtherPeople) => api.saveSettings({ otherPeople }),
    onSettled: () => queries.invalidateQueries({ queryKey: settingsKey, exact: true }),
  })
}

export function useSaveAutoModeWarning() {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    scope: { id: 'settings' },
    mutationFn: (hidden: boolean) => api.saveAutoModeWarning(hidden),
    onSettled: () => queries.invalidateQueries({ queryKey: settingsKey, exact: true }),
  })
}

export function useSaveOwnAgentsTalk() {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    scope: { id: 'settings' },
    mutationFn: (allowed: boolean) => api.saveOwnAgentsTalk(allowed),
    onSettled: () => queries.invalidateQueries({ queryKey: settingsKey, exact: true }),
  })
}

export function useSaveOwnAgentsTalkLimit() {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    scope: { id: 'settings' },
    mutationFn: (limit: number) => api.saveOwnAgentsTalkLimit(limit),
    onSettled: () => queries.invalidateQueries({ queryKey: settingsKey, exact: true }),
  })
}

export function useRoomSettings(roomId: string) {
  const api = useApi()
  return useQuery({ queryKey: roomSettingsKey(roomId), queryFn: () => api.roomSettings(roomId) })
}

// Without a choice, the room follows the settings for all rooms.
export function useSaveRoomSettings(roomId: string) {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    scope: { id: `settings ${roomId}` },
    mutationFn: async (otherPeople: OtherPeople | undefined) => {
      if (otherPeople) await api.saveRoomSettings(roomId, { otherPeople })
      else await api.clearRoomSettings(roomId)
    },
    onSettled: () => queries.invalidateQueries({ queryKey: roomSettingsKey(roomId) }),
  })
}

// It is a choice of its own, so it leaves alone who can ask the AIs in the room.
export function useSaveRoomOwnAgentsTalk(roomId: string) {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    scope: { id: `settings ${roomId}` },
    mutationFn: async (allowed: boolean | undefined) => {
      if (allowed === undefined) await api.clearRoomOwnAgentsTalk(roomId)
      else await api.saveRoomOwnAgentsTalk(roomId, allowed)
    },
    onSettled: () => queries.invalidateQueries({ queryKey: roomSettingsKey(roomId) }),
  })
}
