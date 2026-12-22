import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import NewRoomDialog from './NewRoomDialog.vue'

describe('NewRoomDialog', () => {
  it('opens the room that was named', async () => {
    const open = vi.fn(() => Promise.resolve({ id: '4', name: 'login fails', openedBy: 'karo', openedAt: '' }))
    const dialog = mount(NewRoomDialog, { props: { open }, attachTo: document.body })

    await dialog.get('input').setValue('  login fails ')
    await dialog.get('form').trigger('submit')
    await flushPromises()

    expect(open).toHaveBeenCalledWith('login fails')
    expect(dialog.emitted('opened')).toEqual([['4']])
    dialog.unmount()
  })
})
