import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import type { Api, Room } from '../api'
import { withApi } from '../api/withApi'
import { useReadPosition } from './useReadPosition'
import { useRooms } from './useRooms'

const room = (unread: boolean): Room => ({ id: 'r1', name: 'login', openedBy: 'karo', openedAt: '', unread })

function used(markRead: Api['markRead'], rooms: Api['rooms'] = () => Promise.resolve([])) {
  const user = defineComponent({ setup: () => ({ list: useRooms(), readUpTo: useReadPosition() }), template: '<i />' })
  const wrapper = mount(user, { global: withApi({ markRead, rooms }) })
  return { wrapper, list: wrapper.vm.list, readUpTo: wrapper.vm.readUpTo }
}

describe('useReadPosition', () => {
  afterEach(() => vi.useRealTimers())

  it('sends each message once', async () => {
    const markRead = vi.fn<Api['markRead']>().mockResolvedValue(undefined)
    const { readUpTo } = used(markRead)

    for (const id of ['1', '1', '2', '2']) void readUpTo('r1', id)
    void readUpTo('r2', '3')
    await flushPromises()

    expect(markRead.mock.calls).toEqual([['r1', '1'], ['r1', '2'], ['r2', '3']])
  })

  it('takes the mark off the list right away', async () => {
    let unread = true
    const { list, readUpTo } = used(
      () => {
        unread = false
        return Promise.resolve()
      },
      () => Promise.resolve([room(unread)]),
    )
    await flushPromises()
    expect(list.data.value).toEqual([room(true)])

    void readUpTo('r1', '1')
    await flushPromises()

    expect(list.data.value).toEqual([room(false)])
  })

  it('tries again after a failure, but not when there is a newer message or after signing out', async () => {
    vi.useFakeTimers()
    const markRead = vi.fn<Api['markRead']>().mockRejectedValue(new Error('offline'))
    const { wrapper, readUpTo } = used(markRead)

    void readUpTo('r1', '1')
    await vi.advanceTimersByTimeAsync(2000)
    expect(markRead.mock.calls).toEqual([['r1', '1'], ['r1', '1']])

    void readUpTo('r1', '2')
    await vi.advanceTimersByTimeAsync(2000)
    expect(markRead.mock.calls.slice(2)).toEqual([['r1', '2'], ['r1', '2']])

    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(10000)
    expect(markRead).toHaveBeenCalledTimes(4)
  })
})
