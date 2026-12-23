import { isAgentName, ownerOf } from '../api'

export interface Piece {
  text: string
  mention?: 'mine' | 'other'
}

// A mention is an @ at the start or after a space, so mail addresses don't count.
// A username can hold dots, but a dot after a person's name ends the sentence.
// Only the whole name counts, as in wire.Mentions on the server.
const agentMention = /[\w.-]+\/[\w-]+(?![\w/-])/
const personMention = /[\w-]+(?:\.+[\w-]+)*(?!\.*[\w/-])/
const mentionPattern = new RegExp(`(?<=^|\\s)(@(?:${agentMention.source}|${personMention.source}))`)

export function splitMentions(text: string, me: string): Piece[] {
  return text
    .split(mentionPattern)
    .map((part, i): Piece => {
      // split puts what the pattern captured at the odd places.
      if (i % 2 === 0) return { text: part }
      return { text: part, mention: ownerOf(part.slice(1)) === me ? 'mine' : 'other' }
    })
    .filter((piece) => piece.text !== '')
}

// The AIs of `me` that another AI asks in this text. The server decides whether
// such an AI is in the room.
export function askedOfMine(author: string, text: string, me: string): string[] {
  if (!isAgentName(author)) return []
  const names = splitMentions(text, me)
    .filter((piece) => piece.mention === 'mine')
    .map((piece) => piece.text.slice(1))
    .filter((name) => isAgentName(name) && name !== author)
  return [...new Set(names)]
}
