import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { effectScope, ref, shallowRef } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { Agent, Api, Message, PermissionRequest } from '../api'
import { withApi } from '../api/withApi'
import { forgetDrafts } from './drafts'
import { agreedBefore, FakeRecognition, installSpeech, removeSpeech } from './fakeRecognition'
import PrivateChat from './PrivateChat.vue'
import { useDictation } from './useDictation'

const agent: Agent = { id: 'a1', owner: 'karo', name: 'api', connected: true }
const message = (id: string, author: string, text: string): Message => ({ id, author, text, sentAt: '2026-12-22T12:00:00Z' })

const request: PermissionRequest = {
  id: 'p1', roomId: 'r1', agent: 'api', tool: 'Bash', description: 'List the files', arguments: '{ "command": "ls" }', argumentsComplete: true, askedAt: '2026-12-22T12:00:00Z',
}

function open(more: Partial<Api> = {}, shown = agent, permissionRequests: PermissionRequest[] = []) {
  const api = {
    privateHistory: vi.fn(() => Promise.resolve({ messages: [message('1', 'karo', 'between us'), message('2', 'karo/api', 'only for you')], hasOlder: false })),
    privateMessages: vi.fn(() => new Promise<Message[]>(() => {})),
    postPrivately: vi.fn(() => Promise.resolve(message('3', 'karo', 'go on'))),
    markPrivateRead: vi.fn(() => Promise.resolve(undefined)),
    ...more,
  } as Partial<Api>
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
  const { plugins, provide } = withApi(api)
  const chat = mount(PrivateChat, { props: { roomId: 'r1', agent: shown, me: 'karo', permissionRequests }, attachTo: document.body, global: { plugins: [...plugins, router], provide } })
  return { api, router, chat }
}

afterEach(forgetDrafts)

describe('a private chat', () => {
  it('shows what the two said, and nothing to do with it that only a room has', async () => {
    const { chat, api } = open()
    await flushPromises()

    expect(chat.findAll('article')).toHaveLength(2)
    expect(chat.text()).toContain('only for you')
    expect(chat.text()).not.toContain('Reply')
    expect(api.privateHistory).toHaveBeenCalledWith('r1', 'a1', '', expect.anything())
    chat.unmount()
  })

  it('marks the newest message as read once', async () => {
    const { chat, api } = open()
    await flushPromises()
    await chat.get('[role="log"]').trigger('scroll')

    expect(api.markPrivateRead).toHaveBeenCalledExactlyOnceWith('r1', 'a1', '2')
    expect(chat.emitted('read')).toHaveLength(1)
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

  describe('a command that waits for you', () => {
    const waitingFor = '[aria-label="Waiting for you"]'

    beforeEach(() => vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] }))
    afterEach(() => vi.useRealTimers())

    async function openAndSettle(permissionRequests: PermissionRequest[]) {
      const opened = open({ answerPermission: vi.fn(() => Promise.resolve() as Promise<never>) }, agent, permissionRequests)
      await flushPromises()
      vi.advanceTimersByTime(1000)
      await flushPromises()
      return opened
    }

    it('shows those of all your AIs in this room, and none of another room', async () => {
      const { chat } = await openAndSettle([request, { ...request, id: 'p2', agent: 'ci' }, { ...request, id: 'p3', agent: 'elsewhere', roomId: 'r2' }])

      expect(chat.findAll(`${waitingFor} li .who`).map((who) => who.text())).toEqual([
        'karo/api wants to use Bash on your machine, with this:',
        'karo/ci wants to use Bash on your machine, with this:',
      ])
      expect(chat.text()).not.toContain('karo/elsewhere')
      chat.unmount()
    })

    it('comes above the message box, and leaves the focus and the text there', async () => {
      const { chat } = await openAndSettle([])
      const box = chat.get('textarea')
      await box.setValue('half a sen')

      await chat.setProps({ permissionRequests: [request] })

      expect(chat.get(waitingFor).element.compareDocumentPosition(box.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
      expect(document.activeElement).toBe(box.element)
      expect(box.element.value).toBe('half a sen')
      chat.unmount()
    })

    it('is announced by a part of the page that was there before', async () => {
      const { chat } = await openAndSettle([])
      const status = chat.get('[role="status"]')
      expect(status.text()).toBe('')

      await chat.setProps({ permissionRequests: [request] })
      const first = status.get('span').element
      expect(status.text()).toBe('karo/api wants to use Bash on your machine. You can answer above the message box.')

      // The same words again are only announced if they are a new element.
      await chat.setProps({ permissionRequests: [{ ...request, id: 'p2' }] })
      expect(status.get('span').element).not.toBe(first)
      chat.unmount()
    })

    it('is part of what a screen reader says about the message box when the chat opens', async () => {
      const { chat } = await openAndSettle([request])

      const description = document.getElementById(chat.get('textarea').attributes('aria-describedby')!)

      expect(description?.textContent).toContain('karo/api wants to use Bash')
      chat.unmount()
    })

    it('can be answered without losing the text, and then the keyboard is in the conversation', async () => {
      const { chat, api } = await openAndSettle([request])
      await chat.get('textarea').setValue('half a sen')
      const allow = chat.findAll<HTMLButtonElement>('button').find((button) => button.text() === 'Allow once')!
      allow.element.focus()

      await allow.trigger('click')
      await chat.setProps({ permissionRequests: [] })
      await flushPromises()

      expect(api.answerPermission).toHaveBeenCalledExactlyOnceWith('p1', 'allow')
      expect(chat.find(waitingFor).exists()).toBe(false)
      expect(chat.get('textarea').element.value).toBe('half a sen')
      expect(document.activeElement).toBe(chat.get('[role="log"]').element)
      chat.unmount()
    })

    it('leaves the focus in the message box when it goes away by itself', async () => {
      const { chat } = await openAndSettle([request])

      await chat.setProps({ permissionRequests: [] })
      await flushPromises()

      expect(document.activeElement).toBe(chat.get('textarea').element)
      chat.unmount()
    })
  })

  describe('deleting a message', () => {
    beforeAll(() => {
      // The test browser can't show a dialog on top of the page.
      HTMLDialogElement.prototype.showModal ??= () => {}
    })

    const question = 'dialog dialog'

    async function openAndAsk(author: string, more: Partial<Api> = {}) {
      const opened = open({ deletePrivateMessage: vi.fn(() => Promise.resolve(undefined as never)), ...more })
      await flushPromises()
      await opened.chat.get(`button[aria-label="Delete this message by ${author}"]`).trigger('click')
      await flushPromises()
      const click = async (text: string) => {
        await opened.chat.findAll(`${question} button`).find((button) => button.text() === text)!.trigger('click')
        await flushPromises()
      }
      return { ...opened, click }
    }

    it.each([
      ['karo', '1', 'between us'],
      ['karo/api', '2', 'only for you'],
    ])('asks first, and then deletes what %s wrote in this chat only', async (author, id, text) => {
      const deleteMessage = vi.fn()
      const { chat, api, router, click } = await openAndAsk(author, { deleteMessage })
      expect(chat.get(question).text()).toContain(text)
      expect(chat.get(question).text()).toContain('Your AI may have read it already.')
      expect(api.deletePrivateMessage).not.toHaveBeenCalled()

      await click('Delete')

      expect(api.deletePrivateMessage).toHaveBeenCalledExactlyOnceWith('r1', 'a1', id)
      expect(deleteMessage).not.toHaveBeenCalled()
      expect(chat.find(question).exists()).toBe(false)
      expect(router.currentRoute.value.fullPath).toBe('/')
      expect(chat.emitted('close')).toBeUndefined()
      chat.unmount()
    })

    it('names the question by its own title and not by the one of the chat', async () => {
      const { chat } = await openAndAsk('karo')

      const titleId = chat.get(question).attributes('aria-labelledby')
      expect(chat.findAll('h2').filter((title) => title.attributes('id') === titleId).map((title) => title.text())).toEqual(['Delete this message?'])
      chat.unmount()
    })

    it('keeps the message on Cancel, and says why when deleting fails', async () => {
      const { chat, api, click } = await openAndAsk('karo', { deletePrivateMessage: vi.fn(() => Promise.reject(new Error('the server is down'))) })

      await click('Delete')
      expect(chat.get(`${question} [role="alert"]`).text()).toBe('Deleting failed: the server is down')
      await click('Cancel')

      expect(api.deletePrivateMessage).toHaveBeenCalledOnce()
      expect(chat.find(question).exists()).toBe(false)
      expect(chat.get('article').text()).toContain('between us')
      chat.unmount()
    })

    it('shows a deletion of another tab, and then offers no second one', async () => {
      const news = [[{ ...message('3', 'karo', ''), deletes: '1' }]]
      const { chat } = open({ privateMessages: vi.fn(() => (news.length ? Promise.resolve(news.shift()!) : new Promise<Message[]>(() => {}))) })
      await flushPromises()

      const [first] = chat.findAll('article')
      expect(chat.findAll('article')).toHaveLength(2)
      expect(first.text()).toContain('This message was deleted.')
      expect(first.find('button').exists()).toBe(false)
      expect(chat.text()).not.toContain('between us')
      chat.unmount()
    })
  })

  describe('dictation', () => {
    async function dictate() {
      installSpeech()
      agreedBefore('karo')
      const opened = open()
      await opened.chat.findAll('button').find((button) => button.text() === 'Dictate')!.trigger('click')
      await flushPromises()
      return opened
    }

    afterEach(removeSpeech)

    it("has no dictation button when the browser can't turn speech into words", () => {
      const { chat } = open()

      expect(chat.text()).not.toContain('Dictate')
      chat.unmount()
    })

    it('puts what you say into the draft and sends nothing by itself', async () => {
      const { chat, api } = await dictate()

      FakeRecognition.session.say('only between us')
      await flushPromises()

      expect(chat.get('textarea').element.value).toBe('only between us')
      expect(api.postPrivately).not.toHaveBeenCalled()
      chat.unmount()
    })

    it('stops when you send, and later words stay out of the box', async () => {
      // arrange
      const { chat } = await dictate()
      FakeRecognition.session.say('go on')

      // act
      await chat.get('form').trigger('submit')
      await flushPromises()
      FakeRecognition.session.say('go on again')

      // assert
      expect(FakeRecognition.session.aborts).toBe(1)
      expect(chat.get('textarea').element.value).toBe('')
      chat.unmount()
    })

    it('stops when the chat closes', async () => {
      const { chat } = await dictate()

      chat.unmount()

      expect(FakeRecognition.session.aborts).toBe(1)
    })

    it("stops the room's dictation when it opens", async () => {
      // arrange
      installSpeech()
      agreedBefore('karo')
      const room = effectScope()
      const dictation = room.run(() => useDictation(ref(''), shallowRef(null), 'karo'))!
      dictation.toggle()
      await flushPromises()

      // act
      const { chat } = open()

      // assert
      expect(FakeRecognition.session.aborts).toBe(1)
      chat.unmount()
      room.stop()
    })
  })
})
