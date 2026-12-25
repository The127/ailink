import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest'
import type { Api } from '../api'
import { withApi } from '../api/withApi'
import InvitePersonDialog from './InvitePersonDialog.vue'

const known = ['karo-api', 'lea', 'sam', 'sam.smith', 'Samira'].map((username) => ({ username }))

enableAutoUnmount(afterEach)

beforeAll(() => {
  // The test browser can't show a dialog on top of the page.
  HTMLDialogElement.prototype.showModal ??= () => {}
})

async function invitation(api: Partial<Api> = {}) {
  const invitePerson = vi.fn((_: string, username: string) => Promise.resolve({ id: '9', username }))
  const suggestPeople = vi.fn(() => Promise.resolve(known))
  const checkUsername = () => Promise.resolve({ hasUsedAilink: true })
  const dialog = mount(InvitePersonDialog, {
    props: { roomId: 'r1' },
    global: withApi({ invitePerson, suggestPeople, checkUsername, ...api }),
    attachTo: document.body,
  })
  await flushPromises()
  const field = dialog.get('input')
  // Returns whether the browser goes on with the key, like submitting on Enter.
  async function press(key: string, more: KeyboardEventInit = {}) {
    const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...more })
    const goesOn = field.element.dispatchEvent(event)
    await flushPromises()
    return goesOn
  }
  const names = () => dialog.findAll('[role="option"]').map((option) => option.text())
  const chosen = () => dialog.findAll('[role="option"][aria-selected="true"]').map((option) => option.text())
  return { dialog, field, invitePerson, suggestPeople, press, names, chosen }
}

describe('suggesting people to invite', () => {
  it('asks for the room, and suggests nobody before you type', async () => {
    const { field, suggestPeople, names } = await invitation()

    expect(suggestPeople).toHaveBeenCalledExactlyOnceWith('r1')
    expect(names()).toEqual([])
    expect(field.attributes('aria-expanded')).toBe('false')
  })

  it.each([
    ['sam', ['sam', 'sam.smith', 'Samira']],
    ['SAMI', ['Samira']],
    ['smith', ['sam.smith']],
    ['-', ['karo-api']],
    ['nobody', []],
    ['', []],
  ])('finds people by a part of their name: %j', async (typed, found) => {
    const { field, names } = await invitation()

    await field.setValue(typed)

    expect(names()).toEqual(found)
  })

  it('has nothing to suggest once the only match is typed in full, but does for one in other letters', async () => {
    const { field, names } = await invitation()

    await field.setValue('lea')
    expect(names()).toEqual([])

    await field.setValue('Lea')
    expect(names()).toEqual(['lea'])
  })

  it('lists everyone with the down arrow in an empty field', async () => {
    const { press, names, chosen } = await invitation()

    await press('ArrowDown')

    expect(names()).toEqual(known.map(({ username }) => username))
    expect(chosen()).toEqual(['karo-api'])
  })

  it('puts the name that is chosen with the keyboard into the field, and invites nobody yet', async () => {
    const { field, invitePerson, press, names, chosen } = await invitation()
    await field.setValue('sam')

    await press('ArrowDown')
    await press('ArrowDown')
    expect(chosen()).toEqual(['sam.smith'])
    const goesOn = await press('Enter')

    expect(goesOn).toBe(false)
    expect(field.element.value).toBe('sam.smith')
    expect(names()).toEqual([])
    expect(invitePerson).not.toHaveBeenCalled()
  })

  it('goes around at both ends', async () => {
    const { field, press, chosen } = await invitation()
    await field.setValue('sam')

    await press('ArrowUp')
    expect(chosen()).toEqual(['Samira'])
    await press('ArrowDown')
    expect(chosen()).toEqual(['sam'])
    await press('ArrowUp')
    expect(chosen()).toEqual(['Samira'])
  })

  it('invites who was typed on Enter as long as no name is chosen', async () => {
    const { dialog, field, invitePerson, press, chosen } = await invitation()
    await field.setValue('sami')

    expect(chosen()).toEqual([])
    expect(await press('Enter')).toBe(true)
    await dialog.get('form').trigger('submit')
    await flushPromises()

    expect(invitePerson).toHaveBeenCalledExactlyOnceWith('r1', 'sami')
  })

  it('forgets the chosen name when you type on', async () => {
    const { field, press, chosen } = await invitation()
    await field.setValue('sam')
    await press('ArrowDown')

    await field.setValue('sam.')

    expect(chosen()).toEqual([])
    expect(await press('Enter')).toBe(true)
  })

  it('puts a clicked name into the field', async () => {
    const { dialog, field, invitePerson, names } = await invitation()
    await field.setValue('sam')

    await dialog.findAll('[role="option"]')[1]!.trigger('click')

    expect(field.element.value).toBe('sam.smith')
    expect(names()).toEqual([])
    expect(invitePerson).not.toHaveBeenCalled()
  })

  it('chooses nothing when the pointer only moves over the list', async () => {
    const { dialog, field, press, chosen } = await invitation()
    await field.setValue('sam')

    await dialog.findAll('[role="option"]')[1]!.trigger('mousemove')

    expect(chosen()).toEqual([])
    expect(await press('Enter')).toBe(true)
  })

  it('closes only the list on Escape, and the dialog on the next one', async () => {
    const { field, press, names } = await invitation()
    await field.setValue('sam')

    expect(await press('Escape')).toBe(false)
    expect(names()).toEqual([])
    expect(field.element.value).toBe('sam')
    expect(await press('Escape')).toBe(true)
  })

  it('leaves keys alone while an input method is composing, or with a modifier', async () => {
    const { field, press, chosen } = await invitation()
    await field.setValue('sam')

    expect(await press('ArrowDown', { isComposing: true })).toBe(true)
    expect(await press('ArrowDown', { shiftKey: true })).toBe(true)
    expect(chosen()).toEqual([])
  })

  it('tells a screen reader which name is chosen and how many there are', async () => {
    const { dialog, field, press } = await invitation()
    await field.setValue('sam')

    expect(field.attributes()).toMatchObject({ role: 'combobox', 'aria-expanded': 'true', 'aria-autocomplete': 'list' })
    expect(field.attributes('aria-activedescendant')).toBeUndefined()
    expect(dialog.get('[role="listbox"]').attributes('id')).toBe(field.attributes('aria-controls'))
    expect(dialog.get('[role="status"]').text()).toContain('3 names suggested.')

    await press('ArrowDown')

    expect(dialog.get('[aria-selected="true"]').attributes('id')).toBe(field.attributes('aria-activedescendant'))
  })

  it('still invites a typed name when the suggestions fail to load', async () => {
    const { dialog, field, invitePerson, names } = await invitation({ suggestPeople: () => Promise.reject(new Error('the server is down')) })
    await field.setValue('sam')

    expect(names()).toEqual([])
    await dialog.get('form').trigger('submit')
    await flushPromises()

    expect(invitePerson).toHaveBeenCalledExactlyOnceWith('r1', 'sam')
  })
})
