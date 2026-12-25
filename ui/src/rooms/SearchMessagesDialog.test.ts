import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { FoundMessage, FoundMessages } from '../api'
import { withApi } from '../api/withApi'
import SearchMessagesDialog from './SearchMessagesDialog.vue'

const message = (excerpt: string): FoundMessage => ({
  roomId: 'r1', roomName: 'login fails', messageId: excerpt, author: 'sam/web', sentAt: '2026-12-22T12:00:00Z', excerpt,
})

enableAutoUnmount(afterEach)

// Each search waits until the test answers it.
function open() {
  const searches: { text: string; signal: AbortSignal; answer: (found: FoundMessages) => void; fail: (error: Error) => void }[] = []
  const searchMessages = vi.fn((text: string, signal: AbortSignal) =>
    new Promise<FoundMessages>((answer, fail) => searches.push({ text, signal, answer, fail })))
  const { plugins, provide } = withApi({ searchMessages })
  const RouterLink = { props: ['to'], template: '<a :href="`${to.path}?message=${to.query.message}`"><slot /></a>' }
  const dialog = mount(SearchMessagesDialog, { attachTo: document.body, global: { plugins, provide, stubs: { RouterLink } } })
  const search = async (text: string) => {
    await dialog.get('input').setValue(text)
    await dialog.get('form').trigger('submit')
    await flushPromises()
  }
  const answer = async (index: number, messages: FoundMessage[], hasMore = false) => {
    searches[index].answer({ messages, hasMore })
    await flushPromises()
  }
  const excerpts = () => dialog.findAll('.excerpt').map((excerpt) => excerpt.text())
  return { dialog, searches, search, answer, excerpts, status: () => dialog.get('[role="status"]').text() }
}

describe('SearchMessagesDialog', () => {
  it('searches only when asked to, for exactly what was typed', async () => {
    const { dialog, searches, search, status } = open()
    await dialog.get('input').setValue(' ERR_42 ')
    expect(searches).toHaveLength(0)

    await search(' ERR_42 ')

    expect(searches.map(({ text }) => text)).toEqual([' ERR_42 '])
    expect(status()).toBe('Searching.')
  })

  it('shows where, by whom and when each message was written, and links to it', async () => {
    const { dialog, search, answer, status } = open()
    await search('ERR_42')

    await answer(0, [message('it says ERR_42')])

    const link = dialog.get('a')
    expect(link.attributes('href')).toBe('/rooms/r1?message=it says ERR_42')
    expect(link.text()).toMatch(/login fails.*sam\/web, 22 Dec 2026, \d\d:\d\d.*it says ERR_42/s)
    expect(status()).toBe('1 message')
  })

  it('shows a message as plain text', async () => {
    const { dialog, search, answer, excerpts } = open()
    await search('bold')

    await answer(0, [message('**bold** <b>bold</b>')])

    expect(excerpts()).toEqual(['**bold** <b>bold</b>'])
    expect(dialog.find('.excerpt b').exists()).toBe(false)
  })

  it.each([
    ['nothing was found', [], false, 'No message has that in its text.'],
    ['there are more', [message('one'), message('two')], true, 'These are the newest 2. There are more.'],
  ])('says when %s', async (_, messages, hasMore, expected) => {
    const { search, answer, status } = open()
    await search('ERR_42')

    await answer(0, messages, hasMore)

    expect(status()).toBe(expected)
  })

  it('cancels a search when a newer one starts, and never shows its late results', async () => {
    const { searches, search, answer, excerpts } = open()
    await search('old')
    await search('new')
    expect(searches.map(({ signal }) => signal.aborted)).toEqual([true, false])

    await answer(1, [message('new')])
    await answer(0, [message('old')])

    expect(excerpts()).toEqual(['new'])
  })

  it('cancels the search when it is closed', async () => {
    const { dialog, searches, search } = open()
    await search('ERR_42')

    dialog.unmount()

    expect(searches[0].signal.aborted).toBe(true)
  })

  it('says why a search failed', async () => {
    const { dialog, searches, search } = open()
    await search('ERR_42')

    searches[0].fail(new Error('the server failed'))
    await flushPromises()

    expect(dialog.get('[role="alert"]').text()).toBe("The search didn't work: the server failed")
  })
})
