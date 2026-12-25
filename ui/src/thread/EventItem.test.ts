import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import EventItem from './EventItem.vue'

describe('EventItem', () => {
  it.each(['joined', 'left'] as const)('says once that who %s is an AI', (event) => {
    const message = { id: '1', author: 'karo/api', text: '', sentAt: '2026-12-22T12:00:00Z', event }

    const item = mount(EventItem, { props: { message, me: 'karo' } })

    expect(item.findAll('[role="img"][aria-label="AI"]')).toHaveLength(1)
  })

  it.each([
    ['manages', 'sam manages the room now'],
    ['took-over', 'sam took over the room'],
    ['renamed', 'sam renamed the room'],
  ] as const)('says in words what %s means', (event, words) => {
    const message = { id: '1', author: 'sam', text: '', sentAt: '2026-12-22T12:00:00Z', event }

    const item = mount(EventItem, { props: { message, me: 'karo' } })

    expect(item.text()).toContain(words)
  })
})
