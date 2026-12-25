import { flushPromises, mount } from '@vue/test-utils'
import { beforeAll, describe, expect, it, onTestFinished, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { ApiError, type Api, type Room } from '../api'
import { withApi } from '../api/withApi'
import RoomHeader from './RoomHeader.vue'

const openRoom: Room = { id: '1', name: 'login fails', openedBy: 'karo', openedAt: '2026-12-22T12:00:00Z' }
const closedRoom: Room = { ...openRoom, closedBy: 'sam', closedAt: '2026-12-23T12:00:00Z' }

beforeAll(() => {
  // The test browser can't show a dialog on top of the page.
  HTMLDialogElement.prototype.showModal ??= () => {}
})

async function headerOf(room: Room, api: Partial<Api> = {}) {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
  await router.push('/')
  const { plugins, provide } = withApi(api)
  const header = mount(RoomHeader, { props: { room }, global: { plugins: [...plugins, router], provide } })
  onTestFinished(() => header.unmount())
  return header
}

type Header = Awaited<ReturnType<typeof headerOf>>

const closeButton = (header: Header) => header.get('header > button')

async function openRenaming(header: Header) {
  await header.get('.name button').trigger('click')
  await flushPromises()
}

async function rename(header: Header, name: string) {
  await header.get('dialog input').setValue(name)
  await submitAgain(header)
}

async function submitAgain(header: Header) {
  await header.get('dialog form').trigger('submit')
  await flushPromises()
}

describe('RoomHeader', () => {
  it('closes an open room', async () => {
    const closeRoom = vi.fn<Api['closeRoom']>().mockResolvedValue(closedRoom)
    const header = await headerOf(openRoom, { closeRoom })

    expect(header.text()).not.toContain('Closed by')
    expect(closeButton(header).text()).toBe('Close room')
    await closeButton(header).trigger('click')

    expect(closeRoom).toHaveBeenCalledWith('1')
  })

  it('says who closed the room and when, and opens it again', async () => {
    const reopenRoom = vi.fn<Api['reopenRoom']>().mockResolvedValue(openRoom)
    const header = await headerOf(closedRoom, { reopenRoom })

    expect(header.text()).toContain('Closed by sam, 23 Dec')
    expect(closeButton(header).text()).toBe('Reopen room')
    await closeButton(header).trigger('click')

    expect(reopenRoom).toHaveBeenCalledWith('1')
  })

  it('has another icon when the button reopens the room', async () => {
    const closeIcon = closeButton(await headerOf(openRoom)).get('svg').html()
    const reopenIcon = closeButton(await headerOf(closedRoom)).get('svg').html()

    expect(closeIcon).not.toBe(reopenIcon)
  })

  it('says why the room was not closed', async () => {
    const header = await headerOf(openRoom, { closeRoom: () => Promise.reject(new Error('the server is down')) })

    await closeButton(header).trigger('click')
    await flushPromises()

    expect(header.get('[role="alert"]').text()).toBe("The room wasn't closed: the server is down")
  })

  it('renames the room, starting from the name it has', async () => {
    const renameRoom = vi.fn<Api['renameRoom']>().mockResolvedValue({ ...openRoom, name: 'disk full' })
    const header = await headerOf(openRoom, { renameRoom })

    await openRenaming(header)
    expect(header.get<HTMLInputElement>('dialog input').element.value).toBe('login fails')
    await rename(header, '  disk full ')

    expect(renameRoom).toHaveBeenCalledExactlyOnceWith('1', 'disk full', 'login fails')
    await vi.waitFor(() => expect(header.find('dialog').exists()).toBe(false))
  })

  it('sends the name that was there when the dialog opened, also if the room has another one by now', async () => {
    const renameRoom = vi.fn<Api['renameRoom']>(() => new Promise(() => {}))
    const header = await headerOf(openRoom, { renameRoom })

    await openRenaming(header)
    await header.setProps({ room: { ...openRoom, name: 'cookie gone' } })
    await rename(header, 'disk full')

    expect(renameRoom).toHaveBeenCalledExactlyOnceWith('1', 'disk full', 'login fails')
  })

  it('says which name the room has when someone else was faster, and replaces that one on another try', async () => {
    const renameRoom = vi.fn<Api['renameRoom']>().mockRejectedValue(new ApiError(409, 'the room has another name by now'))
    const header = await headerOf(openRoom, { renameRoom })

    await openRenaming(header)
    await rename(header, 'disk full')
    await header.setProps({ room: { ...openRoom, name: 'cookie gone' } })

    expect(header.get('dialog [role="alert"]').text()).toContain("The room wasn't renamed: the room has another name by now")
    expect(header.get('dialog [role="alert"]').text()).toContain("It's called “cookie gone” now.")
    expect(header.get<HTMLInputElement>('dialog input').element.value).toBe('disk full')

    await submitAgain(header)
    expect(renameRoom).toHaveBeenLastCalledWith('1', 'disk full', 'cookie gone')
  })

  it('renames the room once when the dialog is submitted twice', async () => {
    const renameRoom = vi.fn<Api['renameRoom']>(() => new Promise(() => {}))
    const header = await headerOf(openRoom, { renameRoom })

    await openRenaming(header)
    await rename(header, 'disk full')
    await submitAgain(header)

    expect(renameRoom).toHaveBeenCalledOnce()
  })
})
