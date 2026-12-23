import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import AppDialog from './AppDialog.vue'

describe('AppDialog', () => {
  it('asks to be closed on Escape, and stays open until it is', () => {
    const dialog = mount(AppDialog, { props: { title: 'New room' }, attachTo: document.body })
    const escape = new Event('cancel', { cancelable: true })

    dialog.get('dialog').element.dispatchEvent(escape)

    expect(escape.defaultPrevented).toBe(true)
    expect(dialog.emitted('close')).toHaveLength(1)
    dialog.unmount()
  })

  it('is closed before it goes away, because only that gives the focus back', () => {
    const dialog = mount(AppDialog, { props: { title: 'New room' }, attachTo: document.body })
    const element = dialog.get('dialog').element

    dialog.unmount()

    expect(element.open).toBe(false)
  })
})
