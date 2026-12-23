import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AgentSetup from './AgentSetup.vue'

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('AgentSetup', () => {
  it('has an icon on every "Copy"', () => {
    const copyButtons = mount(AgentSetup).findAll('button[aria-label^="Copy"]')

    expect(copyButtons.map((button) => button.findAll('svg').length)).toEqual([1, 1])
  })

  it.each([
    [0, 'Copy the install commands'],
    [1, 'Copy the start command'],
  ])('copies exactly the text of block %i', async (index, label) => {
    // arrange
    const write = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue()
    const setup = mount(AgentSetup)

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
    const setup = mount(AgentSetup)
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
    const setup = mount(AgentSetup)

    // act
    await setup.get('button').trigger('click')
    await flushPromises()

    // assert
    expect(setup.get('[role="status"]').text()).toBe("Couldn't copy. Select the text and copy it yourself.")
  })
})

describe('Tool selection', () => {
  it('shows the OpenCode plugin installer with the current server', async () => {
    // arrange
    const setup = mount(AgentSetup)

    // act
    await setup.get('input[value="OpenCode"]').setValue()

    // assert
    const [install, start] = setup.findAll('pre')
    expect(install?.text()).toContain(location.origin)
    expect(install?.text()).toContain('plugins/ailink.js')
    expect(start?.text()).toBe('opencode')
    expect(setup.text()).not.toContain('claude plugin')
    expect(setup.text()).not.toContain('codex plugin')
  })

  it('shows only the selected tool and copies this server address', async () => {
    // arrange
    const write = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue()
    const setup = mount(AgentSetup)
    const radios = setup.findAll('input[type="radio"]')
    expect(setup.text()).toContain('claude plugin install')
    expect(setup.text()).not.toContain('codex plugin add')

    // act
    await radios[1]!.setValue()
    await setup.get('button[aria-label="Copy the install commands"]').trigger('click')
    await flushPromises()

    // assert
    expect(setup.text()).not.toContain('claude plugin install')
    expect(setup.text()).toContain('codex --remote unix://')
    expect(write).toHaveBeenCalledExactlyOnceWith([
      'codex plugin marketplace add The127/ailink',
      'codex plugin add ailink@ailink',
      `printf '%s\\n' '${location.origin}' > "\${CODEX_HOME:-$HOME/.codex}/ailink-server"`,
    ].join('\n'))
    await radios[0]!.setValue()
    expect(setup.text()).toContain('claude plugin install')
    expect(setup.get('[role="status"]').text()).toBe('')
  })
})
