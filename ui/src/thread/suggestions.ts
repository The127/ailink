import { agentFullName, type Agent } from '../api'

export interface Suggestion {
  name: string
  connected: boolean
}

// The @ and what follows it, up to the caret. It starts a mention under the
// same rule as in mentions.ts, so mail addresses don't count.
export function mentionAt(text: string, caret: number): { start: number; typed: string } | undefined {
  const found = /(?<=^|\s)@([^\s@]*)$/.exec(text.slice(0, caret))
  return found ? { start: found.index, typed: found[1] } : undefined
}

// The AIs whose full name or session name starts with what was typed. The ones
// that are listening come first.
export function suggestionsFor(agents: Agent[], typed: string): Suggestion[] {
  const start = typed.toLowerCase()
  const found = agents
    .filter((agent) => agentFullName(agent).toLowerCase().startsWith(start) || agent.name.startsWith(start))
    .map((agent) => ({ name: agentFullName(agent), connected: agent.connected }))
    .sort((a, b) => Number(b.connected) - Number(a.connected) || a.name.localeCompare(b.name))
  // A name that is typed in full leaves nothing to suggest.
  return found.length === 1 && found[0].name.toLowerCase() === start ? [] : found
}

// Puts the whole name where the mention is, and the caret after its space.
export function insertName(text: string, mention: { start: number; typed: string }, name: string): { text: string; caret: number } {
  const { start, typed } = mention
  // After the caret, a dot only belongs to the name if the name goes on after it.
  const rest = text.slice(start + 1 + typed.length).replace(/^[\w/-]*(?:\.+[\w/-]+)*/, '')
  const space = rest.startsWith(' ') ? '' : ' '
  return { text: `${text.slice(0, start)}@${name}${space}${rest}`, caret: start + name.length + 2 }
}
