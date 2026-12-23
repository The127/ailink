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
})
