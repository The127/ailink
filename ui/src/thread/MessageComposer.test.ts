import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { ApiError, type Message } from '../api'
import { withApi } from '../api/withApi'
import { restoreDrafts } from './drafts'
import { agreedBefore, FakeRecognition, installSpeech, onDevice, removeSpeech } from './fakeRecognition'
import MessageComposer from './MessageComposer.vue'

const composerWith = (post: (roomId: string, text: string) => Promise<Message>) =>
  mount(MessageComposer, { props: { roomId: 'r1', agents: [], me: 'karo' }, global: withApi({ post }) })

const sent: Message = { id: '1', author: 'karo', text: '', sentAt: '' }

describe('MessageComposer', () => {
  beforeEach(() => {
    sessionStorage.clear()
    restoreDrafts('karo')
  })

  it('has an icon on "Send"', () => {
    expect(composerWith(vi.fn()).get('button[type="submit"]').find('svg').exists()).toBe(true)
  })

  it('sends on Enter and empties the box', async () => {
    const post = vi.fn(() => Promise.resolve({ id: '1', author: 'karo', text: 'hello', sentAt: '' }))
    const composer = composerWith(post)

    await composer.get('textarea').setValue('hello')
    await composer.get('textarea').trigger('keydown', { key: 'Enter' })
    await flushPromises()

    expect(post).toHaveBeenCalledWith('r1', 'hello', undefined, [])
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

  it('links to your images when there is no space for more, and keeps the text', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:any(.*)*', component: { render: () => null } }] })
    const { plugins, provide } = withApi({ post: () => Promise.reject(new ApiError(409, 'there is no space for these images')) })
    const composer = mount(MessageComposer, { props: { roomId: 'r1', agents: [], me: 'karo' }, global: { plugins: [...plugins, router], provide } })

    await composer.get('textarea').setValue('look')
    await composer.get('form').trigger('submit')
    await flushPromises()

    expect(composer.get('[role="alert"]').text()).toBe("Your message wasn't sent: there is no space for these images. You can do that in your images.")
    expect(composer.get('[role="alert"] a').attributes('href')).toBe('/settings?setting=images')
    expect(composer.get('textarea').element.value).toBe('look')
  })

  it('sends once when Enter is pressed twice', async () => {
    const post = vi.fn(() => new Promise<never>(() => {}))
    const composer = composerWith(post)

    await composer.get('textarea').setValue('hello')
    await composer.get('textarea').trigger('keydown', { key: 'Enter' })
    await composer.get('textarea').trigger('keydown', { key: 'Enter' })

    expect(post).toHaveBeenCalledOnce()
  })

  // Mounts the box anew with the same requests, like after a switch between rooms.
  function roomsWith(post: (roomId: string, text: string) => Promise<Message>) {
    const global = withApi({ post })
    return (roomId: string) => mount(MessageComposer, { props: { roomId, agents: [], me: 'karo' }, global })
  }

  it('shows the draft of a room again when you come back to it', async () => {
    const show = roomsWith(vi.fn())
    const first = show('r1')
    await first.get('textarea').setValue('half a thought')
    first.unmount()

    const other = show('r2')
    expect(other.get('textarea').element.value).toBe('')
    other.unmount()

    expect(show('r1').get('textarea').element.value).toBe('half a thought')
  })

  it('keeps the draft for the next page load when sending fails', async () => {
    const composer = composerWith(() => Promise.reject(new Error('the login is over')))
    await composer.get('textarea').setValue('hello')
    await composer.get('form').trigger('submit')
    await flushPromises()
    composer.unmount()

    restoreDrafts('karo')

    expect(composerWith(vi.fn()).get('textarea').element.value).toBe('hello')
  })

  it.each([
    ['only what you added', 'hello\nand more', 'and more'],
    ['all of a text you changed', 'help', 'help'],
  ])('keeps %s while the message was being sent', async (_, typed, kept) => {
    let answer: (message: Message) => void = () => {}
    const composer = composerWith(() => new Promise((resolve) => (answer = resolve)))
    await composer.get('textarea').setValue('hello')
    await composer.get('form').trigger('submit')

    await composer.get('textarea').setValue(typed)
    answer(sent)
    await flushPromises()

    expect(composer.get('textarea').element.value).toBe(kept)
  })

  it('drops the draft of a message that was sent after you left the room', async () => {
    let answer: (message: Message) => void = () => {}
    const show = roomsWith(() => new Promise((resolve) => (answer = resolve)))
    const composer = show('r1')
    await composer.get('textarea').setValue('hello')
    await composer.get('form').trigger('submit')
    composer.unmount()

    answer(sent)
    await flushPromises()

    expect(show('r1').get('textarea').element.value).toBe('')
    expect(sessionStorage).toHaveLength(0)
  })

  it("doesn't send a message again when you come back while it is being sent", async () => {
    const post = vi.fn(() => new Promise<never>(() => {}))
    const show = roomsWith(post)
    const composer = show('r1')
    await composer.get('textarea').setValue('hello')
    await composer.get('form').trigger('submit')
    composer.unmount()

    await show('r1').get('form').trigger('submit')

    expect(post).toHaveBeenCalledOnce()
  })

  describe('with images', () => {
    const picture = (content = 'pixels', type = 'image/png') => new File([content], 'x.png', { type })
    const paste = (composer: ReturnType<typeof composerWith>, files: File[], text = '') =>
      composer.get('textarea').trigger('paste', { clipboardData: { files, getData: () => text } })
    const listed = (composer: ReturnType<typeof composerWith>) => composer.findAll('li img')

    beforeEach(() => {
      vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:draft')
      vi.spyOn(URL, 'revokeObjectURL').mockReturnValue()
    })
    afterEach(() => vi.restoreAllMocks())

    it('sends a pasted one with its description, and drops it then', async () => {
      const post = vi.fn(() => Promise.resolve(sent))
      const composer = composerWith(post)
      await paste(composer, [picture()])
      await composer.get('input[type="text"]').setValue('the dialog')
      await composer.get('textarea').setValue('look')

      await composer.get('form').trigger('submit')
      await vi.waitFor(() => expect(listed(composer)).toHaveLength(0))

      expect(post).toHaveBeenCalledWith('r1', 'look', undefined, [{ content: 'cGl4ZWxz', description: 'the dialog' }])
    })

    it('takes dropped ones, and lets you remove one', async () => {
      const composer = composerWith(vi.fn())
      await composer.get('form').trigger('drop', { dataTransfer: { types: ['Files'], files: [picture(), picture()] } })
      expect(listed(composer)).toHaveLength(2)

      await composer.get('button[aria-label="Remove image 1"]').trigger('click')

      expect(listed(composer)).toHaveLength(1)
    })

    it('pastes the text when a program also gives a picture of it', async () => {
      const composer = composerWith(vi.fn())

      await paste(composer, [picture()], 'copied text')

      expect(listed(composer)).toHaveLength(0)
    })

    it("says why it doesn't send images without a text", async () => {
      const post = vi.fn()
      const composer = composerWith(post)
      await paste(composer, [picture()])

      await composer.get('form').trigger('submit')

      expect(post).not.toHaveBeenCalled()
      expect(composer.get('[role="alert"]').text()).toBe('Write something to go with the images.')
    })

    it('keeps them when sending fails, and one added meanwhile', async () => {
      let answer: (message: Message) => void = () => {}
      const post = vi.fn(() => new Promise<Message>((resolve) => (answer = resolve))).mockRejectedValueOnce(new Error('too large'))
      const composer = composerWith(post)
      await paste(composer, [picture()])
      await composer.get('textarea').setValue('look')
      await composer.get('form').trigger('submit')
      await vi.waitFor(() => expect(composer.get('[role="alert"]').text()).toContain('too large'))
      expect(listed(composer)).toHaveLength(1)

      await composer.get('form').trigger('submit')
      await paste(composer, [picture()])
      await vi.waitFor(() => expect(post).toHaveBeenCalledTimes(2))
      answer(sent)
      await flushPromises()

      expect(listed(composer)).toHaveLength(1)
    })
  })

  describe('as a reply', () => {
    const say = (id: string, author: string, more: Partial<Message> = {}): Message => ({ id, author, text: `text of ${id}`, sentAt: '', ...more })
    const reply = async (composer: ReturnType<typeof composerWith>, message: Message) => {
      composer.vm.startReply(message)
      await flushPromises()
    }
    const text = (composer: ReturnType<typeof composerWith>) => composer.get('textarea').element.value
    const cancel = (composer: ReturnType<typeof composerWith>) => composer.findAll('button').find((button) => button.text() === 'Cancel reply')!.trigger('click')

    it('says which message it answers, sends that, and forgets it', async () => {
      const post = vi.fn(() => Promise.resolve(sent))
      const composer = composerWith(post)
      await composer.setProps({ messages: [say('7', 'sam')] })
      await composer.get('textarea').setValue('because')

      await reply(composer, say('7', 'sam'))
      const describedBy = composer.get('textarea').attributes('aria-describedby')
      expect(composer.get(`[id="${describedBy}"]`).text()).toBe('Replying to sam text of 7')
      expect(text(composer)).toBe('because')
      await composer.get('form').trigger('submit')
      await flushPromises()

      expect(post).toHaveBeenCalledWith('r1', 'because', '7', [])
      expect(composer.text()).not.toContain('Replying to')
    })

    it('can be cancelled without losing the draft', async () => {
      const post = vi.fn(() => Promise.resolve(sent))
      const composer = composerWith(post)
      await composer.get('textarea').setValue('because')
      await reply(composer, say('7', 'sam'))

      await cancel(composer)
      expect(text(composer)).toBe('because')
      await composer.get('form').trigger('submit')

      expect(post).toHaveBeenCalledWith('r1', 'because', undefined, [])
    })

    it('stays with the draft of its room', async () => {
      const show = roomsWith(vi.fn())
      const composer = show('r1')
      await reply(composer, say('7', 'sam'))
      composer.unmount()

      expect(show('r2').text()).not.toContain('Replying to')
      expect(show('r1').text()).toContain('Replying to sam')
    })

    it.each([
      ['because', '@karo/api because'],
      ['ask @karo/api, please', 'ask @karo/api, please'],
      ['ask @karo/api-2', '@karo/api ask @karo/api-2'],
    ])("puts an AI's name into the draft %j once", async (written, expected) => {
      const composer = composerWith(vi.fn())
      await composer.get('textarea').setValue(written)

      await reply(composer, say('7', 'karo/api'))

      expect(text(composer)).toBe(expected)
    })

    it('takes the name out again when nothing else was written', async () => {
      const composer = composerWith(vi.fn())

      await reply(composer, say('7', 'karo/api'))
      await reply(composer, say('8', 'sam/web'))
      expect(text(composer)).toBe('@sam/web ')
      await cancel(composer)

      expect(text(composer)).toBe('')
    })

    it('says so when the message is deleted meanwhile, and can still be sent', async () => {
      const post = vi.fn(() => Promise.resolve(sent))
      const composer = composerWith(post)
      await composer.get('textarea').setValue('because')
      await reply(composer, say('7', 'sam'))

      await composer.setProps({ messages: [say('7', 'sam', { text: '', deleted: true })] })
      expect(composer.text()).toContain('Replying to sam This message was deleted.')
      await composer.get('form').trigger('submit')

      expect(post).toHaveBeenCalledWith('r1', 'because', '7', [])
    })

    it('keeps another reply that was started while the message was being sent', async () => {
      let answer: (message: Message) => void = () => {}
      const composer = composerWith(() => new Promise((resolve) => (answer = resolve)))
      await composer.get('textarea').setValue('because')
      await reply(composer, say('7', 'sam'))
      await composer.get('form').trigger('submit')

      await reply(composer, say('8', 'lea'))
      answer(sent)
      await flushPromises()

      expect(composer.text()).toContain('Replying to lea')
    })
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
      expect(post).toHaveBeenCalledWith('r1', '1. milk\n2.', undefined, [])
    })

    it('ends the list on Shift+Enter in an empty item', async () => {
      const composer = composerWith(vi.fn())

      const pressed = await pressIn(composer, '- milk\n- ', shiftEnter)

      expect(pressed).toEqual({ value: '- milk\n', caret: 7, leftToBrowser: false })
    })

    it('still sends on Enter', async () => {
      const post = vi.fn(() => Promise.resolve({ id: '1', author: 'karo', text: '', sentAt: '' }))

      await pressIn(composerWith(post), '- milk', { key: 'Enter' })

      expect(post).toHaveBeenCalledWith('r1', '- milk', undefined, [])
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

  describe('dictation', () => {
    const button = (composer: ReturnType<typeof composerWith>, text: string) =>
      composer.findAll('button').find((found) => found.text() === text)!
    async function click(composer: ReturnType<typeof composerWith>, text: string) {
      await button(composer, text).trigger('click')
      await flushPromises()
    }
    // Clicks "Dictate" as someone who agreed before.
    async function dictate(post = vi.fn()) {
      installSpeech()
      agreedBefore('karo')
      const composer = composerWith(post)
      await click(composer, 'Dictate')
      return composer
    }
    const typed = (composer: ReturnType<typeof composerWith>) => composer.get('textarea').element.value

    afterEach(removeSpeech)

    it("has no dictation button when the browser can't turn speech into words", () => {
      const composer = composerWith(vi.fn())

      expect(composer.text()).not.toContain('Dictate')
    })

    it.each([
      ["on the browser's server", undefined, "Your browser may send what you say to its maker's server."],
      ['on the device', () => Promise.resolve('available'), 'What you say stays on this device.'],
    ])('says where the speech goes before the microphone starts, %s', async (_, available, expected) => {
      // arrange
      installSpeech(available && onDevice(available))
      const composer = composerWith(vi.fn())

      // act
      await click(composer, 'Dictate')

      // assert
      expect(composer.get('dialog').text()).toContain(expected)
      expect(FakeRecognition.sessions).toHaveLength(0)

      // act
      await click(composer, 'Start dictating')

      // assert
      expect(composer.find('dialog').exists()).toBe(false)
      expect(FakeRecognition.sessions).toHaveLength(1)
    })

    it('shows that it is listening, and where the speech goes, until you stop it', async () => {
      // act
      const composer = await dictate()

      // assert
      const sign = composer.findAll('[role="status"]').find((status) => status.text().startsWith('Listening.'))!
      expect(sign.text()).toBe("Listening. Your browser may send your speech to its maker's server.")
      expect(sign.classes()).not.toContain('unseen')
      expect(button(composer, 'Stop dictating').attributes('aria-pressed')).toBe('true')

      // act
      await click(composer, 'Stop dictating')

      // assert
      expect(composer.text()).not.toContain('Listening.')
    })

    it('puts what you say into the draft and sends nothing by itself', async () => {
      const post = vi.fn(() => Promise.resolve(sent))
      const composer = await dictate(post)

      FakeRecognition.session.say('hello there')
      await flushPromises()

      expect(typed(composer)).toBe('hello there')
      expect(post).not.toHaveBeenCalled()
    })

    it('stops when you send, and later words stay out of the box', async () => {
      // arrange
      const post = vi.fn(() => Promise.resolve(sent))
      const composer = await dictate(post)
      FakeRecognition.session.say('hello')

      // act
      await composer.get('textarea').trigger('keydown', { key: 'Enter' })
      await flushPromises()
      FakeRecognition.session.say('hello again')
      await flushPromises()

      // assert
      expect(post).toHaveBeenCalledWith('r1', 'hello', undefined, [])
      expect(FakeRecognition.session.aborts).toBe(1)
      expect(typed(composer)).toBe('')
    })

    it('leaves the draft of the next room alone after you changed rooms', async () => {
      // arrange
      const first = await dictate()
      first.unmount()
      const next = mount(MessageComposer, { props: { roomId: 'r2', agents: [], me: 'karo' }, global: withApi({}) })

      // act
      FakeRecognition.session.say('meant for the first room')
      await flushPromises()

      // assert
      expect(FakeRecognition.session.aborts).toBe(1)
      expect(typed(next)).toBe('')
    })

    it('lets you pick a name while it listens', async () => {
      // arrange
      const composer = await dictate()
      await composer.setProps({ agents: [{ id: '1', owner: 'sam', name: 'web', connected: true }] })

      // act
      await composer.get('textarea').setValue('@sam')

      // assert
      expect(composer.findAll('[role="option"]')).toHaveLength(1)
    })

    it('shows what went wrong', async () => {
      const composer = await dictate()

      FakeRecognition.session.fail('audio-capture')
      await flushPromises()

      expect(composer.get('[role="alert"]').text()).toContain("can't use a microphone")
    })
  })
})
