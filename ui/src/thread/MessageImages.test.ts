import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { withApi } from '../api/withApi'
import MessageImages from './MessageImages.vue'

describe('the images of a message', () => {
  let comeNear = () => {}

  // The test browser has no layout, so nothing would ever come near.
  beforeEach(() => {
    vi.stubGlobal(
      'IntersectionObserver',
      class {
        constructor(callback: (entries: { isIntersecting: boolean }[]) => void) {
          comeNear = () => callback([{ isIntersecting: true }])
        }
        observe() {}
        disconnect() {}
      },
    )
    vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:shown')
    vi.spyOn(URL, 'revokeObjectURL').mockReturnValue()
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  const show = (image: () => Promise<Blob>, description?: string) =>
    mount(MessageImages, {
      props: { roomId: 'r1', messageId: 'm1', author: 'sam', images: [{ id: 'i1', description }] },
      global: withApi({ image }),
    })
  const pixels = () => Promise.resolve(new Blob(['pixels'], { type: 'image/png' }))

  it('load only when the reader gets near them', async () => {
    const image = vi.fn(pixels)
    const images = show(image, 'the error dialog')
    await flushPromises()
    expect(image).not.toHaveBeenCalled()

    comeNear()
    await flushPromises()

    expect(image).toHaveBeenCalledExactlyOnceWith('r1', 'm1', 'i1', expect.any(AbortSignal))
    expect(images.get('img').attributes()).toMatchObject({ src: 'blob:shown', alt: 'the error dialog' })
  })

  it('have a text for screen readers without a description too', async () => {
    const images = show(pixels)

    comeNear()
    await flushPromises()

    expect(images.get('img').attributes('alt')).toBe('Image by sam, without a description')
  })

  it("don't stay in the browser's memory once their message is gone", async () => {
    const images = show(pixels)
    comeNear()
    await flushPromises()

    images.unmount()

    expect(URL.revokeObjectURL).toHaveBeenCalledExactlyOnceWith('blob:shown')
  })

  it('can be tried again after a failure', async () => {
    const image = vi.fn(pixels).mockRejectedValueOnce(new Error('the server is down'))
    const images = show(image)
    comeNear()
    await flushPromises()
    expect(images.text()).toContain("Can't show the image.")

    await images.get('button').trigger('click')
    await flushPromises()

    expect(images.find('img').exists()).toBe(true)
  })
})
