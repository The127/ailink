import { describe, expect, it } from 'vitest'
import { splitMentions } from './mentions'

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
})
