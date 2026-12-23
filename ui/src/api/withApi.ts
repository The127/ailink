import { VueQueryPlugin } from '@tanstack/vue-query'
import type { Api } from './client'
import { apiKey } from './context'
import { createQueryClient } from './queryClient'

// withApi gives a component in a test what the app gives it, with fake requests.
export function withApi(api: Partial<Api>) {
  return {
    plugins: [[VueQueryPlugin, { queryClient: createQueryClient() }] as [typeof VueQueryPlugin, object]],
    provide: { [apiKey as symbol]: api },
  }
}
