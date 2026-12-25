import type { OwnImage } from '../api'

// The server counts a megabyte like this too.
const kilobyte = 1024
const megabyte = 1024 * kilobyte

export function sizeText(bytes: number): string {
  if (bytes < megabyte) return `${Math.ceil(bytes / kilobyte)} KB`
  return `${Number((bytes / megabyte).toFixed(1))} MB`
}

export const dayText = (time: string) => new Date(time).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })

export const nameOf = (image: OwnImage) => image.description || 'image without a description'

// The server doesn't name a room that I left.
export const placeOf = (image: OwnImage) => (image.roomName === undefined ? 'In a room that you left' : `In ${image.roomName}`)
