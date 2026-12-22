import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import MessageComposer from './MessageComposer.vue'

describe('MessageComposer', () => {
  it('sends on Enter and empties the box', async () => {
    const send = vi.fn(() => Promise.resolve())
    const composer = mount(MessageComposer, { props: { send, agents: [] } })

    await composer.get('textarea').setValue('hello')
    await composer.get('textarea').trigger('keydown', { key: 'Enter' })
    await flushPromises()

    expect(send).toHaveBeenCalledWith('hello')
    expect(composer.get('textarea').element.value).toBe('')
  })

  it('keeps the text and says why when sending fails', async () => {
    const composer = mount(MessageComposer, { props: { send: () => Promise.reject(new Error('the server is down')), agents: [] } })

    await composer.get('textarea').setValue('hello')
    await composer.get('form').trigger('submit')
    await flushPromises()

    expect(composer.get('textarea').element.value).toBe('hello')
    expect(composer.text()).toContain('the server is down')
  })
})
