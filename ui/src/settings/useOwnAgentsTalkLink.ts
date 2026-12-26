import { computed, type Ref } from 'vue'
import { settingsAddress, useNarrowScreen } from '../design'
import { useRoomSettings } from './useSettings'

// Leads to what decides whether your AIs talk to each other in the room: the choice for
// the room if there is one, or else the one for every room. It is undefined until that
// is known.
export function useOwnAgentsTalkLink(roomId: Readonly<Ref<string | undefined>>) {
  const { data: inRoom } = useRoomSettings(roomId)
  const narrow = useNarrowScreen()

  return computed(() => {
    if (!inRoom.value) return undefined
    if (inRoom.value.ownAgentsTalk === undefined || inRoom.value.ownAgentsTalk === null) return { to: settingsAddress('own-agents-talk') }
    const to = { path: `/rooms/${roomId.value}`, query: { setting: 'own-agents-talk' } }
    // Going back closes the drawer. Beside the conversation nothing opens, so there is
    // nothing to go back from.
    return narrow.value ? { to: { ...to, query: { drawer: 'agents', ...to.query } } } : { to, replace: true }
  })
}
