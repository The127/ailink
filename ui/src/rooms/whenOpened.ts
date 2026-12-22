import type { Room } from '../api'

export function whenOpened(room: Room): string {
  const day = new Date(room.openedAt).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
  return `Opened by ${room.openedBy}, ${day}`
}
