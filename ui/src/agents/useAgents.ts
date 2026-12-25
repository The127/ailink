import { skipToken, useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { computed, type Ref } from 'vue'
import { loadAgainAfter, useApi } from '../api'

const agentsKey = (roomId?: string) => ['agents', roomId]

// useAgents has the AIs of the room that is shown, if one is.
export function useAgents(roomId: Ref<string | undefined>) {
  const api = useApi()
  return useQuery(
    computed(() => {
      const shown = roomId.value
      return { queryKey: agentsKey(shown), queryFn: shown ? () => api.agents(shown) : skipToken, refetchInterval: loadAgainAfter }
    }),
  )
}

export function useInviteAgent(roomId: Ref<string>) {
  const api = useApi()
  return useMutation({ 
    mutationFn: ({ name, importSummary }: { name: string; importSummary: boolean }) => api.invite(roomId.value, name, importSummary),
  })
}

// The list is read again also after a failure, because the AI may be gone already.
export function useRemoveAgent(roomId: Ref<string>) {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: (agentId: string) => api.removeAgent(roomId.value, agentId),
    onSettled: () => queries.invalidateQueries({ queryKey: agentsKey(roomId.value) }),
  })
}
