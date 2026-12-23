import { afterEach, describe, expect, it } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'
import { useTabTitle } from './useTabTitle'

describe('useTabTitle', () => {
  const scope = effectScope()
  afterEach(() => scope.stop())

  it('names the open room, and only ailink without one', async () => {
    const roomName = ref<string>()
    scope.run(() => useTabTitle(roomName))
    expect(document.title).toBe('ailink')

    roomName.value = 'Login fails on Windows'
    await nextTick()
    expect(document.title).toBe('Login fails on Windows · ailink')

    roomName.value = 'Build is slow'
    await nextTick()
    expect(document.title).toBe('Build is slow · ailink')

    roomName.value = undefined
    await nextTick()
    expect(document.title).toBe('ailink')
  })
})
