import { useQuery } from '@tanstack/vue-query'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import type { Api } from '../api'
import { withApi } from '../api/withApi'
import { fakeChanges } from './fakeChanges'
import { fakeNotifications } from './fakeNotifications'
import { restoreNotifications, stopNotifications, turnNotificationsOn } from './notifications'
import { useChanges } from './useChanges'

let visibility: DocumentVisibilityState

function show(state: DocumentVisibilityState) {
  visibility = state
  document.dispatchEvent(new Event('visibilitychange'))
  return flushPromises()
}

describe('useChanges', () => {
  const tabs: { unmount: () => void }[] = []

  // A tab that shows the rooms and the questions.
  async function openTab(changes: Api['changes']) {
    const rooms = vi.fn(() => Promise.resolve([]))
    const questions = vi.fn(() => Promise.resolve([]))
    const Tab = defineComponent({
      setup() {
        useChanges()
        useQuery({ queryKey: ['rooms'], queryFn: rooms })
        useQuery({ queryKey: ['questions'], queryFn: questions })
      },
      render: () => null,
    })
    const tab = mount(Tab, { global: withApi({ changes }) })
    tabs.push(tab)
    await flushPromises()
    rooms.mockClear()
    questions.mockClear()
    return { rooms, questions, tab }
  }

  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
    visibility = 'visible'
    vi.spyOn(document, 'visibilityState', 'get').mockImplementation(() => visibility)
  })
  afterEach(() => {
    stopNotifications()
    tabs.splice(0).forEach((tab) => tab.unmount())
    vi.useRealTimers()
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
  })

  it('loads only what changed, and then waits again from there', async () => {
    const { changes, tell } = fakeChanges()
    const { rooms, questions } = await openTab(changes)

    tell('questions')
    await flushPromises()

    expect(questions).toHaveBeenCalledOnce()
    expect(rooms).not.toHaveBeenCalled()
    expect(changes.mock.calls.map(([mark]) => mark)).toEqual([undefined, '0', '1'])
  })

  it('loads everything again after the connection was lost', async () => {
    const { changes } = fakeChanges()
    changes.mockResolvedValueOnce({ mark: '0', lists: [] }).mockRejectedValueOnce(new Error('offline'))
    const { rooms, questions } = await openTab(changes)
    expect(rooms).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(2000)

    expect(rooms).toHaveBeenCalledOnce()
    expect(questions).toHaveBeenCalledOnce()
  })

  it('loads a changed list again until it works', async () => {
    const { changes, tell } = fakeChanges()
    const { questions } = await openTab(changes)
    questions.mockRejectedValueOnce(new Error('offline'))

    tell('questions')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(2000)

    expect(questions).toHaveBeenCalledTimes(2)
  })

  it('stops waiting while the tab is hidden, and then loads what changed meanwhile', async () => {
    const { changes, tell } = fakeChanges()
    await openTab(changes)

    await show('hidden')
    tell('questions')
    await flushPromises()
    const [, whileHidden] = changes.mock.calls
    expect(whileHidden[1].aborted).toBe(true)
    expect(changes).toHaveBeenCalledTimes(2)
    await show('visible')

    expect(changes.mock.calls.map(([mark]) => mark)).toEqual([undefined, '0', '0', '1'])
  })

  it('stops waiting when the tab goes away', async () => {
    const { changes } = fakeChanges()
    const { tab } = await openTab(changes)

    tab.unmount()

    expect(changes.mock.lastCall?.[1].aborted).toBe(true)
  })

  it('lets one hidden tab wait for all while notifications are on, and another one when it closes', async () => {
    fakeNotifications()
    restoreNotifications()
    await turnNotificationsOn()
    await show('hidden')
    const [first, second] = [fakeChanges(), fakeChanges()]

    const { tab } = await openTab(first.changes)
    await openTab(second.changes)
    expect(first.changes).toHaveBeenCalled()
    expect(second.changes).not.toHaveBeenCalled()
    tab.unmount()
    await flushPromises()

    expect(second.changes).toHaveBeenCalled()
  })
})
