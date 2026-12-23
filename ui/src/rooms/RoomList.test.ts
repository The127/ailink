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
})
