import { mount } from '@vue/test-utils'
import { SendIcon } from '@lucide/vue'
import { describe, expect, it } from 'vitest'
import AppIcon from './AppIcon.vue'

describe('AppIcon', () => {
  it('is hidden from screen readers', () => {
    const icon = mount(AppIcon, { props: { icon: SendIcon } })

    expect(icon.get('svg').attributes('aria-hidden')).toBe('true')
  })

  it('takes the colour of the text', () => {
    const icon = mount(AppIcon, { props: { icon: SendIcon } })

    expect(icon.get('svg').attributes('stroke')).toBe('currentColor')
  })
})
