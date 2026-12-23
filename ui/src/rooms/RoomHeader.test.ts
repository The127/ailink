import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Api, Room } from '../api'
import { withApi } from '../api/withApi'
import RoomHeader from './RoomHeader.vue'

const openRoom: Room = { id: '1', name: 'login fails', openedBy: 'karo', openedAt: '2026-12-22T12:00:00Z' }
const closedRoom: Room = { ...openRoom, closedBy: 'sam', closedAt: '2026-12-23T12:00:00Z' }

const headerOf = (room: Room, api: Partial<Api> = {}) => mount(RoomHeader, { props: { room }, global: withApi(api) })

describe('RoomHeader', () => {
  it('closes an open room', async () => {
    const closeRoom = vi.fn<Api['closeRoom']>().mockResolvedValue(closedRoom)
    const header = headerOf(openRoom, { closeRoom })

    expect(header.text()).not.toContain('Closed by')
    expect(header.get('button').text()).toBe('Close room')
    await header.get('button').trigger('click')

    expect(closeRoom).toHaveBeenCalledWith('1')
  })

  it('says who closed the room and when, and opens it again', async () => {
    const reopenRoom = vi.fn<Api['reopenRoom']>().mockResolvedValue(openRoom)
    const header = headerOf(closedRoom, { reopenRoom })

    expect(header.text()).toContain('Closed by sam, 23 Dec')
    expect(header.get('button').text()).toBe('Reopen room')
    await header.get('button').trigger('click')

    expect(reopenRoom).toHaveBeenCalledWith('1')
  })

  it('has another icon when the button reopens the room', () => {
    const closeIcon = headerOf(openRoom).get('button svg').html()
    const reopenIcon = headerOf(closedRoom).get('button svg').html()

    expect(closeIcon).not.toBe(reopenIcon)
  })

  it('says why the room was not closed', async () => {
    const header = headerOf(openRoom, { closeRoom: () => Promise.reject(new Error('the server is down')) })

    await header.get('button').trigger('click')
    await flushPromises()

    expect(header.get('[role="alert"]').text()).toBe("The room wasn't closed: the server is down")
  })
})
