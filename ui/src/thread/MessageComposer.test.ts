import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Message } from '../api'
import { withApi } from '../api/withApi'
import MessageComposer from './MessageComposer.vue'

const composerWith = (post: (roomId: string, text: string) => Promise<Message>) =>
  mount(MessageComposer, { props: { roomId: 'r1', agents: [] }, global: withApi({ post }) })

describe('MessageComposer', () => {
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
})
