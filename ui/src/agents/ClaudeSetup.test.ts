import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import ClaudeSetup from './ClaudeSetup.vue'

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('ClaudeSetup', () => {
  it.each([
    [0, 'Copy the install commands'],
    [1, 'Copy the start command'],
  ])('copies exactly the text of block %i', async (index, label) => {
    // arrange
    const write = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue()
    const setup = mount(ClaudeSetup)

    // act
    await setup.get(`button[aria-label="${label}"]`).trigger('click')
    await flushPromises()

    // assert
    expect(write).toHaveBeenCalledExactlyOnceWith(setup.findAll('pre')[index]?.element.textContent)
    expect(setup.findAll('[role="status"]').map((status) => status.text())).toEqual(
      index === 0 ? ['Copied', ''] : ['', 'Copied'],
    )
  })

  it('takes "Copied" away again, because another copy replaces the clipboard', async () => {
    // arrange
    vi.useFakeTimers()
    vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue()
    const setup = mount(ClaudeSetup)
    await setup.get('button').trigger('click')
    await flushPromises()

    // act
    await vi.advanceTimersByTimeAsync(4000)

    // assert
    expect(setup.get('[role="status"]').text()).toBe('')
  })

  it.each([
    ['the browser refuses', { clipboard: { writeText: () => Promise.reject(new Error('denied')) } }],
    ['the page has no secure context', {}],
  ])('says that copying failed when %s', async (_, navigator) => {
    // arrange
    vi.stubGlobal('navigator', navigator)
    const setup = mount(ClaudeSetup)

    // act
    await setup.get('button').trigger('click')
    await flushPromises()

    // assert
    expect(setup.get('[role="status"]').text()).toBe("Couldn't copy. Select the text and copy it yourself.")
  })
})
