// Most file systems take 255 bytes. This leaves space for the ending, and for what
// a browser adds when there is such a file already.
const mostBytes = 200

// Windows doesn't take these names, whatever comes after a dot.
const reserved = /^(?:con|prn|aux|nul|com\d|lpt\d)(?=\.|$)/i

// The name of a room can hold any character, so what no file name can hold becomes
// a hyphen, like what shows as nothing or turns the direction of the text.
export function exportFileName(roomName: string): string {
  const safe = roomName
    .replace(/[\p{C}\p{Zl}\p{Zp}<>:"/\\|?*]+/gu, '-')
    .replace(/\s+/g, ' ')
    .replace(/^[\s.-]+/, '')
  const name = shorten(safe).replace(/[\s.-]+$/, '').replace(reserved, '$&-room')
  return `${name || 'room'}.md`
}

function shorten(name: string): string {
  let bytes = 0
  let short = ''
  for (const character of name) {
    bytes += new TextEncoder().encode(character).length
    if (bytes > mostBytes) break
    short += character
  }
  return short
}
