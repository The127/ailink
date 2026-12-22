import { onScopeDispose, ref, watch, type Ref } from 'vue'
import type { Agent, Api } from '../api'

const refreshEvery = 3000

// useAgents keeps reading the AIs of the room that is shown, if one is.
export function useAgents(api: Pick<Api, 'agents' | 'invite' | 'removeAgent'>, roomId: Ref<string | undefined>) {
  const agents = ref<Agent[]>([])
  const problem = ref('')

  async function refresh() {
    const room = roomId.value
    if (!room) return
    try {
      const found = await api.agents(room)
      if (room === roomId.value) agents.value = found
    } catch {
      // The next round tries again, and the thread says when the server is gone.
    }
  }

  async function remove(agentId: string) {
    const room = roomId.value!
    problem.value = ''
    try {
      await api.removeAgent(room, agentId)
    } catch (error) {
      if (room === roomId.value) problem.value = `The AI wasn't removed: ${(error as Error).message}`
    }
    await refresh()
  }

  watch(
    roomId,
    () => {
      agents.value = []
      problem.value = ''
      void refresh()
    },
    { immediate: true },
  )
  const timer = setInterval(() => void refresh(), refreshEvery)
  onScopeDispose(() => clearInterval(timer))

  return { agents, problem, remove, invite: (name: string) => api.invite(roomId.value!, name) }
}
