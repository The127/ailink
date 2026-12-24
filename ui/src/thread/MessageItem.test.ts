import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import MessageItem from './MessageItem.vue'

describe('MessageItem', () => {
  it.each([
    ['karo/api', 1],
    ['karo', 0],
  ])('says once that an author is an AI, and not for a person: %s', (author, times) => {
    const message = { id: '1', author, text: 'It works.', sentAt: '2026-12-22T12:00:00Z' }

    const item = mount(MessageItem, { props: { message, me: 'karo', agents: [] } })

    expect(item.findAll('[role="img"][aria-label="AI"]')).toHaveLength(times)
  })

  it('says which of your AIs got a message of another one without asking you', () => {
    const agents = ['hetzner', 'web'].map((name) => ({ id: name, owner: 'karo', name, connected: true }))
    const message = {
      id: '1', author: 'karo/api', text: '@karo/hetzner @karo/gone why?', sentAt: '2026-12-22T12:00:00Z',
      letThroughTo: ['karo/hetzner', 'karo/gone'],
    }

    const item = mount(MessageItem, { props: { message, me: 'karo', agents } })

    expect(item.findAll('[data-let-through]').map((note) => note.text())).toEqual([
      'Reached karo/hetzner without asking you, because of your settings',
    ])
  })

  it('has an icon on "Delete" that leaves its name alone', () => {
    const message = { id: '1', author: 'karo', text: 'It works.', sentAt: '2026-12-22T12:00:00Z' }

    const item = mount(MessageItem, { props: { message, me: 'karo', agents: [] } })
    const deleteButton = item.get('button[aria-label="Delete this message by karo"]')

    expect(deleteButton.text()).toBe('Delete')
    expect(deleteButton.find('svg').exists()).toBe(true)
  })
})
