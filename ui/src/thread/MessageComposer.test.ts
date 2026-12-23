import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Message } from '../api'
import { withApi } from '../api/withApi'
import MessageComposer from './MessageComposer.vue'

const composerWith = (post: (roomId: string, text: string) => Promise<Message>) =>
  mount(MessageComposer, { props: { roomId: 'r1', agents: [] }, global: withApi({ post }) })

describe('MessageComposer', () => {
  it('has an icon on "Send"', () => {
    expect(composerWith(vi.fn()).get('button[type="submit"]').find('svg').exists()).toBe(true)
  })

  it('sends on Enter and empties the box', async () => {
    const post = vi.fn(() => Promise.resolve({ id: '1', author: 'karo', text: 'hello', sentAt: '' }))
    const composer = composerWith(post)

    await composer.get('textarea').setValue('hello')
    await composer.get('textarea').trigger('keydown', { key: 'Enter' })
    await flushPromises()

    expect(post).toHaveBeenCalledWith('r1', 'hello')
    expect(composer.get('textarea').element.value).toBe('')
  })

  it('keeps the text and says why when sending fails', async () => {
    const composer = composerWith(() => Promise.reject(new Error('the server is down')))

    await composer.get('textarea').setValue('hello')
    await composer.get('form').trigger('submit')
    await flushPromises()

    expect(composer.get('textarea').element.value).toBe('hello')
    expect(composer.get('[role="alert"]').text()).toBe("Your message wasn't sent: the server is down")
  })

  it('sends once when Enter is pressed twice', async () => {
    const post = vi.fn(() => new Promise<never>(() => {}))
    const composer = composerWith(post)

    await composer.get('textarea').setValue('hello')
    await composer.get('textarea').trigger('keydown', { key: 'Enter' })
    await composer.get('textarea').trigger('keydown', { key: 'Enter' })

    expect(post).toHaveBeenCalledOnce()
  })

  describe('in a list', () => {
    const shiftEnter = { key: 'Enter', shiftKey: true }

    // Puts the text in the box, presses the key and says whether the browser
    // still makes its own new line.
    async function pressIn(composer: ReturnType<typeof composerWith>, text: string, key: object, selectFrom = text.length) {
      const box = composer.get('textarea')
      await box.setValue(text)
      box.element.setSelectionRange(selectFrom, text.length)
      const event = new KeyboardEvent('keydown', { cancelable: true, ...key })
      box.element.dispatchEvent(event)
      await flushPromises()
      return { value: box.element.value, caret: box.element.selectionStart, leftToBrowser: !event.defaultPrevented }
    }

    it('starts the next item on Shift+Enter and sends it with the message', async () => {
      const post = vi.fn(() => Promise.resolve({ id: '1', author: 'karo', text: '', sentAt: '' }))
      const composer = composerWith(post)

      const pressed = await pressIn(composer, '1. milk', shiftEnter)
      await composer.get('form').trigger('submit')

      expect(pressed).toEqual({ value: '1. milk\n2. ', caret: 11, leftToBrowser: false })
      expect(post).toHaveBeenCalledWith('r1', '1. milk\n2.')
    })

    it('ends the list on Shift+Enter in an empty item', async () => {
      const composer = composerWith(vi.fn())

      const pressed = await pressIn(composer, '- milk\n- ', shiftEnter)

      expect(pressed).toEqual({ value: '- milk\n', caret: 7, leftToBrowser: false })
    })

    it('still sends on Enter', async () => {
      const post = vi.fn(() => Promise.resolve({ id: '1', author: 'karo', text: '', sentAt: '' }))

      await pressIn(composerWith(post), '- milk', { key: 'Enter' })

      expect(post).toHaveBeenCalledWith('r1', '- milk')
    })

    it.each([
      ['outside a list', 'milk', shiftEnter, 4],
      ['with selected text', '- milk', shiftEnter, 2],
      ['while an input method is composing', '- milk', { ...shiftEnter, isComposing: true }, 6],
    ])('leaves the new line to the browser %s', async (_, text, key, selectFrom) => {
      const pressed = await pressIn(composerWith(vi.fn()), text, key, selectFrom)

      expect(pressed).toEqual({ value: text, caret: selectFrom, leftToBrowser: true })
    })

    it('leaves the new line to the browser while names are suggested', async () => {
      const composer = composerWith(vi.fn())
      await composer.setProps({ agents: [{ id: '1', owner: 'sam', name: 'web', connected: true }] })

      const pressed = await pressIn(composer, '- @sam', shiftEnter)

      expect(composer.findAll('[role="option"]')).toHaveLength(1)
      expect(pressed.leftToBrowser).toBe(true)
    })
  })
})
