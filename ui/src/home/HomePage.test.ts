import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import HomePage from './HomePage.vue'

const loginButton = (page: ReturnType<typeof mount>) => page.findAll('button').find((button) => button.text() === 'Log in')!

describe('HomePage', () => {
  it('starts the login once while the browser leaves', async () => {
    const login = vi.fn(async () => {})
    const page = mount(HomePage, { props: { login } })

    await loginButton(page).trigger('click')
    await loginButton(page).trigger('click')

    expect(login).toHaveBeenCalledOnce()
    page.unmount()
  })

  it('says when the login did not start, and lets you try again', async () => {
    const page = mount(HomePage, { props: { login: () => Promise.reject(new Error('Failed to fetch')) } })

    await loginButton(page).trigger('click')
    await flushPromises()

    expect(page.get('[role="alert"]').text()).toContain('Failed to fetch')
    expect(loginButton(page).attributes('disabled')).toBeUndefined()
    page.unmount()
  })
})
