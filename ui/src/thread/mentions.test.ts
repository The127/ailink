import { describe, expect, it } from 'vitest'
import examples from './mentionExamples.json'
import { askedOfMine, splitMentions } from './mentions'

describe('splitMentions', () => {
  it('marks mentions of people and their AIs', () => {
    expect(splitMentions('hi @sam and @karo/api.', 'karo')).toEqual([
      { text: 'hi ' },
      { text: '@sam', mention: 'other' },
      { text: ' and ' },
      { text: '@karo/api', mention: 'mine' },
      { text: '.' },
    ])
  })

  it('leaves mail addresses alone', () => {
    expect(splitMentions('admin@karo.gay', 'karo')).toEqual([{ text: 'admin@karo.gay' }])
  })

  it('marks a person with a dot in the name, but not the dot after it', () => {
    expect(splitMentions('ask @karo.k. Or @sam...', 'karo.k')).toEqual([
      { text: 'ask ' },
      { text: '@karo.k', mention: 'mine' },
      { text: '. Or ' },
      { text: '@sam', mention: 'other' },
      { text: '...' },
    ])
  })
})

// The server's tests read the same examples, because it decides what can be approved.
describe('askedOfMine', () => {
  it.each(examples)('agrees with the server on $name in $text', ({ text, name, mentioned }) => {
    const owner = name.split('/')[0]

    expect(askedOfMine('sam/web', text, owner).includes(name)).toBe(mentioned)
  })
})
