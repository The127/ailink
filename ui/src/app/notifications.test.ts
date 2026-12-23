import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Mention } from '../api'
import { fakeNotifications } from './fakeNotifications'

const mention: Mention = { messageId: 'm1', roomId: 'r1', roomName: 'login fails', author: 'sam/web' }

let closeTabs = new AbortController()

// Each tab has the module for itself, and shares the browser with the others.
async function openTab() {
  vi.resetModules()
  const tab = await import('./notifications')
  tab.restoreNotifications(closeTabs.signal)
  await flushPromises()
  return tab
}

// happy-dom is a single tab, so it doesn't tell the others.
const tellOtherTabs = (key: string) => dispatchEvent(new StorageEvent('storage', { key }))

describe('notifications', () => {
  beforeEach(() => {
    localStorage.clear()
    closeTabs = new AbortController()
  })
  afterEach(() => {
    closeTabs.abort()
    vi.unstubAllGlobals()
  })

  it('is off at first, even if the browser allows it', async () => {
    fakeNotifications()

    expect((await openTab()).notifications.value).toBe('off')
  })

  it('asks for permission only when it is turned on, and remembers the choice', async () => {
    const browser = fakeNotifications({ permission: 'default' })
    const tab = await openTab()
    expect(browser.requestPermission).not.toHaveBeenCalled()

    await tab.turnNotificationsOn()

    expect(tab.notifications.value).toBe('on')
    expect((await openTab()).notifications.value).toBe('on')
    expect(browser.shown).toEqual([])
  })

  it.each([
    ['denied', 'blocked'],
    ['default', 'off'],
  ] as const)('is not on when the browser answers "%s"', async (answer, expected) => {
    fakeNotifications({ permission: 'default', answer })
    const tab = await openTab()

    await tab.turnNotificationsOn()

    expect(tab.notifications.value).toBe(expected)
  })

  it('follows a permission that changes while the page is open', async () => {
    const browser = fakeNotifications()
    const tab = await openTab()
    await tab.turnNotificationsOn()

    browser.changePermission('denied')
    expect(tab.notifications.value).toBe('blocked')

    browser.changePermission('granted')
    expect(tab.notifications.value).toBe('on')
  })

  it('is unsupported without Notification', async () => {
    vi.stubGlobal('navigator', { locks: {} })
    expect('Notification' in window).toBe(false)

    expect((await openTab()).notifications.value).toBe('unsupported')
  })

  it('is unsupported where a page may not make a notification', async () => {
    fakeNotifications({ permission: 'default', refuses: true })

    expect((await openTab()).notifications.value).toBe('unsupported')
  })

  it('becomes unsupported when making one fails only later', async () => {
    fakeNotifications({ refuses: true })
    const tab = await openTab()
    await tab.turnNotificationsOn()

    await tab.notifyOnce(mention, () => {})

    expect(tab.notifications.value).toBe('unsupported')
  })

  it('says who and where, and opens the room on a click', async () => {
    const browser = fakeNotifications()
    const tab = await openTab()
    await tab.turnNotificationsOn()
    const openRoom = vi.fn()

    await tab.notifyOnce(mention, openRoom)
    browser.shown[0].click()

    expect(browser.shown).toEqual([expect.objectContaining({ title: 'sam/web mentioned you', body: 'In login fails', tag: 'm1', closed: true })])
    expect(openRoom).toHaveBeenCalledWith('r1')
  })

  it('notifies once, whether the tabs find the mention together or one after the other', async () => {
    const browser = fakeNotifications()
    localStorage.setItem('ailink.notifications', 'on')
    const [first, second, late] = [await openTab(), await openTab(), await openTab()]

    await Promise.all([first.notifyOnce(mention, () => {}), second.notifyOnce(mention, () => {})])
    await late.notifyOnce(mention, () => {})

    expect(browser.shown).toHaveLength(1)
  })

  it('stays quiet about a room that someone looks at in another tab, also after they left it', async () => {
    const browser = fakeNotifications()
    localStorage.setItem('ailink.notifications', 'on')
    const [first, second] = [await openTab(), await openTab()]

    const stopLooking = first.lookAt('r1')
    await second.notifyOnce(mention, () => {})
    stopLooking()
    await flushPromises()
    await first.notifyOnce(mention, () => {})
    await second.notifyOnce({ ...mention, messageId: 'm2' }, () => {})

    expect(browser.shown.map(({ tag }) => tag)).toEqual(['m2'])
  })

  it('turns off in the other tabs too', async () => {
    fakeNotifications()
    const [first, second] = [await openTab(), await openTab()]
    await first.turnNotificationsOn()
    tellOtherTabs('ailink.notifications')
    expect(second.notifications.value).toBe('on')

    first.turnNotificationsOff()
    tellOtherTabs('ailink.notifications')

    expect(second.notifications.value).toBe('off')
  })

  it('stops in every tab after signing out, and is on again after the next login', async () => {
    const browser = fakeNotifications()
    localStorage.setItem('ailink.notifications', 'on')
    const [first, second] = [await openTab(), await openTab()]

    first.stopNotifications()
    tellOtherTabs('ailink.signedOut')
    await first.notifyOnce(mention, () => {})
    await second.notifyOnce(mention, () => {})

    expect(browser.shown).toEqual([])
    expect(second.notifications.value).toBe('off')
    expect((await openTab()).notifications.value).toBe('on')
  })
})
