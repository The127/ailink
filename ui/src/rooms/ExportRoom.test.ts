import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Api, Room } from '../api'
import { withApi } from '../api/withApi'
import ExportRoom from './ExportRoom.vue'

const room: Room = { id: 'r1', name: 'login: fails', openedBy: 'karo', openedAt: '2026-12-22T12:00:00Z' }

const exportOf = (exportRoom: Api['exportRoom']) => mount(ExportRoom, { props: { room }, global: withApi({ exportRoom }) })

describe('ExportRoom', () => {
  const saved: { name: string; address: string }[] = []

  beforeEach(() => {
    vi.useFakeTimers()
    saved.length = 0
    vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:file')
    vi.spyOn(URL, 'revokeObjectURL').mockReturnValue()
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      saved.push({ name: this.download, address: this.href })
    })
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('saves the room under its name, and frees the memory later', async () => {
    const file = new Blob(['# login'])
    const exportRoom = vi.fn<Api['exportRoom']>().mockResolvedValue(file)

    await exportOf(exportRoom).get('button').trigger('click')
    await flushPromises()

    expect(exportRoom).toHaveBeenCalledExactlyOnceWith('r1')
    expect(URL.createObjectURL).toHaveBeenCalledExactlyOnceWith(file)
    expect(saved).toEqual([{ name: 'login- fails.md', address: 'blob:file' }])
    expect(URL.revokeObjectURL).not.toHaveBeenCalled()
    vi.runAllTimers()
    expect(URL.revokeObjectURL).toHaveBeenCalledExactlyOnceWith('blob:file')
  })

  it('says that it is at work, and loads the room only once meanwhile', async () => {
    let finish: (file: Blob) => void = () => {}
    const exportRoom = vi.fn<Api['exportRoom']>(() => new Promise((resolve) => (finish = resolve)))
    const wrapper = exportOf(exportRoom)

    await wrapper.get('button').trigger('click')
    await wrapper.get('button').trigger('click')

    expect(wrapper.get('[role="status"]').text()).toBe('Exporting the room.')
    finish(new Blob())
    await flushPromises()
    expect(wrapper.find('[role="status"]').exists()).toBe(false)
    expect(exportRoom).toHaveBeenCalledOnce()
  })

  it('saves nothing when the export fails, and says why', async () => {
    const wrapper = exportOf(() => Promise.reject(new Error('network error')))

    await wrapper.get('button').trigger('click')
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe("The room wasn't exported: network error")
    expect(saved).toEqual([])
  })
})
