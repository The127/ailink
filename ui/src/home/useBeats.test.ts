import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { effectScope, nextTick } from 'vue'
import { beats } from './exampleThread'
import { useBeats } from './useBeats'

function play(lessMotion: boolean) {
  vi.stubGlobal('matchMedia', () => ({ matches: lessMotion }))
  const scope = effectScope()
  return { ...scope.run(useBeats)!, stop: () => scope.stop() }
}

describe('useBeats', () => {
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('goes on to the next beat, and stands still while paused', async () => {
    const { beat, playing, stop } = play(false)

    await vi.advanceTimersByTimeAsync(beats[0].milliseconds)
    expect(beat.value).toBe(beats[1])

    playing.value = false
    await nextTick()
    await vi.advanceTimersByTimeAsync(60_000)
    expect(beat.value).toBe(beats[1])
    stop()
  })

  it('shows the whole thread at once to someone who wants less motion', async () => {
    const { beat, playing, stop } = play(true)

    await vi.advanceTimersByTimeAsync(60_000)

    expect(playing.value).toBe(false)
    expect(beat.value).toBe(beats[beats.length - 1])
    stop()
  })
})
