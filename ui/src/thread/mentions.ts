import { ownerOf } from '../api'

export interface Piece {
  text: string
  mention?: 'mine' | 'other'
}

const escaped = (name: string) => name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

// Finds where the text mentions the names, to highlight them. Which names a
// message mentions is up to the server, see wire.MentionedIn.
export function splitMentions(text: string, names: string[], me: string): Piece[] {
  if (names.length === 0) return [{ text }]
  // The longest first, because one name can be the start of another.
  const longestFirst = [...names].sort((a, b) => b.length - a.length)
  const mention = new RegExp(`(?<=^|\\s)(@(?:${longestFirst.map(escaped).join('|')}))`)

  return text
    .split(mention)
    .map((part, i): Piece => {
      // split puts what the pattern captured at the odd places.
      if (i % 2 === 0) return { text: part }
      return { text: part, mention: ownerOf(part.slice(1)) === me ? 'mine' : 'other' }
    })
    .filter((piece) => piece.text !== '')
}
