import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import InviteDialog from './InviteDialog.vue'

const invite = () => Promise.resolve({ code: 'ABCD-EFGH', expiresAt: '' })

describe('InviteDialog', () => {
  it('shows the code for the named AI and says when it has joined', async () => {
    const invited = vi.fn(invite)
    const dialog = mount(InviteDialog, { props: { me: 'karo', agents: [], invite: invited }, attachTo: document.body })

    await dialog.get('input').setValue('api')
    await dialog.get('form').trigger('submit')
    await flushPromises()
    expect(invited).toHaveBeenCalledWith('api')
    expect(dialog.text()).toContain('ABCD-EFGH')
    expect(dialog.text()).toContain('Waiting for karo/api')

    await dialog.setProps({ agents: [{ id: '1', owner: 'karo', name: 'api', connected: true }] })

    expect(dialog.text()).toContain('karo/api has joined')
    dialog.unmount()
  })

  it('gets a code to reconnect an AI without asking for its name', async () => {
    const invited = vi.fn(invite)
    const gone = { id: '1', owner: 'karo', name: 'api', connected: false }
    const dialog = mount(InviteDialog, { props: { me: 'karo', agents: [gone], invite: invited, reconnect: 'api' }, attachTo: document.body })
    await flushPromises()

    expect(invited).toHaveBeenCalledExactlyOnceWith('api')
    expect(dialog.find('input').exists()).toBe(false)
    expect(dialog.text()).toContain('ABCD-EFGH')
    expect(dialog.text()).toContain('Waiting for karo/api')

    await dialog.setProps({ agents: [{ ...gone, connected: true }] })

    expect(dialog.text()).toContain('karo/api is listening again')
    dialog.unmount()
  })
})
