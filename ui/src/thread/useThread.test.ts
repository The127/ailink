import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'
import type { Api, History, Message } from '../api'
import { useThread } from './useThread'

const message = (id: string, text: string): Message => ({ id, author: 'sam', text, sentAt: '2026-12-22T14:00:00Z' })

const history = (hasOlder: boolean, ...ids: string[]): History => ({ hasOlder, messages: ids.map((id) => message(id, id)) })
const emptyRoom = () => Promise.resolve(history(false))

// Answers each read once from the list, then stays open like a long poll.
function fakeReads<Reply>(...replies: (Reply | Error)[]) {
  return vi.fn((_room: string, _messageId: string, signal: AbortSignal) => {
    const next = replies.shift()
    if (next instanceof Error) return Promise.reject(next)
    if (next) return Promise.resolve(next)
    return new Promise<Reply>((_, reject) => signal.addEventListener('abort', () => reject(new Error('aborted'))))
  })
}

function open(api: Parameters<typeof useThread>[0], room = ref('r1')) {
  const scope = effectScope()
  onTestFinished(() => scope.stop())
  const thread = scope.run(() => useThread(api, room))!
  return { ...thread, ids: () => [...thread.history.value, ...thread.news.value].map((shown) => shown.id) }
}

describe('useThread', () => {
  afterEach(() => vi.useRealTimers())

  it('collects news and asks for what comes after the last one', async () => {
    const messages = fakeReads([message('3', 'one')], [message('5', 'two')])

    const thread = open({ history: emptyRoom, messages })
    await flushPromises()

    expect(thread.news.value.map((shown) => shown.text)).toEqual(['one', 'two'])
    expect(messages.mock.calls.map((call) => call[1])).toEqual(['', '3', '5'])
  })

  it('starts with the newest part and waits for what comes after it', async () => {
    const messages = fakeReads<Message[]>()

    const thread = open({ history: fakeReads(history(true, '7', '8')), messages })
    await flushPromises()

    expect(thread.ids()).toEqual(['7', '8'])
    expect(thread.older.value).toBe('some')
    expect(messages.mock.calls.map((call) => call[1])).toEqual(['8'])
  })

  it('starts over in another room and stops reading the old one', async () => {
    const messages = fakeReads([message('1', 'old room')])
    const room = ref('r1')
    const thread = open({ history: emptyRoom, messages }, room)
    await flushPromises()

    room.value = 'r2'
    await nextTick()
    await flushPromises()

    expect(thread.ids()).toEqual([])
    expect(messages.mock.calls[1][2].aborted).toBe(true)
  })

  it('keeps the first unread message of when the room was opened, until the next room', async () => {
    const room = ref('r1')
    const parts = [{ ...history(true, '7', '8'), firstUnreadId: '5' }, history(false, '5', '6'), history(false, '9')]
    const thread = open({ history: fakeReads(...parts), messages: fakeReads() }, room)
    await flushPromises()
    expect(thread.firstUnreadId.value).toBe('5')

    await thread.loadOlder()
    expect(thread.firstUnreadId.value).toBe('5')

    room.value = 'r2'
    await flushPromises()
    expect(thread.ids()).toEqual(['9'])
    expect(thread.firstUnreadId.value).toBeUndefined()
  })

  it('drops the images of a deleted message', async () => {
    const withImage = { ...message('1', 'look'), images: [{ id: 'i1', description: 'the password' }] }

    const thread = open({ history: emptyRoom, messages: fakeReads([withImage], [{ ...message('2', ''), deletes: '1' }]) })
    await flushPromises()

    expect(thread.news.value[0]).toEqual({ id: '1', author: 'sam', sentAt: withImage.sentAt, text: '', deleted: true })
  })

  it('drops the choice of a deleted question too', async () => {
    const question = { ...message('1', 'which?'), choices: ['a', 'b'] }
    const answer = { ...message('2', '@karo/api a'), answer: { messageId: '1', choice: 'a' } }
    const deletion = { ...message('3', ''), deletes: '1' }

    const thread = open({ history: emptyRoom, messages: fakeReads([question, answer], [deletion]) })
    await flushPromises()

    expect(thread.news.value.slice(0, 2)).toEqual(['1', '2'].map((id) => ({ id, author: 'sam', sentAt: question.sentAt, text: '', deleted: true })))
  })

  it.each(['history', 'messages'] as const)('says that it lost the server and tries again when %s fails', async (failing) => {
    vi.useFakeTimers()
    const api = {
      history: failing === 'history' ? fakeReads(new Error('offline'), history(false, '1')) : fakeReads(history(false, '1')),
      messages: failing === 'messages' ? fakeReads(new Error('offline'), [message('2', 'back')]) : fakeReads([message('2', 'back')]),
    }
    const thread = open(api)
    await vi.advanceTimersByTimeAsync(0)
    expect(thread.lost.value).toBe(true)

    await vi.advanceTimersByTimeAsync(2000)

    expect(thread.lost.value).toBe(false)
    expect(thread.ids()).toEqual(['1', '2'])
  })
})

describe('a deletion', () => {
  const secret = 'hunter2'
  const deletion = (id: string, deletes: string): Message => ({ ...message(id, ''), deletes })
  const held = (thread: ReturnType<typeof open>) => JSON.stringify([thread.history.value, thread.news.value])

  it('takes the text out of what was loaded, and keeps who wrote it and when', async () => {
    const waitsFor = ['karo/api']
    const api = {
      history: fakeReads({ hasOlder: false, messages: [message('1', secret), message('2', 'kept')] }),
      messages: fakeReads([{ ...message('3', secret), mentions: [secret], waitsFor }], [deletion('4', '1')], [deletion('5', '3')]),
    }

    const thread = open(api)
    await flushPromises()

    expect(held(thread)).not.toContain(secret)
    expect(thread.history.value[0]).toEqual({ ...message('1', ''), deleted: true })
    expect(thread.history.value[1]).toEqual(message('2', 'kept'))
    expect(thread.news.value[0]).toEqual({ ...message('3', ''), deleted: true })
    expect(thread.newestId.value).toBe('5')
  })

  it('takes the text out of a quote of the choice when its question is deleted', async () => {
    const question = { ...message('1', 'Which way?'), choices: ['a', 'b'] }
    const answer = { ...message('2', '@karo/api a'), answer: { messageId: '1', choice: 'a' } }
    const reply: Message = { ...message('3', 'on it'), replyTo: { messageId: '2', author: 'lea', text: '@karo/api a' } }
    const deletion = { ...message('4', ''), deletes: '1' }
    const thread = open({ history: emptyRoom, messages: fakeReads([question, answer, reply], [deletion]) })

    await vi.waitFor(() => expect(thread.news.value).toHaveLength(4))

    expect(thread.news.value[2].replyTo).toEqual({ messageId: '2', author: 'lea', deleted: true })
  })

  it('takes the text out of the quotes of the message too, and out of no others', async () => {
    const answering = (id: string, messageId: string, text: string): Message => ({ ...message(id, 'answer'), replyTo: { messageId, author: 'lea', text } })
    const api = {
      history: fakeReads({ hasOlder: true, messages: [answering('5', '1', secret), answering('6', '2', 'kept')] }),
      messages: fakeReads([deletion('7', '1')]),
    }

    const thread = open(api)
    await flushPromises()

    expect(held(thread)).not.toContain(secret)
    expect(thread.history.value[0].replyTo).toEqual({ messageId: '1', author: 'lea', deleted: true })
    expect(thread.history.value[1]).toEqual(answering('6', '2', 'kept'))
  })

  it('counts also for an older part that was read before it and arrives after it', async () => {
    let arrive: (part: History) => void = () => {}
    const parts = [Promise.resolve(history(true, '7')), new Promise<History>((resolve) => (arrive = resolve))]
    const thread = open({ history: () => parts.shift()!, messages: fakeReads([deletion('8', '5')]) })
    await flushPromises()

    void thread.loadOlder()
    arrive({ hasOlder: false, messages: [message('5', secret)] })
    await flushPromises()

    expect(thread.ids()).toEqual(['5', '7', '8'])
    expect(held(thread)).not.toContain(secret)
  })
})

describe('older messages', () => {
  function later<Reply>() {
    let resolve!: (reply: Reply) => void
    let reject!: (reason: Error) => void
    const promise = new Promise<Reply>((resolvePromise, rejectPromise) => {
      resolve = resolvePromise
      reject = rejectPromise
    })
    return { promise, resolve, reject }
  }

  // The older part and the news come when the test says so.
  function longRoom(room = ref('r1')) {
    const older = later<History>()
    const news = later<Message[]>()
    const parts = [Promise.resolve(history(true, '7', '8')), older.promise]
    const otherRoom = () => Promise.resolve(history(true, 'other'))
    const readHistory = vi.fn<Api['history']>((asked) => (asked === 'r1' ? parts.shift()! : otherRoom()))
    const waits = [news.promise]
    const messages = vi.fn(() => waits.shift() ?? new Promise<Message[]>(() => {}))
    return { thread: open({ history: readHistory, messages }, room), readHistory, older, news, parts }
  }

  it('come before the others, once, also when news arrive meanwhile', async () => {
    const { thread, readHistory, older, news } = longRoom()
    await flushPromises()

    void thread.loadOlder()
    void thread.loadOlder()
    expect(thread.older.value).toBe('loading')
    news.resolve([message('9', '9')])
    await flushPromises()
    older.resolve(history(false, '5', '6'))
    await flushPromises()

    expect(thread.ids()).toEqual(['5', '6', '7', '8', '9'])
    expect(thread.older.value).toBe('none')
    expect(readHistory.mock.calls.map((call) => call[1])).toEqual(['', '7'])
  })

  it('can be asked for again after a failure', async () => {
    const { thread, older, parts } = longRoom()
    await flushPromises()
    void thread.loadOlder()
    older.reject(new Error('offline'))
    await flushPromises()
    expect(thread.older.value).toBe('failed')
    expect(thread.lost.value).toBe(false)

    parts.push(Promise.resolve(history(false, '6')))
    await thread.loadOlder()

    expect(thread.ids()).toEqual(['6', '7', '8'])
    expect(thread.older.value).toBe('none')
  })

  it.each(['arrive', 'fail'])('of the room before stay out of the next one when they %s late', async (outcome) => {
    const room = ref('r1')
    const { thread, readHistory, older } = longRoom(room)
    await flushPromises()
    void thread.loadOlder()

    room.value = 'r2'
    await flushPromises()
    if (outcome === 'arrive') older.resolve(history(false, '5', '6'))
    else older.reject(new Error('offline'))
    await flushPromises()

    expect(readHistory.mock.calls[1][2].aborted).toBe(true)
    expect(thread.ids()).toEqual(['other'])
    expect(thread.older.value).toBe('some')
  })
})
