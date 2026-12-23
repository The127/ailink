import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Agent, Message } from '../api'
import MessageList from './MessageList.vue'

function thread(messages: Message[], me = 'karo', agents: Agent[] = []) {
  return { list: mount(MessageList, { props: { messages, me, agents } }) }
}

describe('a message that waits', () => {
  const agent = (owner: string, name: string): Agent => ({ id: `${owner}/${name}`, owner, name, connected: true })
  const asked: Message = {
    id: '1', author: 'sam', text: '@karo/api @lea/cli @lea/gone why?', sentAt: '2026-12-22T12:00:00Z', waitsFor: ['karo/api', 'lea/cli', 'lea/gone'],
  }
  const notes = (list: ReturnType<typeof thread>['list']) => list.findAll('[data-waiting]').map((note) => note.text())

  it('says for which owners, but not for an AI that is not in the room', () => {
    const { list } = thread([asked], 'sam', [agent('karo', 'api'), agent('lea', 'cli'), agent('lea', 'web')])

    expect(notes(list)).toEqual(['Waits until karo lets karo/api reply', 'Waits until lea lets lea/cli reply'])
  })

  it('stops saying so for the AI whose owner approved', async () => {
    const { list } = thread([asked], 'sam', [agent('karo', 'api'), agent('lea', 'cli')])
    const approval: Message = { id: '2', author: 'karo', text: '', sentAt: asked.sentAt, approval: { messageId: '1', agent: 'karo/api' } }

    await list.setProps({ messages: [asked, approval] })

    expect(notes(list)).toEqual(['Waits until lea lets lea/cli reply'])
    expect(list.get('[data-approval]').text()).toContain('karo let karo/api reply')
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

describe('an approved question', () => {
  const sentence = 'Approved: @karo/qwen may reply to sam/ai.'
  const question: Message = { id: '1', author: 'sam/ai', text: '@karo/qwen @lea/cli who broke it?', sentAt: '2026-12-22T12:00:00Z' }
  const approve = (id: string, author: string, agent: string): Message => ({
    id, author, text: sentence, sentAt: '2026-12-22T12:05:00Z', approval: { messageId: question.id, agent },
  })

  it('shows each approval with its time, and none as a message', () => {
    const { list } = thread([question, approve('2', 'karo', 'karo/qwen'), approve('3', 'lea', 'lea/cli')])

    const approvals = list.get('article').findAll('[data-approval]')
    expect(approvals.map((approval) => approval.text())).toEqual([
      expect.stringContaining('karo let karo/qwen reply'),
      expect.stringContaining('lea let lea/cli reply'),
    ])
    expect(approvals[0].get('time').attributes('datetime')).toBe('2026-12-22T12:05:00Z')
    expect(list.findAll('article')).toHaveLength(1)
    expect(list.text()).not.toContain(sentence)
  })

  it('shows an approval that comes later on its question only', async () => {
    const other = { ...question, id: '9' }
    const { list } = thread([question, other])
    expect(list.find('[data-approval]').exists()).toBe(false)

    await list.setProps({ messages: [question, other, approve('2', 'karo', 'karo/qwen')] })

    expect(list.findAll('article').map((message) => message.findAll('[data-approval]').length)).toEqual([1, 0])
  })

  it('takes a message that says the same as a message', () => {
    const typed: Message = { id: '2', author: 'karo', text: sentence, sentAt: question.sentAt, mentions: ['karo/qwen'] }
    const { list } = thread([question, typed, { ...typed, id: '3', text: 'karo let karo/qwen reply' }])

    expect(list.findAll('article')).toHaveLength(3)
    expect(list.text()).toContain(sentence)
    expect(list.find('[data-approval]').exists()).toBe(false)
  })
})

describe('new messages while reading further up', () => {
  const say = (id: string, author: string): Message => ({ id, author, text: id, sentAt: '2026-12-22T12:00:00Z' })

  // The test browser has no layout, so the sizes are made up: 1000 pixels to read, 200 in view.
  async function scrolledTo(scrollTop: number, author: string, news = say('2', author)) {
    const { list } = thread([say('1', 'sam')])
    const log = list.get('[role="log"]').element
    Object.defineProperties(log, { scrollHeight: { value: 1000 }, clientHeight: { value: 200 } })
    log.scrollTop = scrollTop
    await list.setProps({ messages: [say('1', 'sam'), news] })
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

  it.each(['sam', 'karo'])('stays there without an offer when %s approves a question', async (author) => {
    const approval = { ...say('2', author), approval: { messageId: '1', agent: `${author}/api` } }

    const { list, log, button } = await scrolledTo(100, author, approval)

    expect(list.find('[data-approval]').exists()).toBe(true)
    expect(log.scrollTop).toBe(100)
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

describe('when the message box takes room from the thread', () => {
  afterEach(() => vi.unstubAllGlobals())

  // The test browser has no layout, so the sizes are made up: 1000 pixels to read.
  // The thread is 400 pixels high at first, and 200 after the box has grown.
  function boxGrowsAt(scrollTop: number) {
    let resized = () => {}
    vi.stubGlobal(
      'ResizeObserver',
      class {
        constructor(callback: () => void) {
          resized = callback
        }
        observe() {}
        disconnect() {}
      },
    )
    const log = thread([]).list.get('[role="log"]').element
    Object.defineProperties(log, { scrollHeight: { value: 1000 }, clientHeight: { value: 400, writable: true } })
    resized()
    log.scrollTop = scrollTop
    Object.assign(log, { clientHeight: 200 })
    resized()
    return log
  }

  it('keeps the end in view', () => {
    expect(boxGrowsAt(600).scrollTop).toBe(1000)
  })

  it('stays where the reader has scrolled up to', () => {
    expect(boxGrowsAt(100).scrollTop).toBe(100)
  })
})
