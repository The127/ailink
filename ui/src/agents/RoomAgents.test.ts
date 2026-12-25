import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { Api } from '../api'
import { createMemoryHistory, createRouter } from 'vue-router'
import { withApi } from '../api/withApi'
import RoomAgents from './RoomAgents.vue'

const agents = [{ id: '1', owner: 'karo', name: 'api', connected: true }]

function panelWith(removeAgent: Api['removeAgent']) {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
  const { plugins, provide } = withApi({ removeAgent })
  return mount(RoomAgents, { props: { roomId: 'r1', me: 'karo', agents }, global: { plugins: [...plugins, router], provide } })
}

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

    expect(panel.get('[role="alert"]').text()).toBe("Removing the AI failed: the server is down")
    expect(panel.get<HTMLButtonElement>('[data-remove]').element.disabled).toBe(false)
  })
})

it('has an icon on "Invite your AI"', () => {
  const invite = panelWith(vi.fn()).findAll('button').find((button) => button.text() === 'Invite your AI')

  expect(invite?.find('svg').exists()).toBe(true)
})

describe('a private chat', () => {
  const others = [...agents, { id: '2', owner: 'sam', name: 'web', connected: true }]

  it('opens for your own AIs only', async () => {
    const panel = panelWith(vi.fn())
    await panel.setProps({ agents: others })

    const buttons = panel.findAll('[data-chat]')
    await buttons[0].trigger('click')
    await flushPromises()

    expect(buttons.map((button) => button.attributes('aria-label'))).toEqual(['Private chat with karo/api'])
    expect(panel.vm.$route.query.dialog).toBe('private:api')
  })

  it('says how many messages are new next to the button, and nothing while there are none', async () => {
    const panel = panelWith(vi.fn())
    const nextToButton = () => panel.findAll('[data-chat] + *').map((element) => element.text())
    expect(nextToButton()).toEqual([])

    await panel.setProps({ agents: [{ ...agents[0], privateNews: 2 }] })

    expect(nextToButton()).toEqual(['2 new'])
  })
})

describe('the list of AIs', () => {
  it("doesn't claim that there are none while they can't be loaded", async () => {
    const panel = panelWith(vi.fn())

    await panel.setProps({ agents: undefined, loadProblem: 'the server is down' })

    expect(panel.get('[role="status"]').text()).toBe("The AIs can't be loaded: the server is down. Trying again.")
    expect(panel.text()).not.toContain('No AI here')
  })
})
