import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, expect, it } from 'vitest'
import AppSelect from './AppSelect.vue'

const twoOptions = { default: () => [h('option', { value: 'one' }, 'One'), h('option', { value: 'two' }, 'Two')] }

describe('AppSelect', () => {
  it("keeps the browser's select, so the keyboard, screen readers and the picker on phones go on working", () => {
    const select = mount(AppSelect, { slots: twoOptions })

    expect(select.find('select').exists()).toBe(true)
    expect(select.findAll('option').map((option) => option.text())).toEqual(['One', 'Two'])
  })

  it('hides the arrow from screen readers', () => {
    const select = mount(AppSelect)

    expect(select.get('svg').attributes('aria-hidden')).toBe('true')
  })

  it('forwards its attributes to the select, so labels and the value go on working', () => {
    const select = mount(AppSelect, { attrs: { id: 'theme', required: true, 'aria-describedby': 'risk', value: 'two' }, slots: twoOptions })

    const element = select.get('select').element as HTMLSelectElement
    expect(element.id).toBe('theme')
    expect(element.required).toBe(true)
    expect(element.getAttribute('aria-describedby')).toBe('risk')
    expect(element.value).toBe('two')
  })

  it('shows the chosen entry and tells about a new one', async () => {
    const select = mount(AppSelect, { props: { modelValue: 'two' }, slots: twoOptions })

    expect((select.get('select').element as HTMLSelectElement).value).toBe('two')
    await select.get('select').setValue('one')
    expect(select.emitted('update:modelValue')).toEqual([['one']])
  })

  it('has a smaller variant for a line of text', () => {
    const field = mount(AppSelect)
    const small = mount(AppSelect, { props: { small: true } })

    expect(field.classes('small')).toBe(false)
    expect(small.classes('small')).toBe(true)
  })
})
