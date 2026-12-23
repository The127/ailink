import { QueryClient } from '@tanstack/vue-query'

export function createQueryClient() {
  // ailink can run in a network without internet, so what the browser says about
  // being online doesn't matter. A request that can't get through has to fail.
  const networkMode = 'always'
  return new QueryClient({
    defaultOptions: {
      // The lists are read every few seconds anyway, which is the next try.
      queries: { networkMode, retry: false },
      mutations: { networkMode },
    },
  })
}
