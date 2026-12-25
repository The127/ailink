import { flushPromises, mount } from '@vue/test-utils'
import { beforeAll, describe, expect, it, onTestFinished, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { Api, Room } from '../api'
import { withApi } from '../api/withApi'
import { DeleteRoom } from '.'

const room: Room = { id: 'r1', name: 'Login fails', openedBy: 'karo', openedAt: '2026-12-22T12:00:00Z' }

beforeAll(() => {
  // The test browser can't show a dialog on top of the page.
  HTMLDialogElement.prototype.showModal ??= () => {}
})

// What the person me sees in a room that karo manages.
async function deletionOf(me: string, deleteRoom: Api['deleteRoom'] = vi.fn(), address = '/') {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
  await router.push(address)
  const members = () => Promise.resolve([{ id: '1', username: 'karo', manages: true }, { id: '2', username: 'sam' }])
  const { plugins, provide } = withApi({ members, deleteRoom })
  const leave = vi.fn()
  const wrapper = mount(DeleteRoom, { props: { room, me, leave }, global: { plugins: [...plugins, router], provide } })
  onTestFinished(() => wrapper.unmount())
  await flushPromises()
  const confirm = async (typedName: string) => {
    await wrapper.get('dialog input').setValue(typedName)
    await wrapper.get('dialog form').trigger('submit')
    await flushPromises()
  }
  return { wrapper, confirm, leave }
}

const dialogAddress = '/?dialog=delete-room'

describe('deleting a room', () => {
  it('is offered to who manages the room, and asks first', async () => {
    const deleteRoom = vi.fn<Api['deleteRoom']>()
    const { wrapper } = await deletionOf('karo', deleteRoom)

    await wrapper.get('button').trigger('click')
    await flushPromises()

    expect(wrapper.get('dialog').text()).toContain('Delete this room?')
    expect(wrapper.get('dialog').text()).toContain('Login fails')
    expect(deleteRoom).not.toHaveBeenCalled()
  })

  it('is offered to nobody else, also not by the address', async () => {
    const { wrapper } = await deletionOf('sam', vi.fn(), dialogAddress)

    expect(wrapper.find('button').exists()).toBe(false)
    expect(wrapper.find('dialog').exists()).toBe(false)
  })

  it('keeps the room if the name is another one', async () => {
    const deleteRoom = vi.fn<Api['deleteRoom']>()
    const { wrapper, confirm } = await deletionOf('karo', deleteRoom, dialogAddress)

    await confirm('Upload fails')

    expect(deleteRoom).not.toHaveBeenCalled()
    expect(wrapper.get('dialog [role="alert"]').text()).toBe("That isn't the room's name, so nothing was deleted.")
  })

  it('deletes the room after its name, whatever the case and the spaces around it', async () => {
    const deleteRoom = vi.fn<Api['deleteRoom']>().mockResolvedValue(undefined)
    const { confirm, leave } = await deletionOf('karo', deleteRoom, dialogAddress)

    await confirm(' login  fails ')

    expect(deleteRoom).toHaveBeenCalledExactlyOnceWith('r1')
    expect(leave).toHaveBeenCalledExactlyOnceWith('r1')
  })

  it('deletes the room once when the dialog is submitted twice', async () => {
    const deleteRoom = vi.fn<Api['deleteRoom']>(() => new Promise(() => {}))
    const { confirm, leave } = await deletionOf('karo', deleteRoom, dialogAddress)

    await confirm('Login fails')
    await confirm('Login fails')

    expect(deleteRoom).toHaveBeenCalledOnce()
    expect(leave).not.toHaveBeenCalled()
  })

  it('leaves the room also when the list of rooms dropped it before the answer', async () => {
    let answer: () => void = () => {}
    const deleteRoom = vi.fn<Api['deleteRoom']>(() => new Promise((resolve) => (answer = () => resolve(undefined))))
    const { wrapper, confirm, leave } = await deletionOf('karo', deleteRoom, dialogAddress)

    await confirm('Login fails')
    wrapper.unmount()
    answer()
    await flushPromises()

    expect(leave).toHaveBeenCalledExactlyOnceWith('r1')
  })

  it('says why the room was not deleted, and stays open for another try', async () => {
    const { wrapper, confirm, leave } = await deletionOf('karo', () => Promise.reject(new Error('the server is down')), dialogAddress)

    await confirm('Login fails')

    expect(wrapper.get('dialog [role="alert"]').text()).toBe("The room wasn't deleted: the server is down")
    expect(leave).not.toHaveBeenCalled()
  })
})
