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

  it('says which AIs are not listening', () => {
    const panel = mount(AgentPanel, { props: { me: 'karo', agents } })

    expect(panel.text()).toContain('sam/webNot connected')
  })
})
