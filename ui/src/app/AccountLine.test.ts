import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it } from 'vitest'
import type { Api } from '../api'
import { withApi } from '../api/withApi'
import AccountLine from './AccountLine.vue'

const mountLine = (version: Api['version'] = () => Promise.resolve({ version: '0.4.0' })) =>
  mount(AccountLine, { props: { me: 'karo', logout: () => Promise.resolve() }, global: withApi({ version }) })
const themeSelect = (line: ReturnType<typeof mountLine>) => line.get<HTMLSelectElement>('select')

describe('AccountLine', () => {
  beforeEach(() => {
    localStorage.clear()
    delete document.documentElement.dataset.theme
  })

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
})
