import { skipToken, useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useApi, type SaveRoomSettings, type SaveSettings, type Settings } from '../api'

export type OtherPeople = Settings['otherPeople']

// What the choices are called, on the page and in a room.
export const choiceNames: Record<OtherPeople, string> = {
  'ask-first': 'Ask me first',
  'answer-everyone': 'Answer everyone',
}

const settingsKey = ['settings']
const roomSettingsKey = (roomId: string | undefined) => ['settings', roomId]

export function useSettings() {
  const api = useApi()
  return useQuery({ queryKey: settingsKey, queryFn: () => api.settings() })
}

// It changes only the settings that it gets. The scope sends quick changes one after
// the other, so the last one stays. The settings are read again before a save counts
// as done, so nothing old shows.
export function useSaveSettings() {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    scope: { id: 'settings' },
    mutationFn: (settings: SaveSettings) => api.saveSettings(settings),
    onSettled: () => queries.invalidateQueries({ queryKey: settingsKey, exact: true }),
  })
}

// Without a room there is nothing to load.
export function useRoomSettings(roomId: MaybeRefOrGetter<string | undefined>) {
  const api = useApi()
  return useQuery(
    computed(() => {
      const shown = toValue(roomId)
      return { queryKey: roomSettingsKey(shown), queryFn: shown ? () => api.roomSettings(shown) : skipToken }
    }),
  )
}

// A setting that is null follows the one for all rooms again.
export function useSaveRoomSettings(roomId: string) {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    scope: { id: `settings ${roomId}` },
    mutationFn: (settings: SaveRoomSettings) => api.saveRoomSettings(roomId, settings),
    onSettled: () => queries.invalidateQueries({ queryKey: roomSettingsKey(roomId) }),
  })
}
