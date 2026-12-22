export interface Piece {
  text: string
  mention?: 'mine' | 'other'
}

// A mention is an @ at the start or after a space, so mail addresses don't count.
const mentionPattern = /(?<=^|\s)(@[\w-]+(?:\/[\w-]+)?)/

export function splitMentions(text: string, me: string): Piece[] {
  return text
    .split(mentionPattern)
    .map((part, i): Piece => {
      // split puts what the pattern captured at the odd places.
      if (i % 2 === 0) return { text: part }
      const owner = part.slice(1).split('/')[0]
      return { text: part, mention: owner === me ? 'mine' : 'other' }
    })
    .filter((piece) => piece.text !== '')
}

// The AIs of `me` that another AI asks in this text. The server decides whether
// such an AI is in the room.
export function askedOfMine(author: string, text: string, me: string): string[] {
  if (!author.includes('/')) return []
  const names = splitMentions(text, me)
    .filter((piece) => piece.mention === 'mine')
    .map((piece) => piece.text.slice(1))
    .filter((name) => name.includes('/') && name !== author)
  return [...new Set(names)]
}
