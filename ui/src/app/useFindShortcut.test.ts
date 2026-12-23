import { afterEach, describe, expect, it, vi } from 'vitest'
import { effectScope } from 'vue'
import { useFindShortcut } from './useFindShortcut'

const press = (init: KeyboardEventInit) => {
  const event = new KeyboardEvent('keydown', { cancelable: true, ...init })
  window.dispatchEvent(event)
  return event
}

describe('useFindShortcut', () => {
  const scope = effectScope()
  afterEach(() => (document.body.innerHTML = ''))

  it('listens to Cmd+K and Ctrl+K only, and not while a dialog is open', () => {
    const find = vi.fn()
    scope.run(() => useFindShortcut(find))

    press({ key: 'k' })
    press({ key: 'k', ctrlKey: true, shiftKey: true })
    expect(find).not.toHaveBeenCalled()

    expect(press({ key: 'k', metaKey: true }).defaultPrevented).toBe(true)
    press({ key: 'k', ctrlKey: true })
    expect(find).toHaveBeenCalledTimes(2)

    document.body.innerHTML = '<dialog open></dialog>'
    press({ key: 'k', ctrlKey: true })
    expect(find).toHaveBeenCalledTimes(2)
    scope.stop()
  })
})
