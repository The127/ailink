import { onScopeDispose, ref } from 'vue'
import type { Api, Room } from '../api'

const refreshEvery = 5000

// The list is read again and again, so that rooms others open show up.
export function useRooms(api: Pick<Api, 'rooms' | 'openRoom'>) {
  const rooms = ref<Room[]>([])
  const loaded = ref(false)

  async function refresh() {
    try {
      rooms.value = await api.rooms()
      loaded.value = true
    } catch {
      // The next round tries again, and the thread says when the server is gone.
    }
  }

  async function open(name: string) {
    const room = await api.openRoom(name)
    await refresh()
    return room
  }

  void refresh()
  const timer = setInterval(() => void refresh(), refreshEvery)
  onScopeDispose(() => clearInterval(timer))

  return { rooms, loaded, open }
}
