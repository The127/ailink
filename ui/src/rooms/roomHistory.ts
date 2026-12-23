import type { Room } from '../api'

const day = (time: string) => new Date(time).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })

export function whenOpened(room: Room): string {
  return `Opened by ${room.openedBy}, ${day(room.openedAt)}`
}

// It is empty for an open room.
export function whenClosed(room: Room): string {
  return room.closedAt ? `Closed by ${room.closedBy}, ${day(room.closedAt)}` : ''
}
