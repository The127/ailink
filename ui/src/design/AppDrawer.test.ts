import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import AppDrawer from './AppDrawer.vue'

describe('AppDrawer', () => {
  it('asks to be closed on Escape, and stays open until it is', () => {
    const drawer = mount(AppDrawer, { props: { label: 'Rooms', side: 'left' }, attachTo: document.body })
    const escape = new Event('cancel', { cancelable: true })

    drawer.get('dialog').element.dispatchEvent(escape)

    expect(escape.defaultPrevented).toBe(true)
    expect(drawer.emitted('close')).toHaveLength(1)
    drawer.unmount()
  })

  it('is closed before it goes away, because only that gives the focus back', () => {
    const drawer = mount(AppDrawer, { props: { label: 'Rooms', side: 'left' }, attachTo: document.body })
    const element = drawer.get('dialog').element

    drawer.unmount()

    expect(element.open).toBe(false)
  })
})
