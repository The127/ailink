import { describe, expect, it } from 'vitest'
import type { DraftImage } from './drafts'
import { addFiles, toNewImage } from './images'

const file = (type: string, size = 3) => new File([new Uint8Array(size)], 'x', { type })

describe('images of a draft', () => {
  it.each([
    ['another type', file('image/svg+xml'), 'Only PNG, JPEG, GIF and WebP images work.'],
    ['too much', file('image/png', 5 * 1024 * 1024 + 1), 'An image can have up to 5 MB.'],
  ])('leave out a file with %s, say why and keep the others', (_, bad, problem) => {
    const added = addFiles([], [bad, file('image/png')])

    expect(added.images.map((image) => image.file.type)).toEqual(['image/png'])
    expect(added.problem).toBe(problem)
  })

  it('are at most four, also when they come one after the other', () => {
    const three = addFiles([], [file('image/png'), file('image/gif'), file('image/webp')])

    const added = addFiles(three.images, [file('image/jpeg'), file('image/png')])

    expect(added.images.map((image) => image.file.type)).toEqual(['image/png', 'image/gif', 'image/webp', 'image/jpeg'])
    expect(new Set(added.images.map((image) => image.key)).size).toBe(4)
    expect(added.problem).toBe('A message can have up to 4 images.')
  })

  it.each([
    ['  the dialog ', 'the dialog'],
    ['  ', undefined],
  ])('are sent in Base64, without the name of the file, and described as "%s"', async (description, sent) => {
    const image: DraftImage = { key: 1, file: new File(['pixels'], 'secret name.png', { type: 'image/png' }), description }

    expect(await toNewImage(image)).toEqual({ content: 'cGl4ZWxz', description: sent })
  })
})
