import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'
import type { Message } from '../api'
import { useThread } from './useThread'

const message = (id: string, text: string): Message => ({ id, author: 'sam', text, sentAt: '2026-12-22T14:00:00Z' })

// Answers each read once from the list, then stays open like a long poll.
function fakeReads(...replies: (Message[] | Error)[]) {
  return vi.fn((_room: string, _after: string, signal: AbortSignal) => {
    const next = replies.shift()
    if (next instanceof Error) return Promise.reject(next)
    if (next) return Promise.resolve(next)
    return new Promise<Message[]>((_, reject) => signal.addEventListener('abort', () => reject(new Error('aborted'))))
  })
}

describe('useThread', () => {
  afterEach(() => vi.useRealTimers())

  it('collects messages and asks for what comes after the last one', async () => {
    const messages = fakeReads([message('3', 'one')], [message('5', 'two')])
    const scope = effectScope()

    const thread = scope.run(() => useThread({ messages }, ref('r1')))!
    await flushPromises()

    expect(thread.messages.value.map((m) => m.text)).toEqual(['one', 'two'])
    expect(messages.mock.calls.map((call) => call[1])).toEqual(['', '3', '5'])
    scope.stop()
  })

  it('starts over in another room and stops reading the old one', async () => {
    const messages = fakeReads([message('1', 'old room')])
    const room = ref('r1')
    const scope = effectScope()
    const thread = scope.run(() => useThread({ messages }, room))!
    await flushPromises()

    room.value = 'r2'
    await nextTick()
    await flushPromises()

    expect(thread.messages.value).toEqual([])
    expect(messages.mock.calls[1][2].aborted).toBe(true)
    scope.stop()
  })

  it('says that it lost the server and tries again', async () => {
    vi.useFakeTimers()
    const messages = fakeReads(new Error('offline'), [message('1', 'back')])
    const scope = effectScope()
    const thread = scope.run(() => useThread({ messages }, ref('r1')))!
    await vi.advanceTimersByTimeAsync(0)
    expect(thread.lost.value).toBe(true)

    await vi.advanceTimersByTimeAsync(2000)

    expect(thread.lost.value).toBe(false)
    expect(thread.messages.value.map((m) => m.text)).toEqual(['back'])
    scope.stop()
  })
})
