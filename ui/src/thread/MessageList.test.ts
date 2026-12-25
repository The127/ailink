import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import type { Agent, Message } from '../api'
import type { OlderMessages } from './useThread'
import MessageList from './MessageList.vue'

function thread(history: Message[], older: OlderMessages = 'none', me = 'karo', agents: Agent[] = []) {
  return { list: mount(MessageList, { props: { history, news: [], older, me, agents } }) }
}

it('asks for the problem until someone writes, also after people joined', async () => {
  const joined: Message = { id: '1', author: 'karo', text: '', sentAt: '2026-12-22T12:00:00Z', event: 'joined' }
  const { list } = thread([joined])
  expect(list.text()).toContain('Nothing here yet. Describe the problem.')

  await list.setProps({ news: [{ ...joined, id: '2', text: 'nobody can log in', event: undefined }] })

  expect(list.text()).not.toContain('Nothing here yet')
  expect(list.text()).toContain('This is the start of the room.')
})

describe('a message that waits', () => {
  const agent = (owner: string, name: string): Agent => ({ id: `${owner}/${name}`, owner, name, connected: true })
  const asked: Message = {
    id: '1', author: 'sam', text: '@karo/api @lea/cli @lea/gone why?', sentAt: '2026-12-22T12:00:00Z', waitsFor: ['karo/api', 'lea/cli', 'lea/gone'],
  }
  const notes = (list: ReturnType<typeof thread>['list']) => list.findAll('[data-waiting]').map((note) => note.text())

  it('says for which owners, but not for an AI that is not in the room', () => {
    const { list } = thread([asked], 'none', 'sam', [agent('karo', 'api'), agent('lea', 'cli'), agent('lea', 'web')])

    expect(notes(list)).toEqual(['Waits until karo lets karo/api reply', 'Waits until lea lets lea/cli reply'])
  })

  it('stops saying so for the AI whose owner approved', async () => {
    const { list } = thread([asked], 'none', 'sam', [agent('karo', 'api'), agent('lea', 'cli')])
    const approval: Message = { id: '2', author: 'karo', text: '', sentAt: asked.sentAt, approval: { messageId: '1', agent: 'karo/api' } }

    await list.setProps({ news: [approval] })

    expect(notes(list)).toEqual(['Waits until lea lets lea/cli reply'])
    expect(list.get('[data-approval]').text()).toContain('karo let karo/api reply')
  })
})

describe('a message that an AI got', () => {
  const sentAt = '2026-12-22T12:00:00Z'
  const asked: Message = { id: '1', author: 'karo', text: '@karo/api @karo/web why?', sentAt }
  const agent = (name: string, gotMessageIds?: string[]): Agent => ({ id: name, owner: 'karo', name, connected: true, gotMessageIds })
  const notes = (list: ReturnType<typeof thread>['list']) => list.findAll('[data-got]').map((note) => note.text())

  it('names each AI that got it, on that message only', () => {
    const { list } = thread([asked, { ...asked, id: '2' }], 'none', 'karo', [agent('api', ['1']), agent('web', ['1']), agent('docs')])

    expect(notes(list)).toEqual(['karo/api got this', 'karo/web got this'])
    expect(list.findAll('article')[1].find('[data-got]').exists()).toBe(false)
  })

  it('stops saying so when the AI has answered', async () => {
    const { list } = thread([asked], 'none', 'karo', [agent('api', ['1'])])

    await list.setProps({ agents: [agent('api')] })

    expect(notes(list)).toEqual([])
  })

  // A screen reader reads out what is added to the new messages.
  it('keeps the same line when the AIs are read again', async () => {
    const { list } = thread([], 'none', 'karo', [agent('api', ['1'])])
    await list.setProps({ news: [asked] })
    const line = list.get('[aria-live="polite"] [data-got]').element
    const changes: MutationRecord[] = []
    const observer = new MutationObserver((records) => changes.push(...records))
    observer.observe(list.element, { childList: true, characterData: true, subtree: true })

    await list.setProps({ agents: [agent('api', ['1'])] })
    await flushPromises()

    expect(list.get('[data-got]').element).toBe(line)
    expect(changes).toEqual([])
    observer.disconnect()
  })

  it('stays in view at the end of the thread', async () => {
    const { list } = thread([asked], 'none', 'karo', [agent('api')])
    const log = list.get('[role="log"]').element
    Object.defineProperty(log, 'scrollHeight', { get: () => 500 + 30 * notes(list).length })
    Object.defineProperty(log, 'clientHeight', { get: () => 200 })
    log.scrollTop = 300

    await list.setProps({ agents: [agent('api', ['1'])] })
    await flushPromises()

    expect(log.scrollTop).toBe(530)
  })
})

describe('a deleted message', () => {
  const sentAt = '2026-12-22T12:00:00Z'
  const deleted: Message = { id: '1', author: 'sam/web', text: '', sentAt, deleted: true }

  it('shows who wrote it, when, and that it was deleted, and nothing else', () => {
    const approval: Message = { id: '2', author: 'karo', text: '', sentAt, approval: { messageId: '1', agent: 'karo/api' } }
    const deletion: Message = { id: '3', author: 'sam', text: '', sentAt, deletes: '1' }

    const { list } = thread([deleted, approval, deletion], 'none', 'sam')

    expect(list.findAll('article')).toHaveLength(1)
    expect(list.get('article').text()).toMatch(/^sam\/web\s*\d\d:\d\d\s*This message was deleted\.$/)
    expect(list.find('[data-approval]').exists()).toBe(false)
  })

  it('offers to delete my messages and those of my AIs, and no others', async () => {
    const say = (author: string, more: Partial<Message> = {}): Message => ({ id: author, author, text: 'hi', sentAt, ...more })
    const { list } = thread([
      say('karo'), say('karo/api'), say('sam'), say('sam/karo'), say('karoline'), { ...deleted, author: 'karo/old' }, say('karo/cli', { event: 'joined' }),
    ])
    const buttons = list.findAll('article button[aria-label^="Delete"]')

    expect(buttons.map((button) => button.attributes('aria-label'))).toEqual(['Delete this message by karo', 'Delete this message by karo/api'])
    await buttons[1].trigger('click')

    expect(list.emitted('delete')).toEqual([['karo/api']])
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

    await list.setProps({ news: [approve('2', 'karo', 'karo/qwen')] })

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
    await list.setProps({ news: [news] })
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
  function boxGrowsAt(scrollTop: number, movedTo = scrollTop) {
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
    const scrollTo = (top: number) => {
      log.scrollTop = top
      log.dispatchEvent(new Event('scroll'))
    }
    scrollTo(scrollTop)
    Object.assign(log, { clientHeight: 200 })
    if (movedTo !== scrollTop) scrollTo(movedTo)
    resized()
    return log
  }

  it('keeps the end in view', () => {
    expect(boxGrowsAt(600).scrollTop).toBe(1000)
  })

  // The box is small for a moment while its text is replaced. If everything fits
  // then, the browser moves the thread to its start.
  it('keeps the end in view when the browser moved the thread meanwhile', () => {
    expect(boxGrowsAt(600, 0).scrollTop).toBe(1000)
  })

  it('stays where the reader has scrolled up to', () => {
    expect(boxGrowsAt(100).scrollTop).toBe(100)
  })
})

describe('older messages', () => {
  const say = (id: string, author = 'sam'): Message => ({ id, author, text: id, sentAt: '2026-12-22T12:00:00Z' })
  const approval = (id: string): Message => ({ ...say(id), approval: { messageId: '1', agent: 'karo/api' } })

  // The test browser has no layout. Here each message is 100 pixels high and 200 are in view.
  function longThread(history: Message[], older: OlderMessages = 'some') {
    const { list } = thread(history, older)
    const log = list.get('[role="log"]').element
    const lines = () => [...log.querySelectorAll('article')]
    Object.defineProperties(log, { scrollHeight: { get: () => lines().length * 100 }, clientHeight: { value: 200 } })
    vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
      return new DOMRect(0, lines().indexOf(this as HTMLElement) * 100 - log.scrollTop, 0, 100)
    })
    return { list, log, asked: () => list.emitted('loadOlder')?.length ?? 0 }
  }
  const five = ['5', '6', '7', '8', '9'].map((id) => say(id))
  const button = (list: ReturnType<typeof longThread>['list'], text: string) => list.findAll('button').find((found) => found.text() === text)

  afterEach(() => vi.restoreAllMocks())

  it.each([0, 150])("keep the reader's place at %i pixels, also when one is their own", async (scrollTop) => {
    const { list, log } = longThread(five)
    log.scrollTop = scrollTop

    await list.setProps({ history: [say('3', 'karo'), say('4', 'karo'), ...five] })
    await flushPromises()

    expect(log.scrollTop).toBe(scrollTop + 200)
    expect(button(list, 'New messages')).toBeUndefined()
  })

  it('are asked for when the reader comes near the start, and not before', async () => {
    const { list, log, asked } = longThread(five)
    log.scrollTop = 200
    await list.get('[role="log"]').trigger('scroll')
    expect(asked()).toBe(0)

    log.scrollTop = 199
    await list.get('[role="log"]').trigger('scroll')

    expect(asked()).toBe(1)
  })

  it('are asked for again when a part has nothing to show', async () => {
    const { list, asked } = longThread(five)

    await list.setProps({ history: [approval('4'), ...five] })
    await flushPromises()

    expect(asked()).toBe(1)
  })

  it('are asked for when the newest part has nothing to show, and then the end is in view', async () => {
    const { list, log, asked } = longThread([], 'unknown')
    await list.setProps({ history: [approval('9')], older: 'some' })
    await flushPromises()
    expect(asked()).toBe(1)
    expect(list.text()).not.toContain('Nothing here yet')

    await list.setProps({ history: [...five, approval('9')] })
    await flushPromises()

    expect(log.scrollTop).toBe(500)
  })

  it('can be asked for with a button', async () => {
    const { list, asked } = longThread(five)

    await button(list, 'Load older messages')!.trigger('click')

    expect(asked()).toBe(1)
  })

  it('say when they are missing, and only the button tries again', async () => {
    const { list, asked } = longThread(five, 'failed')

    await list.get('[role="log"]').trigger('scroll')
    expect(asked()).toBe(0)
    expect(list.get('[role="status"]').text()).toBe("Can't load older messages.")
    await button(list, 'Try again')!.trigger('click')

    expect(asked()).toBe(1)
  })

  it('end at the start of the room', () => {
    const { list } = longThread(five, 'none')

    expect(list.text()).toContain('This is the start of the room.')
    expect(list.get('[role="log"]').findAll('button').filter((button) => !button.element.closest('article'))).toHaveLength(0)
  })

  it('are not read out, but new ones are', async () => {
    const { list } = longThread(five)

    await list.setProps({ history: [say('4'), ...five], news: [say('10')] })

    const live = list.findAll('article').map((message) => message.element.closest('[aria-live]')?.getAttribute('aria-live'))
    expect(live).toEqual([...Array.from({ length: 6 }, () => 'off'), 'polite'])
  })
})

describe('what I have read', () => {
  const say = (id: string, author = 'sam', more: Partial<Message> = {}): Message => ({ id, author, text: id, sentAt: '2026-12-22T12:00:00Z', ...more })
  const lists: { unmount: () => void }[] = []

  // The test browser has no layout, so the sizes are made up: 1000 pixels to read, 200 in view.
  function open(history: Message[], more: { firstUnreadId?: string; older?: OlderMessages } = {}) {
    const list = mount(MessageList, { props: { history, news: [], older: 'none', me: 'karo', agents: [], ...more } })
    lists.push(list)
    const log = list.get('[role="log"]')
    Object.defineProperties(log.element, { scrollHeight: { value: 1000 }, clientHeight: { value: 200 } })
    const scrollTo = (scrollTop: number) => {
      log.element.scrollTop = scrollTop
      return log.trigger('scroll')
    }
    const hear = async (...news: Message[]) => {
      await list.setProps({ news })
      await flushPromises()
    }
    return { list, scrollTo, hear, read: () => (list.emitted('read') ?? []).flat() }
  }
  function turnTab(state: DocumentVisibilityState) {
    vi.spyOn(document, 'visibilityState', 'get').mockReturnValue(state)
    document.dispatchEvent(new Event('visibilitychange'))
  }
  // The text of the entry right below the line, or undefined without a line.
  function belowLine(list: ReturnType<typeof open>['list']) {
    const line = list.find('[data-new-messages]')
    return line.exists() ? line.element.nextElementSibling?.textContent : undefined
  }

  afterEach(() => {
    lists.splice(0).forEach((list) => list.unmount())
    vi.restoreAllMocks()
  })

  it('goes up to the newest message once the end is in view', async () => {
    const { list, scrollTo, read } = open([])
    await list.setProps({ history: [say('1'), say('2')] })
    await flushPromises()
    expect(read()).toEqual(['2'])

    await scrollTo(100)
    expect(read()).toEqual(['2'])
  })

  it('leaves out what comes while I have scrolled up, until I scroll down', async () => {
    const { scrollTo, hear, read } = open([say('1')])
    await scrollTo(100)
    await hear(say('2'))
    expect(read()).toEqual([])

    await scrollTo(800)

    expect(read()).toEqual(['2'])
  })

  it('leaves out what comes while the tab is hidden, until it is visible again', async () => {
    const { scrollTo, hear, read } = open([say('1')])
    await scrollTo(800)
    turnTab('hidden')
    await hear(say('2'))
    expect(read()).toEqual(['1'])

    turnTab('visible')

    expect(read()).toEqual(['1', '2'])
  })

  it.each([
    ['an event', { event: 'left' as const }],
    ['a deletion', { deletes: '1' }],
    ['an approval', { approval: { messageId: '1', agent: 'karo/api' } }],
  ])('goes up to %s when that is the newest entry', async (_, entry) => {
    const { scrollTo, hear, read } = open([say('1')])
    await scrollTo(800)

    await hear(say('2', 'sam', entry))

    expect(read()).toEqual(['1', '2'])
  })

  it('has a line above the first unread message, which stays while I read on', async () => {
    const { list, scrollTo, hear } = open([say('1'), say('2'), say('3')], { firstUnreadId: '2' })
    expect(belowLine(list)).toContain('2')

    await scrollTo(100)
    await hear(say('4'))
    await scrollTo(800)

    expect(belowLine(list)).toContain('2')
    expect(list.findAll('[data-new-messages]')).toHaveLength(1)
  })

  it('has no line when nothing is unread', () => {
    expect(belowLine(open([say('1')]).list)).toBeUndefined()
  })

  it('shows the line once the older part with the first unread message is loaded', async () => {
    const { list } = open([say('8'), say('9')], { firstUnreadId: '5', older: 'some' })
    expect(belowLine(list)).toBeUndefined()

    await list.setProps({ history: [say('4'), say('5'), say('8'), say('9')] })

    expect(belowLine(list)).toContain('5')
  })

  it('gets a line above the first message of others that came while I looked away', async () => {
    const { list, scrollTo, hear } = open([say('1')])
    await scrollTo(800)
    await hear(say('2'))
    expect(belowLine(list)).toBeUndefined()

    turnTab('hidden')
    await hear(say('2'), say('3', 'karo'), say('4', 'lea', { event: 'joined' }), say('5', 'lea'))
    await hear(say('2'), say('3', 'karo'), say('4', 'lea', { event: 'joined' }), say('5', 'lea'), say('6'))
    turnTab('visible')

    expect(belowLine(list)).toContain('5')
  })
})

describe('a message named from outside', () => {
  const say = (id: string): Message => ({ id, author: 'sam', text: id, sentAt: '2026-12-22T12:00:00Z' })
  const focused = () => (document.activeElement as HTMLElement).dataset.message

  function open(messageIdToShow: string | undefined, older: OlderMessages, history: Message[]) {
    const list = mount(MessageList, { props: { history, news: [], older, me: 'karo', agents: [], messageIdToShow }, attachTo: document.body })
    onTestFinished(() => list.unmount())
    return list
  }

  it('gets the focus once the newest part of the room is there', async () => {
    const list = open('1', 'unknown', [])
    await flushPromises()
    expect(list.emitted('showing')).toBeUndefined()

    await list.setProps({ older: 'none', history: [say('1'), say('2')] })
    await flushPromises()

    expect(focused()).toBe('1')
    expect(list.emitted('showing')).toHaveLength(1)
  })

  it('gets the focus in a room that is open already', async () => {
    const list = open(undefined, 'none', [say('1'), say('2')])

    await list.setProps({ messageIdToShow: '1' })
    await flushPromises()

    expect(focused()).toBe('1')
  })

  it('says so when the room has no such message', async () => {
    const list = open('gone', 'none', [say('1')])
    await flushPromises()

    expect(list.text()).toContain("Can't load that message.")
  })
})

describe('replies', () => {
  const say = (id: string, more: Partial<Message> = {}): Message => ({ id, author: 'sam', text: id, sentAt: '2026-12-22T12:00:00Z', ...more })
  const answering = (messageId: string, more = {}) => say('9', { replyTo: { messageId, author: 'lea', text: 'why **now**?', ...more } })
  const status = (list: ReturnType<typeof thread>['list']) => list.findAll('[role="status"]').map((found) => found.text()).join('')

  // It has to be in the page to take the focus.
  function open(history: Message[], older: OlderMessages = 'some') {
    const list = mount(MessageList, { props: { history, news: [], older, me: 'karo', agents: [] }, attachTo: document.body })
    onTestFinished(() => list.unmount())
    // Made up, so that the reader is not near the start, which loads older messages too.
    const log = list.get('[role="log"]').element
    Object.defineProperties(log, { scrollHeight: { value: 1000 }, clientHeight: { value: 200 } })
    log.scrollTop = 500
    const load = async (props: Partial<{ history: Message[]; older: OlderMessages }>) => {
      await list.setProps(props)
      await flushPromises()
    }
    return { list, load, asked: () => list.emitted('loadOlder')?.length ?? 0, focused: () => (document.activeElement as HTMLElement).dataset.message }
  }

  it('can be started from every message, but not from events and deleted ones', async () => {
    const { list } = open([say('1'), say('2', { event: 'joined' }), say('3', { deleted: true, text: '' }), say('4', { author: 'sam/web' })])
    const buttons = list.findAll('button[aria-label^="Reply"]')
    expect(buttons.map((button) => button.attributes('aria-label'))).toEqual(['Reply to this message by sam', 'Reply to this message by sam/web'])

    await buttons[1].trigger('click')

    expect(list.emitted('reply')).toEqual([[expect.objectContaining({ id: '4' })]])
  })

  it('show the author and the start of the answered message as plain text', () => {
    const { list } = open([answering('1')])

    expect(list.get('[data-answered]').text()).toBe('Replies to lea why **now**?')
    expect(list.find('[data-answered] strong').exists()).toBe(false)
  })

  it('say that the answered message was deleted', () => {
    const { list } = open([answering('1', { text: undefined, deleted: true })])

    expect(list.get('[data-answered]').text()).toBe('Replies to lea This message was deleted.')
  })

  it('lead to a message that is loaded, with the focus', async () => {
    const { list, asked, focused } = open([say('1'), answering('1')])

    await list.get('[data-answered]').trigger('click')

    expect(focused()).toBe('1')
    expect(asked()).toBe(0)
    list.get<HTMLElement>('[role="log"]').element.focus()
    expect(list.get('[data-message="1"]').attributes('tabindex')).toBeUndefined()
  })

  it('load older parts until the message is there, and no more', async () => {
    const { list, load, asked, focused } = open([answering('1')])

    await list.get('[data-answered]').trigger('click')
    expect(status(list)).toContain('Loading older messages')
    await load({ older: 'loading' })
    expect(asked()).toBe(1)
    await load({ older: 'some', history: [say('5'), answering('1')] })
    expect(asked()).toBe(2)
    await load({ older: 'loading' })
    await load({ older: 'some', history: [say('1'), say('5'), answering('1')] })

    expect(focused()).toBe('1')
    expect(asked()).toBe(2)
    expect(status(list)).toBe('')
  })

  it.each(['failed', 'none'] as const)('stop looking and say so when the older part is %s', async (outcome) => {
    const { list, load, asked } = open([answering('1')])
    await list.get('[data-answered]').trigger('click')
    await load({ older: 'loading' })

    await load({ older: outcome })

    expect(asked()).toBe(1)
    expect(status(list)).toContain("Can't load that message.")
    await list.get('[role="log"]').trigger('scroll')
    expect(status(list)).not.toContain("Can't load that message.")
  })

  it('still say so when the last part, which came in above, has moved the thread', async () => {
    const { list, load } = open([answering('1')])
    // The line that holds the reader's place is 40 further down with the older message above it.
    vi.spyOn(list.get('[data-message="9"]').element, 'getBoundingClientRect').mockImplementation(
      () => ({ top: 40 * (list.findAll('[data-message]').length - 1) }) as DOMRect,
    )
    const log = list.get('[role="log"]')
    await list.get('[data-answered]').trigger('click')
    await load({ older: 'loading' })

    await load({ older: 'none', history: [say('5'), answering('1')] })
    expect(log.element.scrollTop).toBe(540)
    await log.trigger('scroll')

    expect(status(list)).toContain("Can't load that message.")
    await log.trigger('scroll')
    expect(status(list)).not.toContain("Can't load that message.")
  })

  it('look again after a failure when they are clicked again', async () => {
    const { list, load, asked, focused } = open([answering('1')], 'failed')

    await list.get('[data-answered]').trigger('click')
    await load({ older: 'loading' })
    await load({ older: 'none', history: [say('1'), answering('1')] })

    expect(asked()).toBe(1)
    expect(focused()).toBe('1')
  })
})
