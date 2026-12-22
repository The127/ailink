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
