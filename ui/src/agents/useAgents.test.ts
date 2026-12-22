import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'
import type { Agent } from '../api'
import { useAgents } from './useAgents'

const agent = (name: string): Agent => ({ id: name, owner: 'karo', name, connected: true })

describe('useAgents', () => {
  afterEach(() => vi.useRealTimers())

  it('drops an answer for a room that is no longer shown', async () => {
    // arrange
    vi.useFakeTimers()
    const answers: Record<string, (agents: Agent[]) => void> = {}
    const api = {
      agents: (roomId: string) => new Promise<Agent[]>((resolve) => (answers[roomId] = resolve)),
      invite: vi.fn(),
      removeAgent: vi.fn(),
    }
    const roomId = ref<string | undefined>('first')
    const scope = effectScope()
    const { agents } = scope.run(() => useAgents(api, roomId))!

    // act
    roomId.value = 'second'
    await nextTick()
    answers.second([agent('new')])
    answers.first([agent('old')])
    await flushPromises()

    // assert
    expect(agents.value).toEqual([agent('new')])
    scope.stop()
  })
})
