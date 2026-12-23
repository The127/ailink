import { MutationObserver, onlineManager, QueryObserver } from '@tanstack/vue-query'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createQueryClient } from './queryClient'

describe('the query client', () => {
  afterEach(() => {
    onlineManager.setOnline(true)
    vi.useRealTimers()
  })

  it('sends requests also when the browser says it is offline', async () => {
    onlineManager.setOnline(false)
    const request = () => Promise.reject(new Error('Failed to fetch'))
    const queries = createQueryClient()

    await expect(queries.fetchQuery({ queryKey: ['x'], queryFn: request })).rejects.toThrow('Failed to fetch')
    await expect(new MutationObserver(queries, { mutationFn: request }).mutate()).rejects.toThrow('Failed to fetch')
  })

  it('asks once for each read', async () => {
    vi.useFakeTimers()
    const request = vi.fn(() => Promise.reject(new Error('Failed to fetch')))

    const stop = new QueryObserver(createQueryClient(), { queryKey: ['x'], queryFn: request }).subscribe(() => {})
    await vi.advanceTimersByTimeAsync(60_000)
    stop()

    expect(request).toHaveBeenCalledOnce()
  })
})
