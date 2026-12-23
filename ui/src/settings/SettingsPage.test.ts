import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Settings } from '../api'
import { withApi } from '../api/withApi'
import SettingsPage from './SettingsPage.vue'

async function page(settings: () => Promise<Settings>, saveSettings = vi.fn<(settings: Settings) => Promise<object>>(() => Promise.resolve({}))) {
  const wrapper = mount(SettingsPage, { global: withApi({ settings, saveSettings }) })
  await flushPromises()
  const chosen = () => wrapper.findAll<HTMLInputElement>('input').filter((input) => input.element.checked).map((input) => input.element.value)
  return { wrapper, saveSettings, chosen }
}

describe('SettingsPage', () => {
  it('shows what you chose and saves another choice', async () => {
    let stored: Settings = { otherPeople: 'ask-first' }
    const save = vi.fn((settings: Settings) => Promise.resolve(void (stored = settings)).then(() => ({})))
    const { wrapper, chosen } = await page(() => Promise.resolve(stored), save)
    expect(chosen()).toEqual(['ask-first'])

    await wrapper.get('input[value="answer-everyone"]').setValue()
    await flushPromises()

    expect(save).toHaveBeenCalledExactlyOnceWith({ otherPeople: 'answer-everyone' })
    expect(chosen()).toEqual(['answer-everyone'])
  })

  it('goes back to what counts when saving fails, and says why', async () => {
    const { wrapper, chosen } = await page(
      () => Promise.resolve({ otherPeople: 'ask-first' }),
      vi.fn(() => Promise.reject(new Error('the server is away'))),
    )

    await wrapper.get('input[value="answer-everyone"]').setValue()
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe("Your choice wasn't saved: the server is away")
    expect(chosen()).toEqual(['ask-first'])
  })

  it('offers no choice when it does not know yours', async () => {
    const { wrapper } = await page(() => Promise.reject(new Error('the server is away')))

    expect(wrapper.get('[role="alert"]').text()).toBe("Your settings can't be loaded: the server is away")
    expect(wrapper.find('input').exists()).toBe(false)
  })
})
