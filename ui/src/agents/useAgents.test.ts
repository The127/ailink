import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, nextTick, ref } from 'vue'
import type { Agent } from '../api'
import { withApi } from '../api/withApi'
import { useAgents } from './useAgents'

const agent = (name: string): Agent => ({ id: name, owner: 'karo', name, connected: true })

describe('useAgents', () => {
  it("doesn't show an answer for a room that is no longer shown", async () => {
    // arrange
    const answers: Record<string, (agents: Agent[]) => void> = {}
    const agents = (roomId: string) => new Promise<Agent[]>((resolve) => (answers[roomId] = resolve))
    const roomId = ref<string | undefined>('first')
    const user = defineComponent({ setup: () => ({ list: useAgents(roomId) }), template: '<i />' })
    const { list } = mount(user, { global: withApi({ agents }) }).vm

    // act
    roomId.value = 'second'
    await nextTick()
    answers.second([agent('new')])
    answers.first([agent('old')])
    await flushPromises()

    // assert
    expect(list.data.value).toEqual([agent('new')])
  })

  it('reads nothing while no room is shown', async () => {
    const agents = vi.fn(() => Promise.resolve([]))
    const user = defineComponent({ setup: () => ({ list: useAgents(ref(undefined)) }), template: '<i />' })

    mount(user, { global: withApi({ agents }) })
    await flushPromises()

    expect(agents).not.toHaveBeenCalled()
  })
})
