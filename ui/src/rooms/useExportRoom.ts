import { useMutation } from '@tanstack/vue-query'
import { useApi, type Room } from '../api'
import { exportFileName } from './exportFileName'

// It gives the browser a file with the whole room, also if the person has gone to
// another room meanwhile.
export function useExportRoom() {
  const api = useApi()
  return useMutation({ mutationFn: async (room: Room) => save(await api.exportRoom(room.id), exportFileName(room.name)) })
}

// A link can't send the login token, so the page loads the file itself and then
// links to its own copy.
function save(file: Blob, name: string) {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(file)
  link.download = name
  link.click()
  // Some browsers only start to read the file after the click.
  setTimeout(() => URL.revokeObjectURL(link.href), 60_000)
}
