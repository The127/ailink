import { describe, expect, it } from 'vitest'
import { agentFullName, isAgentName, nameWithoutOwner, ownerOf } from './agentName'

describe('agentName', () => {
  it('calls an AI by its owner and its name', () => {
    expect(agentFullName({ owner: 'karo', name: 'api' })).toBe('karo/api')
  })

  it.each([
    ['karo/api', true],
    ['karo', false],
  ])('tells whether %s is an AI', (personOrAgent, isAgent) => {
    expect(isAgentName(personOrAgent)).toBe(isAgent)
  })

  it.each(['karo/api', 'karo'])('finds the person behind %s', (personOrAgent) => {
    expect(ownerOf(personOrAgent)).toBe('karo')
  })

  it('takes the owner off the name of an AI', () => {
    expect(nameWithoutOwner('karo/api')).toBe('api')
  })
})
