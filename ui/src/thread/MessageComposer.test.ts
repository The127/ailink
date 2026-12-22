import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { clearDrafts, draftKey } from './drafts'
import MessageComposer from './MessageComposer.vue'

describe('MessageComposer', () => {
  beforeEach(() => sessionStorage.clear())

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

  const withDraft = (send: () => Promise<unknown> = () => Promise.resolve()) =>
    mount(MessageComposer, { props: { send, agents: [], draftKey: draftKey('sam', 'r1') } })

  it('still has unsent text after the page is loaded again', async () => {
    const before = withDraft()
    await before.get('textarea').setValue('half a thought')
    before.unmount()

    const after = withDraft()

    expect(after.get('textarea').element.value).toBe('half a thought')
  })

  it('forgets the text once it is sent', async () => {
    const before = withDraft()
    await before.get('textarea').setValue('hello')
    await before.get('form').trigger('submit')
    await flushPromises()

    const after = withDraft()

    expect(after.get('textarea').element.value).toBe('')
  })

  it('forgets unsent text when the drafts are cleared', async () => {
    const before = withDraft()
    await before.get('textarea').setValue('secret')
    before.unmount()

    clearDrafts()

    expect(withDraft().get('textarea').element.value).toBe('')
  })
})
