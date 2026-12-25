import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import type { Api, PrivateNews } from '../api'
import { withApi } from '../api/withApi'
import { fakeChanges } from './fakeChanges'
import { fakeNotifications } from './fakeNotifications'
import { lookAt, restoreNotifications, stopNotifications, turnNotificationsOn } from './notifications'
import { useChanges } from './useChanges'
import { usePrivateNotifications } from './usePrivateNotifications'

const newsOf = (agent: string, messageId: string, roomId = 'r1'): PrivateNews => ({ agent, messageId, roomId, roomName: `room ${roomId}` })

describe('usePrivateNotifications', () => {
  const tabs: { unmount: () => void }[] = []
  const openChat = vi.fn()
  let browser: ReturnType<typeof fakeNotifications>
  let server: ReturnType<typeof fakeChanges>
  const nextRound = async () => {
    server.tell('private-news')
    // Long enough for another try after a failure.
    await vi.advanceTimersByTimeAsync(2000)
  }
  let unread: PrivateNews[]

  function openTab(privateNews: Api['privateNews'] = () => Promise.resolve(unread)) {
    const Tab = defineComponent({ setup: () => usePrivateNotifications(useChanges(), 'karo', openChat), render: () => null })
    const tab = mount(Tab, { global: withApi({ privateNews, changes: server.changes }) })
    tabs.push(tab)
    return flushPromises()
  }
  const shownTags = () => browser.shown.map(({ tag }) => tag)

  beforeEach(async () => {
    vi.useFakeTimers()
    localStorage.clear()
    unread = []
    browser = fakeNotifications()
    server = fakeChanges()
    restoreNotifications()
    await turnNotificationsOn()
  })
  afterEach(() => {
    stopNotifications()
    tabs.splice(0).forEach((tab) => tab.unmount())
    openChat.mockClear()
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('names the AI and the room, and opens the chat on a click', async () => {
    await openTab()
    unread = [newsOf('api', 'm1')]
    await nextRound()

    expect(browser.shown).toEqual([expect.objectContaining({ title: 'karo/api wrote to you in private', body: 'In room r1', tag: 'm1' })])
    browser.shown[0].click()
    expect(openChat).toHaveBeenCalledExactlyOnceWith('r1', 'api')
  })

  it('shows each message once, while it stays unread', async () => {
    await openTab()
    unread = [newsOf('api', 'm1')]
    await nextRound()
    await nextRound()
    unread = [newsOf('api', 'm2'), newsOf('web', 'm3')]
    await nextRound()
    await nextRound()

    expect(shownTags()).toEqual(['m1', 'm2', 'm3'])
  })

  it('stays quiet after a reload about what is still unread, also if the browser forgot what it showed', async () => {
    unread = [newsOf('api', 'm1')]

    await openTab()
    await nextRound()

    expect(browser.shown).toEqual([])
  })

  it('leaves out the room that someone looks at', async () => {
    await openTab()
    const stopLooking = lookAt('r1')
    unread = [newsOf('api', 'm1'), newsOf('api', 'm2', 'r2')]
    await nextRound()
    stopLooking()

    expect(shownTags()).toEqual(['m2'])
  })

  it('goes on after a failure', async () => {
    const privateNews = vi.fn<Api['privateNews']>(() => Promise.resolve([]))
    await openTab(privateNews)
    privateNews.mockRejectedValueOnce(new Error('offline'))
    await nextRound()
    privateNews.mockResolvedValue([newsOf('api', 'm1')])
    await nextRound()

    expect(shownTags()).toEqual(['m1'])
  })

  it('stops asking after signing out', async () => {
    const privateNews = vi.fn<Api['privateNews']>(() => Promise.resolve([]))
    await openTab(privateNews)

    stopNotifications()
    await nextRound()
    await nextRound()

    expect(privateNews).toHaveBeenCalledOnce()
  })
})
