import { beforeEach, describe, expect, it } from 'vitest'
import { chooseTheme, chosenTheme, restoreTheme } from './theme'

const shown = () => document.documentElement.dataset.theme

describe('theme', () => {
  beforeEach(() => {
    localStorage.clear()
    delete document.documentElement.dataset.theme
  })

  it('follows the system when nothing is stored', () => {
    restoreTheme()

    expect(chosenTheme()).toBe('system')
    expect(shown()).toBeUndefined()
  })

  it.each(['light', 'dark'] as const)('restores a stored %s theme', (theme) => {
    localStorage.setItem('ailink.theme', theme)

    restoreTheme()

    expect(chosenTheme()).toBe(theme)
    expect(shown()).toBe(theme)
  })

  it.each(['', 'system', 'sepia'])('follows the system when "%s" is stored', (value) => {
    localStorage.setItem('ailink.theme', value)

    restoreTheme()

    expect(chosenTheme()).toBe('system')
    expect(shown()).toBeUndefined()
  })

  it('shows and stores a chosen theme', () => {
    chooseTheme('dark')

    expect(shown()).toBe('dark')
    expect(localStorage.getItem('ailink.theme')).toBe('dark')
  })

  it('removes the stored choice when the system is chosen', () => {
    chooseTheme('dark')

    chooseTheme('system')

    expect(shown()).toBeUndefined()
    expect(localStorage.getItem('ailink.theme')).toBeNull()
  })
})
