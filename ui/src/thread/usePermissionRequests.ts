import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { loadAgainAfter, useApi } from '../api'

const permissionRequestsKey = ['permission-requests']

// What my AIs want to do and wait for me with, in every room, also in those that aren't open.
export function usePermissionRequests() {
  const api = useApi()
  return useQuery({ queryKey: permissionRequestsKey, queryFn: () => api.permissionRequests(), refetchInterval: loadAgainAfter })
}

export type Verdict = 'allow' | 'deny'

// The list is read again also after a failure, because the request may have been
// answered elsewhere or closed. It is done once the list no longer holds the request.
export function useAnswerPermission() {
  const api = useApi()
  const queries = useQueryClient()
  return useMutation({
    mutationFn: ({ requestId, verdict }: { requestId: string; verdict: Verdict }) => api.answerPermission(requestId, verdict),
    onSettled: () => queries.invalidateQueries({ queryKey: permissionRequestsKey }),
  })
}
