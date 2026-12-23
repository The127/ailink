import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import AgentPanel from './AgentPanel.vue'

const agents = [
  { id: '1', owner: 'karo', name: 'api', connected: true },
  { id: '2', owner: 'sam', name: 'web', connected: false },
]

describe('AgentPanel', () => {
  it('lets you remove your own AI only', async () => {
    const panel = mount(AgentPanel, { props: { me: 'karo', agents } })

    expect(panel.findAll('[data-remove]')).toHaveLength(1)
    await panel.get('[data-remove]').trigger('click')

    expect(panel.emitted('remove')).toEqual([['1']])
  })

  it('offers to reconnect your own AI when it is not listening', async () => {
    const mine = [
      { id: '1', owner: 'karo', name: 'api', connected: false },
      { id: '2', owner: 'karo', name: 'docs', connected: true },
      { id: '3', owner: 'sam', name: 'web', connected: false },
    ]
    const panel = mount(AgentPanel, { props: { me: 'karo', agents: mine } })

    expect(panel.findAll('[data-reconnect]')).toHaveLength(1)
    await panel.get('[data-reconnect]').trigger('click')

    expect(panel.emitted('reconnect')).toEqual([['api']])
  })

  it('says which AIs are not listening', () => {
    const panel = mount(AgentPanel, { props: { me: 'karo', agents } })

    expect(panel.text()).toContain('sam/webNot connected')
  })

  it('says which AI got a mention that it has not answered', () => {
    const got = [
      { ...agents[0], gotMessageIds: ['1'] },
      { id: '3', owner: 'karo', name: 'docs', connected: true },
    ]
    const panel = mount(AgentPanel, { props: { me: 'karo', agents: got } })

    expect(panel.findAll('small').map((state) => state.text())).toEqual(['Listening, got a mention', 'Listening'])
  })

  it('says of each AI once that it is one, and not of its owner', () => {
    const panel = mount(AgentPanel, { props: { me: 'karo', agents } })

    expect(panel.findAll('li').map((agent) => agent.findAll('[role="img"][aria-label="AI"]').length)).toEqual([1, 1])
    expect(panel.findAll('[role="img"]')).toHaveLength(2)
  })
})
