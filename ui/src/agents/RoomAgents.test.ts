import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Api } from '../api'
import { withApi } from '../api/withApi'
import RoomAgents from './RoomAgents.vue'

const agents = [{ id: '1', owner: 'karo', name: 'api', connected: true }]

const panelWith = (removeAgent: Api['removeAgent']) =>
  mount(RoomAgents, { props: { roomId: 'r1', me: 'karo', agents }, global: withApi({ removeAgent }) })

describe('removing an AI', () => {
  it('asks the server once when Remove is clicked twice', async () => {
    const removeAgent = vi.fn(() => new Promise<never>(() => {}))
    const panel = panelWith(removeAgent)
    const button = panel.get<HTMLButtonElement>('[data-remove]')

    await button.trigger('click')
    await button.trigger('click')

    expect(removeAgent).toHaveBeenCalledExactlyOnceWith('r1', '1')
    expect(button.element.disabled).toBe(true)
  })

  it('says why when it fails, and lets you try again', async () => {
    const panel = panelWith(() => Promise.reject(new Error('the server is down')))

    await panel.get('[data-remove]').trigger('click')
    await flushPromises()

    expect(panel.get('[role="alert"]').text()).toBe("The AI wasn't removed: the server is down")
    expect(panel.get<HTMLButtonElement>('[data-remove]').element.disabled).toBe(false)
  })
})
