import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, ref } from 'vue'
import type { Api, Mention } from '../api'
import { withApi } from '../api/withApi'
import { fakeChanges } from './fakeChanges'
import { fakeNotifications } from './fakeNotifications'
import { restoreNotifications, stopNotifications, turnNotificationsOff, turnNotificationsOn } from './notifications'
import { useChanges } from './useChanges'
import { useMentionNotifications } from './useMentionNotifications'

const mentionIn = (roomId: string, messageId: string): Mention => ({ messageId, roomId, roomName: roomId, author: 'sam' })

// Answers each request once from the list, then with nothing new.
function fakeMentions(...replies: (Mention[] | Error)[]) {
  let requests = 0
  return vi.fn<Api['mentions']>(() => {
    const next = replies.shift() ?? []
    requests++
    return next instanceof Error ? Promise.reject(next) : Promise.resolve({ lastMessageId: `last${requests}`, mentions: next })
  })
}

describe('useMentionNotifications', () => {
  const roomId = ref<string>()
  const tabs: { unmount: () => void }[] = []
  let browser: ReturnType<typeof fakeNotifications>
  let server: ReturnType<typeof fakeChanges>
  const nextRound = async () => {
    server.tell('mentions')
    // Long enough for another try after a failure.
    await vi.advanceTimersByTimeAsync(2000)
  }

  function openTab(mentions: Api['mentions']) {
    const Tab = defineComponent({
      setup: () => useMentionNotifications(useChanges(), roomId, () => {}),
      render: () => null,
    })
    const tab = mount(Tab, { global: withApi({ mentions, changes: server.changes }) })
    tabs.push(tab)
    return tab
  }

  beforeEach(async () => {
    vi.useFakeTimers()
    localStorage.clear()
    roomId.value = undefined
    vi.spyOn(document, 'hasFocus').mockReturnValue(true)
    browser = fakeNotifications()
    server = fakeChanges()
    restoreNotifications()
    await turnNotificationsOn()
  })
  afterEach(() => {
    tabs.splice(0).forEach((tab) => tab.unmount())
    vi.useRealTimers()
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
  })

  it('first asks where to start, and then for what is newer', async () => {
    const mentions = fakeMentions([], [mentionIn('r1', 'm1')])
    openTab(mentions)
    await flushPromises()
    await nextRound()
    await nextRound()

    expect(mentions.mock.calls.map(([after]) => after)).toEqual([undefined, 'last1', 'last2'])
    expect(browser.shown.map(({ tag }) => tag)).toEqual(['m1'])
  })

  it('goes on from the same message after a failure', async () => {
    const mentions = fakeMentions([], new Error('offline'), [mentionIn('r1', 'm1')])
    openTab(mentions)
    await flushPromises()
    await nextRound()

    expect(mentions.mock.calls.map(([after]) => after)).toEqual([undefined, 'last1', 'last1'])
    expect(browser.shown).toHaveLength(1)
  })

  it('leaves out the room you look at, until the window loses the focus', async () => {
    roomId.value = 'r1'
    openTab(fakeMentions([], [mentionIn('r1', 'm1'), mentionIn('r2', 'm2')], [mentionIn('r1', 'm3')]))
    await flushPromises()
    await nextRound()
    expect(browser.shown.map(({ tag }) => tag)).toEqual(['m2'])

    vi.mocked(document.hasFocus).mockReturnValue(false)
    dispatchEvent(new Event('blur'))
    await nextRound()

    expect(browser.shown.map(({ tag }) => tag)).toEqual(['m2', 'm3'])
  })

  it.each([
    ['turned off', turnNotificationsOff],
    ['signed out', stopNotifications],
  ])('stops asking when it is %s', async (_, stop) => {
    const mentions = fakeMentions()
    openTab(mentions)
    await flushPromises()

    stop()
    await nextRound()
    await nextRound()

    expect(mentions).toHaveBeenCalledTimes(1)
    expect(mentions.mock.calls[0][1].aborted).toBe(true)
  })

  it('shows nothing from an answer that comes after signing out', async () => {
    let answer: (recent: Awaited<ReturnType<Api['mentions']>>) => void = () => {}
    openTab(() => new Promise((resolve) => (answer = resolve)))

    stopNotifications()
    answer({ lastMessageId: 'm1', mentions: [mentionIn('r1', 'm1')] })
    await flushPromises()

    expect(browser.shown).toEqual([])
  })

  it('starts from now when it is turned on again', async () => {
    const mentions = fakeMentions()
    openTab(mentions)
    await flushPromises()
    turnNotificationsOff()
    await flushPromises()

    await turnNotificationsOn()
    await flushPromises()

    expect(mentions.mock.calls.map(([after]) => after)).toEqual([undefined, undefined])
  })
})
