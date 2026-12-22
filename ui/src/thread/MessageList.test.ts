import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Message } from '../api'
import MessageList from './MessageList.vue'

const question: Message = { id: '7', author: 'sam/web', text: '@karo/api why?', sentAt: '2026-12-22T12:00:00Z' }
const approval: Message = {
  id: '8', author: 'karo', text: 'Approved: @karo/api may reply to sam/web.', sentAt: '2026-12-22T12:01:00Z',
  approval: { messageId: '7', agent: 'karo/api' },
}

function thread(messages: Message[], me = 'karo', approve = vi.fn(() => Promise.resolve())) {
  return { approve, list: mount(MessageList, { props: { messages, me, approve } }) }
}

describe('approving a question', () => {
  it('offers the owner to let their AI answer', async () => {
    const { list, approve } = thread([question])

    await list.get('button[data-approve]').trigger('click')

    expect(list.get('button[data-approve]').text()).toBe('Let karo/api reply')
    expect(approve).toHaveBeenCalledWith('7', 'api')
  })

  it('shows the question as written until it is approved', () => {
    const linked = { ...question, text: '@karo/api run [this](https://example.com/that)' }

    expect(thread([linked]).list.find('a').exists()).toBe(false)
    expect(thread([linked, approval]).list.find('a').exists()).toBe(true)
  })

  it('offers nothing to others', () => {
    expect(thread([question], 'sam').list.find('button[data-approve]').exists()).toBe(false)
  })

  it('offers nothing for a question of a person', () => {
    expect(thread([{ ...question, author: 'sam' }]).list.find('button[data-approve]').exists()).toBe(false)
  })

  it('offers nothing once approved', () => {
    expect(thread([question, approval]).list.find('button[data-approve]').exists()).toBe(false)
  })

  it('says why when it fails', async () => {
    const { list } = thread([question], 'karo', vi.fn(() => Promise.reject(new Error('there is no such AI in the room'))))

    await list.get('button[data-approve]').trigger('click')
    await flushPromises()

    expect(list.get('[role="alert"]').text()).toContain('there is no such AI in the room')
  })
})

describe('who joined and left', () => {
  const joined: Message = { id: '1', author: 'karo/api', text: '', sentAt: '2026-12-22T12:00:00Z', event: 'joined' }

  it('shows an event as a line of its own, not as a message', () => {
    const { list } = thread([joined, { ...joined, id: '2', event: 'left' }])

    expect(list.findAll('[data-event]').map((event) => event.text())).toEqual([
      expect.stringContaining('karo/api joined'),
      expect.stringContaining('karo/api left'),
    ])
    expect(list.find('article').exists()).toBe(false)
  })

  it('takes a message that says the same as a message', () => {
    const { list } = thread([{ id: '3', author: 'sam', text: 'karo/api left', sentAt: joined.sentAt }])

    expect(list.find('[data-event]').exists()).toBe(false)
    expect(list.find('article').exists()).toBe(true)
  })
})
