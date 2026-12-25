import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Api } from '../api'
import { withApi } from '../api/withApi'
import { restoreDrafts } from '../thread'
import AccountLine from './AccountLine.vue'
import { fakeNotifications } from './fakeNotifications'
import { restoreNotifications } from './notifications'

const mountLine = (version: Api['version'] = () => Promise.resolve({ version: '0.4.0' })) =>
  mount(AccountLine, { props: { me: 'karo', logout: () => Promise.resolve() }, global: withApi({ version }) })
const themeSelect = (line: ReturnType<typeof mountLine>) => line.get<HTMLSelectElement>('select')

describe('AccountLine', () => {
  beforeEach(() => {
    localStorage.clear()
    delete document.documentElement.dataset.theme
  })
  afterEach(() => vi.unstubAllGlobals())

  it('offers system, light and dark under a label, with system as the default', () => {
    const line = mountLine()

    expect(line.get('label').text()).toBe('Theme')
    expect(line.get('label').attributes('for')).toBe(themeSelect(line).attributes('id'))
    expect(line.findAll('option').map((option) => option.text())).toEqual(['System', 'Light', 'Dark'])
    expect(themeSelect(line).element.value).toBe('system')
  })

  it('shows the theme that was chosen before', () => {
    localStorage.setItem('ailink.theme', 'dark')

    const line = mountLine()

    expect(themeSelect(line).element.value).toBe('dark')
  })

  it('applies the theme you choose', async () => {
    const line = mountLine()

    await themeSelect(line).setValue('light')

    expect(document.documentElement.dataset.theme).toBe('light')
    expect(themeSelect(line).element.value).toBe('light')
  })

  it("shows the server's version", async () => {
    const line = mountLine()
    await flushPromises()

    expect(line.text()).toContain('Version 0.4.0')
  })

  it('leaves the version out when it cannot be read', async () => {
    const line = mountLine(() => Promise.reject(new Error('the server is down')))
    await flushPromises()

    expect(line.text()).not.toContain('Version')
  })

  const buttonTexts = (line: ReturnType<typeof mountLine>) => line.findAll('button').map((button) => button.text())

  it('turns notifications on and off again', async () => {
    fakeNotifications({ permission: 'default' })
    restoreNotifications()
    const line = mountLine()
    expect(buttonTexts(line)).toEqual(['Notify me of mentions and private messages', 'Sign out'])

    await line.get('button').trigger('click')
    await flushPromises()
    expect(buttonTexts(line)).toEqual(['Stop notifying me', 'Sign out'])

    await line.get('button').trigger('click')
    expect(buttonTexts(line)).toEqual(['Notify me of mentions and private messages', 'Sign out'])
  })

  it.each([
    ['You blocked notifications in this browser.', { permission: 'denied' }],
    ["This browser can't show notifications.", { permission: 'default', refuses: true }],
  ] as const)('says "%s" instead of offering a button', (reason, browser) => {
    fakeNotifications(browser)
    restoreNotifications()
    const line = mountLine()

    expect(line.text()).toContain(reason)
    expect(buttonTexts(line)).toEqual(['Sign out'])
  })

  it('has an icon on "Sign out"', () => {
    const signOut = mountLine().findAll('button').find((button) => button.text() === 'Sign out')

    expect(signOut?.find('svg').exists()).toBe(true)
  })

  it('stops notifications when you sign out', async () => {
    fakeNotifications()
    localStorage.setItem('ailink.notifications', 'on')
    restoreNotifications()
    const line = mountLine()

    await line.findAll('button')[1].trigger('click')

    expect(buttonTexts(line)).toEqual(['Notify me of mentions and private messages', 'Sign out'])
  })
  it('erases your drafts when you sign out', async () => {
    const draft = JSON.stringify({ username: 'karo', drafts: [['r1', 'only for me']] })
    sessionStorage.setItem('ailink.drafts', draft)
    restoreDrafts('karo')
    expect(sessionStorage.getItem('ailink.drafts')).toBe(draft)

    await mountLine().findAll('button').at(-1)!.trigger('click')

    expect(sessionStorage.getItem('ailink.drafts')).toBeNull()
  })
})
