import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Agent, Api } from '../api'
import { withApi } from '../api/withApi'
import InviteDialog from './InviteDialog.vue'

const answered = () => Promise.resolve({ code: 'ABCD-EFGH', expiresAt: '' })

function dialogWith(invite: Api['invite'], props: { agents: Agent[]; reconnect?: string; atOnce?: boolean } = { agents: [] }) {
  return mount(InviteDialog, { props: { roomId: 'r1', me: 'karo', ...props }, global: withApi({ invite }), attachTo: document.body })
}

describe('InviteDialog', () => {
  it('shows the code for the named AI and says when it has joined', async () => {
    const invite = vi.fn(answered)
    const dialog = dialogWith(invite)

    await dialog.get('input').setValue('api')
    await dialog.get('form').trigger('submit')
    await flushPromises()
    expect(invite).toHaveBeenCalledWith('r1', 'api', false)
    expect(dialog.text()).toContain('ABCD-EFGH')
    expect(dialog.text()).toContain('Waiting for karo/api')
    expect(document.activeElement).toBe(dialog.get('.say').element)

    await dialog.setProps({ agents: [{ id: '1', owner: 'karo', name: 'api', connected: true }] })

    expect(dialog.text()).toContain('karo/api has joined')
    dialog.unmount()
  })

  it('asks for a summary only after you chose it, and says first who can read it', async () => {
    const invite = vi.fn(answered)
    const dialog = dialogWith(invite)
    const summary = dialog.get<HTMLInputElement>('input[type="checkbox"]')

    expect(summary.element.checked).toBe(false)
    expect(dialog.get(`#${summary.attributes('aria-describedby')}`).text()).toContain('Everyone in the room can read')

    await dialog.get('#agent-name').setValue('api')
    await summary.setValue(true)
    await dialog.get('form').trigger('submit')
    await flushPromises()

    expect(invite).toHaveBeenCalledExactlyOnceWith('r1', 'api', true)
    dialog.unmount()
  })

  it('offers no summary for an AI of yours that is in the room already', async () => {
    const invite = vi.fn(answered)
    const dialog = dialogWith(invite, { agents: [{ id: '1', owner: 'karo', name: 'api', connected: false }] })

    await dialog.get('input[type="checkbox"]').setValue(true)
    await dialog.get('#agent-name').setValue('api')
    expect(dialog.find('input[type="checkbox"]').exists()).toBe(false)
    await dialog.get('form').trigger('submit')
    await flushPromises()

    expect(invite).toHaveBeenCalledExactlyOnceWith('r1', 'api', false)
    dialog.unmount()
  })

  it('gets a code to reconnect an AI without asking for its name', async () => {
    const invite = vi.fn(answered)
    const gone = { id: '1', owner: 'karo', name: 'api', connected: false }
    const dialog = dialogWith(invite, { agents: [gone], reconnect: 'api', atOnce: true })
    await flushPromises()

    expect(invite).toHaveBeenCalledExactlyOnceWith('r1', 'api', false)
    expect(dialog.find('#agent-name').exists()).toBe(false)
    await dialog.get('input[value="Codex CLI"]').setValue()
    expect(dialog.text()).toContain('codex --remote unix://')
    expect(invite).toHaveBeenCalledTimes(1)
    expect(dialog.text()).toContain('ABCD-EFGH')
    expect(dialog.text()).toContain('Waiting for karo/api')

    await dialog.setProps({ agents: [{ ...gone, connected: true }] })

    expect(dialog.text()).toContain('karo/api is listening again')
    dialog.unmount()
  })

  it('waits for a click when a link opened it', async () => {
    const invite = vi.fn(answered)

    const dialog = dialogWith(invite, { agents: [], reconnect: 'api' })
    await flushPromises()
    expect(invite).not.toHaveBeenCalled()
    expect(dialog.find('input[type="checkbox"]').exists()).toBe(false)

    await dialog.get('form').trigger('submit')
    await flushPromises()
    expect(dialog.text()).toContain('ABCD-EFGH')
    dialog.unmount()
  })

  it('says why there is no code, and asks once when it is submitted twice', async () => {
    let refuse: (error: Error) => void = () => {}
    const invite = vi.fn(() => new Promise<never>((_, reject) => (refuse = reject)))
    const dialog = dialogWith(invite)

    await dialog.get('input').setValue('api')
    await dialog.get('form').trigger('submit')
    await dialog.get('form').trigger('submit')
    refuse(new Error('the server is down'))
    await flushPromises()

    expect(invite).toHaveBeenCalledOnce()
    expect(dialog.get('[role="alert"]').text()).toBe("There's no code: the server is down")
    dialog.unmount()
  })
})
