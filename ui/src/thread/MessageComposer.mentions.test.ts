import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { withApi } from '../api/withApi'
import { restoreDrafts } from './drafts'
import MessageComposer from './MessageComposer.vue'

const agents = [
  { id: '1', owner: 'sam', name: 'web', connected: false },
  { id: '2', owner: 'karo', name: 'docs', connected: true },
  { id: '3', owner: 'karo', name: 'api', connected: true },
]

enableAutoUnmount(afterEach)
beforeEach(() => {
  sessionStorage.clear()
  restoreDrafts('karo')
})

function composer() {
  const post = vi.fn(() => Promise.resolve({ id: '1', author: 'karo', text: '', sentAt: '' }))
  const wrapper = mount(MessageComposer, { props: { roomId: 'r1', agents, me: 'karo' }, global: withApi({ post }), attachTo: document.body })
  const box = wrapper.get('textarea')
  // Puts the text in the box with the caret where the | is, or at the end.
  async function type(marked: string) {
    const at = marked.includes('|') ? marked.indexOf('|') : marked.length
    await box.trigger('focus')
    box.element.value = marked.replace('|', '')
    box.element.setSelectionRange(at, at)
    await box.trigger('input')
  }
  async function press(key: string, more: Record<string, unknown> = {}) {
    await box.trigger('keydown', { key, ...more })
    await flushPromises()
  }
  const options = () => wrapper.findAll('[role="option"]').map((option) => option.text())
  const chosen = () => wrapper.find('[role="option"][aria-selected="true"]')
  return { wrapper, box, post, type, press, options, chosen }
}

describe('MessageComposer suggestions', () => {
  it('offers the AIs of the room after an @, listening ones first', async () => {
    const { type, options } = composer()

    await type('hi @')

    expect(options()).toEqual(['karo/api', 'karo/docs', 'sam/web Not connected'])
  })

  it.each(['@ka', '@KARO/', '@do', 'ask\n@do'])('matches the owner or the session name for %j', async (text) => {
    const { type, options } = composer()

    await type(text)

    expect(options()).toContain('karo/docs')
    expect(options()).not.toContain('sam/web Not connected')
  })

  it.each(['mail admin@ka', 'hello', '@nobody', '@ka later', '@karo/api'])('offers nothing for %j', async (text) => {
    const { type, options } = composer()

    await type(text)

    expect(options()).toEqual([])
  })

  it('picks with the arrows and Enter without sending', async () => {
    const { box, post, type, press } = composer()

    await type('hi @ka')
    await press('ArrowDown')
    await press('Enter')

    expect(box.element.value).toBe('hi @karo/docs ')
    expect(box.element.selectionStart).toBe('hi @karo/docs '.length)
    expect(post).not.toHaveBeenCalled()
  })

  it('wraps around with the arrows', async () => {
    const { type, press, chosen } = composer()

    await type('@')
    await press('ArrowUp')

    expect(chosen().text()).toContain('sam/web')
  })

  it('replaces the whole name around the caret', async () => {
    const { box, type, press } = composer()

    await type('@ka|ro/a please')
    await press('Enter')

    expect(box.element.value).toBe('@karo/api please')
    expect(box.element.selectionStart).toBe('@karo/api '.length)
  })

  it.each(['@karo.k/a| please', '@ka|ro.k/a please', '@karo.| please'])('replaces a name with a dot in %j', async (text) => {
    const { wrapper, box, type, press } = composer()
    await wrapper.setProps({ agents: [{ id: '4', owner: 'karo.k', name: 'api', connected: true }] })

    await type(text)
    await press('Enter')

    expect(box.element.value).toBe('@karo.k/api please')
  })

  it('picks with the mouse', async () => {
    const { wrapper, box, type, options } = composer()

    await type('@')
    await wrapper.findAll('[role="option"]')[2].trigger('click')

    expect(box.element.value).toBe('@sam/web ')
    expect(options()).toEqual([])
  })

  it('sends on Enter once the list is closed with Escape', async () => {
    const { post, type, press, options } = composer()

    await type('thanks @karo')
    await press('Escape')
    expect(options()).toEqual([])
    await press('Enter')

    expect(post).toHaveBeenCalledWith('r1', 'thanks @karo', undefined, [])
  })

  it('stays closed for the mention you pressed Escape on, not for the next', async () => {
    const { type, press, options } = composer()

    await type('@k')
    await press('Escape')
    await type('@ka')
    expect(options()).toEqual([])
    await type('@ka and @sa')

    expect(options()).toEqual(['sam/web Not connected'])
  })

  it('offers names again in the message after one you closed the list in', async () => {
    const { type, press, options } = composer()

    await type('@k')
    await press('Escape')
    await press('Enter')
    await type('@sa')

    expect(options()).toEqual(['sam/web Not connected'])
  })

  it('leaves Shift+Enter and a composing input method alone', async () => {
    const { box, post, type, press } = composer()

    await type('@ka')
    await press('Enter', { shiftKey: true })
    await press('Enter', { isComposing: true })

    expect(box.element.value).toBe('@ka')
    expect(post).not.toHaveBeenCalled()
  })

  it('closes when you leave the box', async () => {
    const { box, type, options } = composer()

    await type('@')
    await box.trigger('blur')

    expect(options()).toEqual([])
  })

  it('tells a screen reader about the list and the chosen name', async () => {
    const { wrapper, box, type, press, chosen } = composer()
    const list = wrapper.get('[role="listbox"]')
    const status = wrapper.get('[role="status"]')
    expect(box.attributes('aria-autocomplete')).toBe('list')
    expect(box.attributes('aria-controls')).toBe(list.attributes('id'))
    expect(box.attributes('aria-activedescendant')).toBeUndefined()
    expect(status.text()).toBe('')

    await type('@ka')
    await press('ArrowDown')

    expect(box.attributes('aria-activedescendant')).toBe(chosen().attributes('id'))
    expect(status.text()).toBe('2 names suggested. Choose with the up and down arrows, then press Enter.')
  })
})
