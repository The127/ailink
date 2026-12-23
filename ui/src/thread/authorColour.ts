import { ownerOf } from '../api'
import { personColour } from '../design'

// An AI writes in its owner's colour.
export function authorColour(author: string, me: string): string {
  return personColour(ownerOf(author), me)
}
