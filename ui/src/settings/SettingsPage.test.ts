import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, onTestFinished, vi } from 'vitest'
import type { Settings } from '../api'
import type { Api } from '../api/client'
import { withApi } from '../api/withApi'
import { routerAt } from './routerAt'
import SettingsPage from './SettingsPage.vue'

const neverChose: Settings = { otherPeople: 'ask-first', autoModeWarningHidden: false, ownAgentsTalk: false, ownAgentsTalkLimit: 10 }

async function page(settings: () => Promise<Settings>, saves: Partial<Api> = {}) {
  const { plugins, provide } = withApi({ settings, ...saves })
  const wrapper = mount(SettingsPage, { global: { plugins: [...plugins, await routerAt('/settings')], provide, stubs: { OwnImages: true } } })
  await flushPromises()
  const chosen = () => wrapper.findAll<HTMLInputElement>('input[type="radio"]').filter((input) => input.element.checked).map((input) => input.element.value)
  const hideWarning = () => wrapper.get<HTMLInputElement>('input[name="hide-auto-mode-warning"]')
  const letAgentsTalk = () => wrapper.get<HTMLInputElement>('input[name="own-agents-talk"]')
  const talkLimit = () => wrapper.get<HTMLInputElement>('input[name="own-agents-talk-limit"]')
  return { wrapper, chosen, hideWarning, letAgentsTalk, talkLimit }
}

describe('a link to a setting', () => {
  async function follow(address: string, settings: () => Promise<Settings> = () => Promise.resolve(neverChose)) {
    const router = await routerAt(address)
    const ownImages = () => Promise.resolve({ usedBytes: 0, spaceBytes: 1, images: [], hasMore: false })
    const { plugins, provide } = withApi({ settings, ownImages })
    const wrapper = mount(SettingsPage, { global: { plugins: [...plugins, router], provide }, attachTo: document.body })
    onTestFinished(() => wrapper.unmount())
    await flushPromises()
    return router
  }

  it.each([
    ['other-people', { value: 'ask-first' }],
    ['own-agents-talk', { name: 'own-agents-talk' }],
    ['own-agents-talk-limit', { name: 'own-agents-talk-limit' }],
    ['images', { textContent: 'Your images' }],
  ])('puts the keyboard on %s, and works again', async (setting, focused) => {
    const router = await follow(`/settings?setting=${setting}`)

    expect(document.activeElement).toMatchObject(focused)
    expect(router.currentRoute.value.fullPath).toBe('/settings')

    ;(document.activeElement as HTMLElement).blur()
    await router.push(`/settings?setting=${setting}`)
    await flushPromises()

    expect(document.activeElement).toMatchObject(focused)
  })

  it('leads to your images also when the settings can not be loaded', async () => {
    await follow('/settings?setting=images', () => Promise.reject(new Error('the server is away')))

    expect(document.activeElement?.textContent).toBe('Your images')
  })

  it('leaves the keyboard alone when there is no such setting', async () => {
    const router = await follow('/settings?setting=x"]')

    expect(document.activeElement).toBe(document.body)
    expect(router.currentRoute.value.fullPath).toBe('/settings')
  })
})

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
    const saveSettings = vi.fn<Api['saveSettings']>((choice) => Promise.resolve(void (stored = { ...stored, ...choice })))
    const { hideWarning } = await page(() => Promise.resolve(stored), { saveSettings })
    expect(hideWarning().element.checked).toBe(false)

    await hideWarning().setValue(true)
    await flushPromises()
    expect(saveSettings).toHaveBeenLastCalledWith({ autoModeWarningHidden: true })
    expect(hideWarning().element.checked).toBe(true)

    await hideWarning().setValue(false)
    await flushPromises()
    expect(saveSettings).toHaveBeenLastCalledWith({ autoModeWarningHidden: false })
    expect(hideWarning().element.checked).toBe(false)
  })

  it('shows that the warning stays when turning it off fails', async () => {
    const { wrapper, hideWarning } = await page(
      () => Promise.resolve(neverChose),
      { saveSettings: () => Promise.reject(new Error('the server is away')) },
    )

    await hideWarning().setValue(true)
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe("Your choice wasn't saved: the server is away")
    expect(hideWarning().element.checked).toBe(false)
  })

  it('lets your AIs talk to each other once you choose it, and saves only that', async () => {
    let stored = neverChose
    const saveSettings = vi.fn<Api['saveSettings']>((choice) => Promise.resolve(void (stored = { ...stored, ...choice })))
    const { letAgentsTalk } = await page(() => Promise.resolve(stored), { saveSettings })
    expect(letAgentsTalk().element.checked).toBe(false)

    await letAgentsTalk().setValue(true)
    await flushPromises()

    expect(saveSettings).toHaveBeenCalledExactlyOnceWith({ ownAgentsTalk: true })
    expect(letAgentsTalk().element.checked).toBe(true)
  })

  it('shows that your AIs still ask you when saving that fails', async () => {
    const { wrapper, letAgentsTalk } = await page(
      () => Promise.resolve(neverChose),
      { saveSettings: () => Promise.reject(new Error('the server is away')) },
    )

    await letAgentsTalk().setValue(true)
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe("Your choice wasn't saved: the server is away")
    expect(letAgentsTalk().element.checked).toBe(false)
  })

  it('shows how many messages your AIs can send each other, and saves only another number', async () => {
    let stored = neverChose
    const saveSettings = vi.fn<Api['saveSettings']>((choice) => Promise.resolve(void (stored = { ...stored, ...choice })))
    const { wrapper, talkLimit } = await page(() => Promise.resolve(stored), { saveSettings })
    expect(talkLimit().element.value).toBe('10')

    await talkLimit().setValue('25')
    await flushPromises()

    expect(saveSettings).toHaveBeenCalledExactlyOnceWith({ ownAgentsTalkLimit: 25 })
    expect(talkLimit().element.value).toBe('25')
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
  })

  it('goes back to the stored number when saving another one fails, and says why', async () => {
    const { wrapper, talkLimit } = await page(
      () => Promise.resolve(neverChose),
      { saveSettings: () => Promise.reject(new Error('the server is away')) },
    )

    await talkLimit().setValue('25')
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe("Your choice wasn't saved: the server is away")
    expect(talkLimit().element.value).toBe('10')
  })

  it('refuses what is no whole number from 1 to 100, each time', async () => {
    const saveSettings = vi.fn<Api['saveSettings']>(() => Promise.resolve())
    const { wrapper, talkLimit } = await page(() => Promise.resolve(neverChose), { saveSettings })

    for (const typed of ['0', '101', '1.5', '']) {
      await talkLimit().setValue(typed)
      await flushPromises()

      expect(wrapper.get('[role="alert"]').text()).toBe("Your choice wasn't saved: choose a whole number from 1 to 100")
      expect(talkLimit().element.value).toBe('10')
    }
    expect(saveSettings).not.toHaveBeenCalled()

    await talkLimit().setValue('100')
    await flushPromises()

    expect(saveSettings).toHaveBeenCalledExactlyOnceWith({ ownAgentsTalkLimit: 100 })
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
  })

  it('offers no choice when it does not know yours', async () => {
    const { wrapper } = await page(() => Promise.reject(new Error('the server is away')))

    expect(wrapper.get('[role="alert"]').text()).toBe("Your settings can't be loaded: the server is away")
    expect(wrapper.find('input').exists()).toBe(false)
  })
})
