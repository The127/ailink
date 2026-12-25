import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { Room } from '../api'
import RoomList from './RoomList.vue'

const room = (id: string): Room => ({ id, name: `room ${id}`, openedBy: 'karo', openedAt: '2026-12-22T12:00:00Z' })

describe('RoomList', () => {
  it('shows how many questions wait in a room, and nothing where none do', () => {
    const list = mount(RoomList, {
      props: { rooms: [room('1'), room('2')], waiting: new Map([['2', 3]]) },
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    const [first, second] = list.findAll('li')

    expect(first.find('[role="img"]').exists()).toBe(false)
    expect(second.get('[role="img"]').attributes('aria-label')).toBe('3 waiting for you')
    expect(second.get('[role="img"]').text()).toBe('3')
  })

  it('says who invited you, only where you were not yet', () => {
    const list = mount(RoomList, {
      props: { rooms: [room('1'), { ...room('2'), invitedBy: 'sam' }], waiting: new Map() },
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    const [first, second] = list.findAll('li')

    expect(first!.text()).not.toContain('invited you')
    expect(second!.text()).toContain('sam invited you')
  })

  it('marks a room with new messages, also for a screen reader', () => {
    const list = mount(RoomList, {
      props: { rooms: [room('1'), { ...room('2'), unread: true }], waiting: new Map() },
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    const marks = list.findAll('li').map((item) => item.findAll('[role="img"]').map((mark) => mark.attributes('aria-label')))

    expect(marks).toEqual([[], ['new messages']])
  })

  it('has one mark for private messages too, and says which of the two it is', () => {
    const list = mount(RoomList, {
      props: { rooms: [{ ...room('1'), hasPrivateNews: true }, { ...room('2'), hasPrivateNews: true, unread: true }], waiting: new Map() },
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    const marks = list.findAll('li').map((item) => item.findAll('[role="img"]').map((mark) => mark.attributes('aria-label')))

    expect(marks).toEqual([['new private messages'], ['new messages, new private messages']])
  })
})
