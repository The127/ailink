import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { ApiError, type Api, type OwnImage, type OwnImages as OwnImageList } from '../api'
import { withApi } from '../api/withApi'
import OwnImages from './OwnImages.vue'

const megabyte = 1024 * 1024
const inRoom: OwnImage = { id: 'i1', bytes: 3.5 * megabyte, description: 'the error dialog', sentAt: '2026-12-22T12:00:00Z', roomName: 'login' }
const inLeftRoom: OwnImage = { id: 'i2', bytes: 2000, sentAt: '2026-12-01T12:00:00Z' }
const listOf = (images: OwnImage[], hasMore = false): OwnImageList => ({ usedBytes: 12 * megabyte, spaceBytes: 500 * megabyte, images, hasMore })

describe('the list of your images', () => {
  let comeNear = () => {}

  // The test browser has no layout, so nothing would ever come near. It can't show a
  // dialog on top of the page either.
  beforeEach(() => {
    const callbacks: ((entries: { isIntersecting: boolean }[]) => void)[] = []
    comeNear = () => callbacks.forEach((callback) => callback([{ isIntersecting: true }]))
    vi.stubGlobal(
      'IntersectionObserver',
      class {
        constructor(callback: (entries: { isIntersecting: boolean }[]) => void) {
          callbacks.push(callback)
        }
        observe() {}
        disconnect() {}
      },
    )
    vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:shown')
    vi.spyOn(URL, 'revokeObjectURL').mockReturnValue()
    HTMLDialogElement.prototype.showModal ??= () => {}
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  async function show(ownImages: Api['ownImages'], api: Partial<Api> = {}, address = '/') {
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
    await router.push(address)
    const { plugins, provide } = withApi({ ownImages, ...api })
    const list = mount(OwnImages, { global: { plugins: [...plugins, router], provide }, attachTo: document.body })
    onTestFinished(() => list.unmount())
    await flushPromises()
    const click = async (text: string) => {
      await list.findAll('dialog button').find((button) => button.text() === text)!.trigger('click')
      await flushPromises()
    }
    return { list, router, click }
  }

  it('says how much space they take, and how large, how old and where each one is', async () => {
    const { list } = await show(() => Promise.resolve(listOf([inRoom, inLeftRoom])))

    expect(list.get('[role="status"]').text()).toBe('Your images take 12 MB of 500 MB.')
    const [first, second] = list.findAll('li').map((entry) => entry.text())
    for (const fact of ['3.5 MB', 'the error dialog', 'In login', '22 Dec 2026']) expect(first).toContain(fact)
    for (const fact of ['2 KB', 'In a room that you left', '1 Dec 2026']) expect(second).toContain(fact)
    expect(list.text()).not.toContain('You have more')
  })

  it('says when there are more', async () => {
    const { list } = await show(() => Promise.resolve(listOf([inRoom], true)))

    expect(list.text()).toContain('You have more that are smaller.')
  })

  it('says that there are none without an empty list', async () => {
    const { list } = await show(() => Promise.resolve({ ...listOf([]), usedBytes: 0 }))

    expect(list.get('[role="status"]').text()).toBe('Your images take 0 KB of 500 MB.')
    expect(list.find('ul').exists()).toBe(false)
  })

  it("says why it can't be loaded", async () => {
    const { list } = await show(() => Promise.reject(new Error('the server is away')))

    expect(list.get('[role="alert"]').text()).toBe("Your images can't be loaded: the server is away")
  })

  it('loads each image only when the reader gets near it', async () => {
    const ownImage = vi.fn(() => Promise.resolve(new Blob(['pixels'], { type: 'image/png' })))
    const { list } = await show(() => Promise.resolve(listOf([inRoom, inLeftRoom])), { ownImage })
    expect(ownImage).not.toHaveBeenCalled()

    comeNear()
    await flushPromises()

    expect(ownImage.mock.calls).toEqual([['i1', expect.any(AbortSignal)], ['i2', expect.any(AbortSignal)]])
    expect(list.findAll('img').map((image) => image.attributes('alt'))).toEqual(['the error dialog', 'image without a description'])
  })

  it('says before deleting that the whole message goes, and Cancel keeps it', async () => {
    const deleteOwnImage = vi.fn()
    const { list, router, click } = await show(() => Promise.resolve(listOf([inRoom, inLeftRoom])), { deleteOwnImage })

    await list.get('[aria-label="Delete image without a description, 2 KB"]').trigger('click')
    await flushPromises()
    expect(list.get('dialog').text()).toContain('This deletes the whole message, with its text and all its images.')
    expect(list.get('dialog').text()).toContain('In a room that you left')
    await click('Cancel')

    expect(deleteOwnImage).not.toHaveBeenCalled()
    expect(list.find('dialog').exists()).toBe(false)
    expect(router.currentRoute.value.fullPath).toBe('/')
  })

  it.each([
    ['', () => Promise.resolve(undefined as never)],
    [' also when it was gone already', () => Promise.reject(new ApiError(404, 'there is no such image'))],
  ])('deletes it once, reads the list again and closes%s', async (_, answer) => {
    let stored = [inRoom, inLeftRoom]
    let finish = () => {}
    const deleteOwnImage = vi.fn(async () => {
      await new Promise<void>((resolve) => (finish = resolve))
      stored = [inRoom]
      return answer()
    })
    const { list, router, click } = await show(() => Promise.resolve(listOf(stored)), { deleteOwnImage }, '/?dialog=delete-image:i2')

    await click('Delete')
    await click('Delete')
    expect(deleteOwnImage).toHaveBeenCalledExactlyOnceWith('i2')
    finish()
    await flushPromises()

    expect(list.find('dialog').exists()).toBe(false)
    expect(list.findAll('li')).toHaveLength(1)
    expect(list.find('[role="alert"]').exists()).toBe(false)
    expect(router.currentRoute.value.fullPath).toBe('/')
    expect(document.activeElement).toBe(list.get('h2').element)
  })

  it('says why when it fails, and lets you try again', async () => {
    const deleteOwnImage = vi.fn(() => Promise.reject(new Error('the server is down')))
    const { list, click } = await show(() => Promise.resolve(listOf([inRoom])), { deleteOwnImage }, '/?dialog=delete-image:i1')

    await click('Delete')
    expect(list.get('dialog [role="alert"]').text()).toBe('Deleting failed: the server is down')
    await click('Delete')

    expect(deleteOwnImage).toHaveBeenCalledTimes(2)
    expect(list.findAll('li')).toHaveLength(1)
  })

  it("still says it when the message is gone, but not from the server's files", async () => {
    let stored = [inRoom]
    const deleteOwnImage = () => {
      stored = []
      return Promise.reject(new ApiError(500, "the server's files hold it"))
    }
    const { list, click } = await show(() => Promise.resolve(listOf(stored)), { deleteOwnImage }, '/?dialog=delete-image:i1')

    await click('Delete')

    expect(list.find('dialog').exists()).toBe(false)
    expect(list.get('[role="alert"]').text()).toBe("Deleting failed: the server's files hold it")
  })

  it('opens no dialog for an image that is not in the list', async () => {
    const { list } = await show(() => Promise.resolve(listOf([inRoom])), {}, '/?dialog=delete-image:i9')

    expect(list.find('dialog').exists()).toBe(false)
  })
})
