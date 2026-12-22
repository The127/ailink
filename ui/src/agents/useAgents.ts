import { onScopeDispose, ref } from 'vue'
import type { Agent, Api } from '../api'

const refreshEvery = 3000

export function useAgents(api: Pick<Api, 'agents' | 'invite' | 'removeAgent'>, roomId: number) {
  const agents = ref<Agent[]>([])
  const problem = ref('')

  async function refresh() {
    try {
      agents.value = await api.agents(roomId)
    } catch {
      // The next round tries again, and the thread says when the server is gone.
    }
  }

  async function remove(agentId: number) {
    problem.value = ''
    try {
      await api.removeAgent(roomId, agentId)
    } catch (error) {
      problem.value = `The AI wasn't removed: ${(error as Error).message}`
    }
    await refresh()
  }

  void refresh()
  const timer = setInterval(() => void refresh(), refreshEvery)
  onScopeDispose(() => clearInterval(timer))

  return { agents, problem, remove, invite: (name: string) => api.invite(roomId, name) }
}
