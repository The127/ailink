import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { Message } from '../api'
import MessageList from './MessageList.vue'

function thread(messages: Message[], me = 'karo') {
  return { list: mount(MessageList, { props: { messages, me } }) }
}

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

describe('new messages while reading further up', () => {
  const say = (id: string, author: string): Message => ({ id, author, text: id, sentAt: '2026-12-22T12:00:00Z' })

  // The test browser has no layout, so the sizes are made up: 1000 pixels to read, 200 in view.
  async function scrolledTo(scrollTop: number, author: string) {
    const { list } = thread([say('1', 'sam')])
    const log = list.get('[role="log"]').element
    Object.defineProperties(log, { scrollHeight: { value: 1000 }, clientHeight: { value: 200 } })
    log.scrollTop = scrollTop
    await list.setProps({ messages: [say('1', 'sam'), say('2', author)] })
    await flushPromises()
    return { list, log, button: () => list.findAll('button').find((button) => button.text() === 'New messages') }
  }

  it('stays there and offers to jump to them', async () => {
    const { log, button } = await scrolledTo(100, 'sam')
    expect(log.scrollTop).toBe(100)

    await button()!.trigger('click')

    expect(log.scrollTop).toBe(1000)
    expect(button()).toBeUndefined()
  })

  it('takes the offer back when the reader scrolls down', async () => {
    const { list, log, button } = await scrolledTo(100, 'sam')

    log.scrollTop = 800
    await list.get('[role="log"]').trigger('scroll')

    expect(button()).toBeUndefined()
  })

  it.each([
    ['at the end', 800, 'sam'],
    ['when they write themselves', 100, 'karo'],
  ])('follows %s', async (_, scrollTop, author) => {
    const { log, button } = await scrolledTo(scrollTop, author)

    expect(log.scrollTop).toBe(1000)
    expect(button()).toBeUndefined()
  })
})
