import { useQuery } from '@tanstack/vue-query'
import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { useLoadProblem } from './useLoadProblem'
import { withApi } from './withApi'

describe('useLoadProblem', () => {
  afterEach(() => vi.useRealTimers())

  it('keeps the reason while it tries again, and drops it once it works', async () => {
    vi.useFakeTimers()
    let answer: Promise<string[]> = Promise.reject(new Error('the server is down'))
    const queryFn = vi.fn(() => answer)
    const user = defineComponent({
      setup: () => ({ problem: useLoadProblem(useQuery({ queryKey: ['x'], queryFn, refetchInterval: 1000 })) }),
      template: '<i />',
    })
    const { vm } = mount(user, { global: withApi({}) })
    await vi.advanceTimersByTimeAsync(0)
    expect(vm.problem).toBe('the server is down')

    let load: (list: string[]) => void = () => {}
    answer = new Promise((resolve) => (load = resolve))
    await vi.advanceTimersByTimeAsync(1000)
    expect(queryFn).toHaveBeenCalledTimes(2)
    expect(vm.problem).toBe('the server is down')

    load([])
    await vi.advanceTimersByTimeAsync(0)
    expect(vm.problem).toBe('')
  })
})
