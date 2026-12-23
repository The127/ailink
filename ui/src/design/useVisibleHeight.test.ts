import { afterEach, describe, expect, it, vi } from 'vitest'
import { effectScope } from 'vue'
import { useVisibleHeight } from './useVisibleHeight'

function viewportOf(height: number, scale = 1) {
  const viewport = Object.assign(new EventTarget(), { height, scale })
  vi.stubGlobal('visualViewport', viewport)
  return viewport
}

describe('useVisibleHeight', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('leaves out what the keyboard of a phone covers', () => {
    const viewport = viewportOf(800)
    const scope = effectScope()
    const visibleHeight = scope.run(useVisibleHeight)!
    expect(visibleHeight.value).toBe(800)

    viewport.height = 450
    viewport.dispatchEvent(new Event('resize'))

    expect(visibleHeight.value).toBe(450)
    scope.stop()
  })

  it('stays the same when you zoom in', () => {
    viewportOf(400, 2)
    const scope = effectScope()

    expect(scope.run(useVisibleHeight)!.value).toBe(800)
    scope.stop()
  })
})
