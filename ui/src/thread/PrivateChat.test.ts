import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Agent, Api, Message } from '../api'
import { withApi } from '../api/withApi'
import { forgetDrafts } from './drafts'
import PrivateChat from './PrivateChat.vue'

const agent: Agent = { id: 'a1', owner: 'karo', name: 'api', connected: true }
const message = (id: string, author: string, text: string): Message => ({ id, author, text, sentAt: '2026-12-22T12:00:00Z' })

function open(more: Partial<Api> = {}, shown = agent) {
  const api = {
    privateHistory: vi.fn(() => Promise.resolve({ messages: [message('1', 'karo', 'between us'), message('2', 'karo/api', 'only for you')], hasOlder: false })),
    privateMessages: vi.fn(() => new Promise<Message[]>(() => {})),
    postPrivately: vi.fn(() => Promise.resolve(message('3', 'karo', 'go on'))),
    markPrivateRead: vi.fn(() => Promise.resolve(undefined)),
    ...more,
  } as Partial<Api>
  return { api, chat: mount(PrivateChat, { props: { roomId: 'r1', agent: shown, me: 'karo' }, global: withApi(api) }) }
}

afterEach(forgetDrafts)

describe('a private chat', () => {
  it('shows what the two said, and nothing to do with it that only a room has', async () => {
    const { chat, api } = open()
    await flushPromises()

    expect(chat.findAll('article')).toHaveLength(2)
    expect(chat.text()).toContain('only for you')
    expect(chat.text()).not.toContain('Reply')
    expect(chat.text()).not.toContain('Delete')
    expect(api.privateHistory).toHaveBeenCalledWith('r1', 'a1', '', expect.anything())
    chat.unmount()
  })

  it('marks the newest message as read once', async () => {
    const { chat, api } = open()
    await flushPromises()
    await chat.get('[role="log"]').trigger('scroll')

    expect(api.markPrivateRead).toHaveBeenCalledExactlyOnceWith('r1', 'a1', '2')
    chat.unmount()
  })

  it('sends to the AI on Enter, and not to the room', async () => {
    const post = vi.fn()
    const { chat, api } = open({ post })
    await chat.get('textarea').setValue('go on')

    await chat.get('textarea').trigger('keydown', { key: 'Enter' })
    await flushPromises()

    expect(api.postPrivately).toHaveBeenCalledExactlyOnceWith('r1', 'a1', 'go on')
    expect(post).not.toHaveBeenCalled()
    expect(chat.get('textarea').element.value).toBe('')
    chat.unmount()
  })

  it('keeps what you wrote when it could not be sent', async () => {
    const { chat } = open({ postPrivately: () => Promise.reject(new Error('offline')) })
    await chat.get('textarea').setValue('go on')

    await chat.get('form').trigger('submit')
    await flushPromises()

    expect(chat.get('[role="alert"]').text()).toBe("Your message wasn't sent: offline")
    expect(chat.get('textarea').element.value).toBe('go on')
    chat.unmount()
  })

  it('says that an AI that is not connected gets it later', async () => {
    const { chat } = open({}, { ...agent, connected: false })

    expect(chat.text()).toContain("karo/api isn't connected. It gets your messages when it's back.")
    chat.unmount()
  })
})
