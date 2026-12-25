import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { loadAgainAfter, type Api, type Room } from '../api'
import { withApi } from '../api/withApi'
import { useCloseRoom, useOpenRoom, useRenameRoom, useRooms } from './useRooms'

const room = (id: string): Room => ({ id, name: id, openedBy: 'karo', openedAt: '' })

function used(api: Partial<Api>) {
  const user = defineComponent({ setup: () => ({ list: useRooms(), opening: useOpenRoom(), closing: useCloseRoom(), renaming: useRenameRoom() }), template: '<i />' })
  return mount(user, { global: withApi(api) }).vm
}

describe('useRooms', () => {
  afterEach(() => vi.useRealTimers())

  it('keeps the list when reading it again fails, and goes on', async () => {
    vi.useFakeTimers()
    const rooms = vi
      .fn<Api['rooms']>()
      .mockResolvedValueOnce([room('first')])
      .mockRejectedValueOnce(new Error('the server is down'))
      .mockResolvedValue([room('second'), room('first')])
    const { list } = used({ rooms })
    await vi.advanceTimersByTimeAsync(0)

    await vi.advanceTimersByTimeAsync(loadAgainAfter)
    expect(rooms).toHaveBeenCalledTimes(2)
    expect(list.data.value).toEqual([room('first')])

    await vi.advanceTimersByTimeAsync(loadAgainAfter)
    expect(list.data.value).toEqual([room('second'), room('first')])
  })

  it('has the new room in the list when opening it is done', async () => {
    const stored: Room[] = []
    const { list, opening } = used({
      rooms: () => Promise.resolve([...stored]),
      openRoom: (name) => {
        stored.push(room(name))
        return Promise.resolve(room(name))
      },
    })
    await flushPromises()

    let listed: Room[] | undefined
    opening.mutate('login', { onSuccess: () => (listed = list.data.value) })
    await flushPromises()

    expect(listed).toEqual([room('login')])
  })

  it('has the name that someone else gave the room when renaming it was refused', async () => {
    let stored = room('login')
    const { list, renaming } = used({
      rooms: () => Promise.resolve([stored]),
      renameRoom: () => {
        stored = { ...stored, name: 'cookie gone' }
        return Promise.reject(new Error('the room has another name by now'))
      },
    })
    await flushPromises()

    renaming.mutate({ roomId: 'login', name: 'disk full', seenName: 'login' })
    await flushPromises()

    expect(list.data.value?.map(({ name }) => name)).toEqual(['cookie gone'])
  })

  it('shows the room as closed in the list when closing it is done', async () => {
    let stored = room('login')
    const { list, closing } = used({
      rooms: () => Promise.resolve([stored]),
      closeRoom: () => {
        stored = { ...stored, closedBy: 'sam', closedAt: '2026-12-23T12:00:00Z' }
        return Promise.resolve(stored)
      },
    })
    await flushPromises()

    let listed: Room[] | undefined
    closing.mutate({ roomId: 'login', closed: true }, { onSuccess: () => (listed = list.data.value) })
    await flushPromises()

    expect(listed).toEqual([{ ...room('login'), closedBy: 'sam', closedAt: '2026-12-23T12:00:00Z' }])
  })
})
