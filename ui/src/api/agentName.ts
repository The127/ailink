import type { Agent } from './generated'

// The server calls an AI "owner/name", like "karo/api", and a person by their
// username alone. A message's author can be either.
const separator = '/'

export function agentFullName({ owner, name }: Pick<Agent, 'owner' | 'name'>): string {
  return `${owner}${separator}${name}`
}

export function isAgentName(personOrAgent: string): boolean {
  return personOrAgent.includes(separator)
}

// The owner of an AI. A person stands for themselves.
export function ownerOf(personOrAgent: string): string {
  return personOrAgent.split(separator)[0]
}

// The name that an owner gave their AI, like "api" for "karo/api".
export function nameWithoutOwner(fullName: string): string {
  return fullName.split(separator)[1]
}
