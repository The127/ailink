import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import FindRoomDialog from './FindRoomDialog.vue'

const rooms = ['Login fails', 'Slow build', 'Login page is empty'].map((name, index) => ({ id: `${index}`, name, openedBy: 'karo', openedAt: '' }))

enableAutoUnmount(afterEach)

async function dialogWith(typed: string) {
  const dialog = mount(FindRoomDialog, { props: { rooms }, attachTo: document.body })
  await dialog.get('input').setValue(typed)
  await flushPromises()
  return { dialog, names: () => dialog.findAll('[role="option"]').map((option) => option.text()) }
}

describe('FindRoomDialog', () => {
  it('finds rooms by a part of their name', async () => {
    const { names } = await dialogWith('LOGIN')

    expect(names()).toEqual(['Login fails', 'Login page is empty'])
  })

  it('opens the room that is chosen with the keyboard', async () => {
    const { dialog } = await dialogWith('login')

    await dialog.get('input').trigger('keydown', { key: 'ArrowDown' })
    await dialog.get('input').trigger('keydown', { key: 'Enter' })

    expect(dialog.emitted('picked')).toEqual([['2']])
  })

  it('still opens the room with Enter when the list moves away from the pointer', async () => {
    const { dialog } = await dialogWith('slow')

    // The browser tells every element that the pointer has left.
    for (const element of dialog.element.querySelectorAll('*')) element.dispatchEvent(new PointerEvent('pointerleave'))
    await dialog.get('input').trigger('keydown', { key: 'Enter' })

    expect(dialog.emitted('picked')).toEqual([['1']])
  })

  it('finds closed rooms too and marks them', async () => {
    const closedRoom = { id: '3', name: 'Login is slow', openedBy: 'karo', openedAt: '', closedBy: 'sam', closedAt: '2026-12-23T12:00:00Z' }
    const { dialog, names } = await dialogWith('login')

    await dialog.setProps({ rooms: [...rooms, closedRoom] })

    expect(names()).toEqual(['Login fails', 'Login page is empty', 'Login is slow Closed'])
  })

  it('says when no room fits', async () => {
    const { dialog, names } = await dialogWith('zebra')

    expect(names()).toEqual([])
    expect(dialog.get('[role="status"]').text()).toBe('No room has that in its name.')
  })
})
