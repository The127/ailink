import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Settings } from '../api'
import type { Api } from '../api/client'
import { withApi } from '../api/withApi'
import SettingsPage from './SettingsPage.vue'

const neverChose: Settings = { otherPeople: 'ask-first', autoModeWarningHidden: false }

async function page(settings: () => Promise<Settings>, saves: Partial<Api> = {}) {
  const wrapper = mount(SettingsPage, { global: withApi({ settings, ...saves }) })
  await flushPromises()
  const chosen = () => wrapper.findAll<HTMLInputElement>('input[type="radio"]').filter((input) => input.element.checked).map((input) => input.element.value)
  const hideWarning = () => wrapper.get<HTMLInputElement>('input[type="checkbox"]')
  return { wrapper, chosen, hideWarning }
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

  it('offers no choice when it does not know yours', async () => {
    const { wrapper } = await page(() => Promise.reject(new Error('the server is away')))

    expect(wrapper.get('[role="alert"]').text()).toBe("Your settings can't be loaded: the server is away")
    expect(wrapper.find('input').exists()).toBe(false)
  })
})
