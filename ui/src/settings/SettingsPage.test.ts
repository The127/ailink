import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Settings } from '../api'
import type { Api } from '../api/client'
import { withApi } from '../api/withApi'
import SettingsPage from './SettingsPage.vue'

const neverChose: Settings = { otherPeople: 'ask-first', autoModeWarningHidden: false, ownAgentsTalk: false, ownAgentsTalkLimit: 10 }

async function page(settings: () => Promise<Settings>, saves: Partial<Api> = {}) {
  const wrapper = mount(SettingsPage, { global: { ...withApi({ settings, ...saves }), stubs: { OwnImages: true } } })
  await flushPromises()
  const chosen = () => wrapper.findAll<HTMLInputElement>('input[type="radio"]').filter((input) => input.element.checked).map((input) => input.element.value)
  const hideWarning = () => wrapper.get<HTMLInputElement>('input[name="hide-auto-mode-warning"]')
  const letAgentsTalk = () => wrapper.get<HTMLInputElement>('input[name="own-agents-talk"]')
  return { wrapper, chosen, hideWarning, letAgentsTalk }
}

describe('SettingsPage', () => {
  it('shows what you chose and saves another choice', async () => {
    let stored = neverChose
    const saveSettings = vi.fn<Api['saveSettings']>((choice) => Promise.resolve(void (stored = { ...stored, ...choice })))
    const { wrapper, chosen } = await page(() => Promise.resolve(stored), { saveSettings })
    expect(chosen()).toEqual(['ask-first'])

    await wrapper.get('input[value="answer-everyone"]').setValue()
    await flushPromises()

    expect(saveSettings).toHaveBeenCalledExactlyOnceWith({ otherPeople: 'answer-everyone' })
    expect(chosen()).toEqual(['answer-everyone'])
  })

  it('goes back to what counts when saving fails, and says why', async () => {
    const { wrapper, chosen } = await page(
      () => Promise.resolve(neverChose),
      { saveSettings: () => Promise.reject(new Error('the server is away')) },
    )

    await wrapper.get('input[value="answer-everyone"]').setValue()
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe("Your choice wasn't saved: the server is away")
    expect(chosen()).toEqual(['ask-first'])
  })

  it('warns about auto mode until you turn it off, and saves only that', async () => {
    let stored = neverChose
    const saveAutoModeWarning = vi.fn<Api['saveAutoModeWarning']>((hidden) => Promise.resolve(void (stored = { ...stored, autoModeWarningHidden: hidden })))
    const saveSettings = vi.fn<Api['saveSettings']>()
    const { hideWarning } = await page(() => Promise.resolve(stored), { saveAutoModeWarning, saveSettings })
    expect(hideWarning().element.checked).toBe(false)

    await hideWarning().setValue(true)
    await flushPromises()
    expect(saveAutoModeWarning).toHaveBeenLastCalledWith(true)
    expect(hideWarning().element.checked).toBe(true)

    await hideWarning().setValue(false)
    await flushPromises()
    expect(saveAutoModeWarning).toHaveBeenLastCalledWith(false)
    expect(hideWarning().element.checked).toBe(false)
    expect(saveSettings).not.toHaveBeenCalled()
  })

  it('shows that the warning stays when turning it off fails', async () => {
    const { wrapper, hideWarning } = await page(
      () => Promise.resolve(neverChose),
      { saveAutoModeWarning: () => Promise.reject(new Error('the server is away')) },
    )

    await hideWarning().setValue(true)
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe("Your choice wasn't saved: the server is away")
    expect(hideWarning().element.checked).toBe(false)
  })

  it('lets your AIs talk to each other once you choose it, and saves only that', async () => {
    let stored = neverChose
    const saveOwnAgentsTalk = vi.fn<Api['saveOwnAgentsTalk']>((allowed) => Promise.resolve(void (stored = { ...stored, ownAgentsTalk: allowed })))
    const saveSettings = vi.fn<Api['saveSettings']>()
    const { letAgentsTalk } = await page(() => Promise.resolve(stored), { saveOwnAgentsTalk, saveSettings })
    expect(letAgentsTalk().element.checked).toBe(false)

    await letAgentsTalk().setValue(true)
    await flushPromises()

    expect(saveOwnAgentsTalk).toHaveBeenCalledExactlyOnceWith(true)
    expect(letAgentsTalk().element.checked).toBe(true)
    expect(saveSettings).not.toHaveBeenCalled()
  })

  it('shows that your AIs still ask you when saving that fails', async () => {
    const { wrapper, letAgentsTalk } = await page(
      () => Promise.resolve(neverChose),
      { saveOwnAgentsTalk: () => Promise.reject(new Error('the server is away')) },
    )

    await letAgentsTalk().setValue(true)
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe("Your choice wasn't saved: the server is away")
    expect(letAgentsTalk().element.checked).toBe(false)
  })

  it('offers no choice when it does not know yours', async () => {
    const { wrapper } = await page(() => Promise.reject(new Error('the server is away')))

    expect(wrapper.get('[role="alert"]').text()).toBe("Your settings can't be loaded: the server is away")
    expect(wrapper.find('input').exists()).toBe(false)
  })
})
