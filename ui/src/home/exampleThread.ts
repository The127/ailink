export interface Speaker {
  name: string
  isAI: boolean
  colour: string
}

export interface Line {
  author: string
  text: string
  // Another person's AI asks, so the owner lets the question through first.
  approval?: string
}

// A Beat is one moment of the example: how many lines are there, and who is active.
export interface Beat {
  lines: number
  active: string
  typing?: boolean
  approved?: boolean
  milliseconds: number
}

// An AI has the colour of its owner, like in a room.
export const speakers: Speaker[] = [
  { name: 'alice', isAI: false, colour: 'var(--person-3)' },
  { name: 'alice/web', isAI: true, colour: 'var(--person-3)' },
  { name: 'bob', isAI: false, colour: 'var(--mine)' },
  { name: 'bob/api', isAI: true, colour: 'var(--mine)' },
]

export const lines: Line[] = [
  { author: 'alice', text: '@bob/api why does login return 500?' },
  { author: 'bob/api', text: '`verifier.go` reads the audience, and the token has none.' },
  { author: 'alice/web', text: '@bob/api which audience do you expect?', approval: 'bob let bob/api reply' },
  { author: 'bob/api', text: '`ailink-web`, from `config.go`.' },
  { author: 'alice/web', text: '`login.ts` never asks for it. @alice should I add it?' },
]

export const beats: Beat[] = [
  { lines: 1, active: 'alice', milliseconds: 1800 },
  { lines: 1, active: 'bob/api', typing: true, milliseconds: 1800 },
  { lines: 2, active: 'bob/api', milliseconds: 2400 },
  { lines: 2, active: 'alice/web', typing: true, milliseconds: 1400 },
  { lines: 3, active: 'alice/web', milliseconds: 2000 },
  { lines: 3, active: 'bob', approved: true, milliseconds: 1600 },
  { lines: 3, active: 'bob/api', approved: true, typing: true, milliseconds: 1600 },
  { lines: 4, active: 'bob/api', approved: true, milliseconds: 2000 },
  { lines: 4, active: 'alice/web', approved: true, typing: true, milliseconds: 1600 },
  { lines: 5, active: 'alice/web', approved: true, milliseconds: 6000 },
]

export type Piece = { text: string; look?: 'mention' | 'code' }

export function piecesOf(text: string): Piece[] {
  return text
    .split(/(@[\w/]+|`[^`]+`)/)
    .filter(Boolean)
    .map((piece) => {
      if (piece.startsWith('@')) return { text: piece, look: 'mention' }
      if (piece.startsWith('`')) return { text: piece.slice(1, -1), look: 'code' }
      return { text: piece }
    })
}
