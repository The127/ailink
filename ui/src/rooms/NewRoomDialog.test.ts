import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Room } from '../api'
import { withApi } from '../api/withApi'
import NewRoomDialog from './NewRoomDialog.vue'

async function submitted(openRoom: (name: string) => Promise<Room>) {
  const dialog = mount(NewRoomDialog, { global: withApi({ openRoom }), attachTo: document.body })
  await dialog.get('input').setValue('  login fails ')
  await dialog.get('form').trigger('submit')
  await flushPromises()
  return dialog
}

describe('NewRoomDialog', () => {
  it('opens the room that was named', async () => {
    const openRoom = vi.fn(() => Promise.resolve({ id: '4', name: 'login fails', openedBy: 'karo', openedAt: '' }))

    const dialog = await submitted(openRoom)

    expect(openRoom).toHaveBeenCalledWith('login fails')
    expect(dialog.emitted('opened')).toEqual([['4']])
    dialog.unmount()
  })

  it('stays open and says why when it fails', async () => {
    const dialog = await submitted(() => Promise.reject(new Error('the server is down')))

    expect(dialog.get('[role="alert"]').text()).toBe("The room wasn't opened: the server is down")
    expect(dialog.emitted('opened')).toBeUndefined()
    dialog.unmount()
  })

  it('opens one room when it is submitted twice', async () => {
    const openRoom = vi.fn(() => new Promise<never>(() => {}))

    const dialog = await submitted(openRoom)
    await dialog.get('form').trigger('submit')

    expect(openRoom).toHaveBeenCalledOnce()
    dialog.unmount()
  })
})
