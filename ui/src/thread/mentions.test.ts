import { describe, expect, it } from 'vitest'
import { splitMentions } from './mentions'

describe('splitMentions', () => {
  it('marks the names that the server found', () => {
    expect(splitMentions('hi @sam and @karo/api.', ['sam', 'karo/api'], 'karo')).toEqual([
      { text: 'hi ' },
      { text: '@sam', mention: 'other' },
      { text: ' and ' },
      { text: '@karo/api', mention: 'mine' },
      { text: '.' },
    ])
  })

  it('marks nothing that the server did not find', () => {
    expect(splitMentions('hi @sam', [], 'karo')).toEqual([{ text: 'hi @sam' }])
  })

  it('takes the whole name when another one starts the same', () => {
    expect(splitMentions('@karo/api-2', ['karo/api', 'karo/api-2'], 'karo')).toEqual([{ text: '@karo/api-2', mention: 'mine' }])
  })

  it('takes a dot in a name as a dot', () => {
    expect(splitMentions('@karo.k @karoxk', ['karo.k'], 'karo.k')).toEqual([{ text: '@karo.k', mention: 'mine' }, { text: ' @karoxk' }])
  })
})
