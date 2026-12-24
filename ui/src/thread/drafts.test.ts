import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { forgetDrafts, restoreDrafts, useDraft, useDraftImages, useDraftReply } from './drafts'

describe('drafts', () => {
  beforeEach(() => {
    sessionStorage.clear()
    restoreDrafts('karo')
  })
  afterEach(() => vi.unstubAllGlobals())

  it('come back to the same person after the page was left, each in its room', () => {
    useDraft('r1').value = 'the first room'
    useDraft('r2').value = 'the second room'

    restoreDrafts('karo')

    expect(useDraft('r1').value).toBe('the first room')
    expect(useDraft('r2').value).toBe('the second room')
  })

  it('are hidden from someone else who logs in, and erased', () => {
    useDraft('r1').value = 'only for karo'

    restoreDrafts('sam')

    expect(useDraft('r1').value).toBe('')
    expect(sessionStorage).toHaveLength(0)
    restoreDrafts('karo')
    expect(useDraft('r1').value).toBe('')
  })

  it('keep images only until the page is left or the login ends', () => {
    const image = { key: 1, file: new Blob(['pixels']), description: 'a password' }
    useDraftImages('r1').value = [image]
    expect(useDraftImages('r1').value).toHaveLength(1)
    expect(sessionStorage).toHaveLength(0)

    useDraft('r1').value = 'look'
    expect(sessionStorage.getItem('ailink.drafts')).not.toContain('a password')
    forgetDrafts()

    expect(useDraftImages('r1').value).toEqual([])
  })

  it('leave nothing in the browser when the box is emptied', () => {
    useDraft('r1').value = 'never mind'

    useDraft('r1').value = ''

    expect(sessionStorage).toHaveLength(0)
  })

  it('are gone after signing out, and what is typed then is not stored', () => {
    useDraft('r1').value = 'before'

    forgetDrafts()
    expect(useDraft('r1').value).toBe('')
    useDraft('r1').value = 'after'

    expect(sessionStorage).toHaveLength(0)
  })

  it.each(['no json', 'null', '{"username":"karo"}', '{"username":"karo","drafts":[1]}'])('start empty when the browser holds %j', (broken) => {
    sessionStorage.setItem('ailink.drafts', broken)

    restoreDrafts('karo')

    expect(useDraft('r1').value).toBe('')
  })

  it('keep which message they answer, also without a text, until neither is left', () => {
    const reply = { messageId: '7', author: 'sam' }
    useDraftReply('r1').value = reply

    restoreDrafts('karo')

    expect(useDraftReply('r1').value).toEqual(reply)
    expect(useDraftReply('r2').value).toBeUndefined()
    useDraftReply('r1').value = undefined
    expect(sessionStorage).toHaveLength(0)
  })

  it('come back from before replies were stored', () => {
    sessionStorage.setItem('ailink.drafts', '{"username":"karo","drafts":[["r1","hello"]]}')

    restoreDrafts('karo')

    expect(useDraft('r1').value).toBe('hello')
    expect(useDraftReply('r1').value).toBeUndefined()
  })

  it('last until the page is left when the storage refuses', () => {
    const refuse = () => {
      throw new DOMException('refused', 'QuotaExceededError')
    }
    vi.stubGlobal('sessionStorage', { getItem: refuse, setItem: refuse, removeItem: refuse })

    restoreDrafts('karo')
    useDraft('r1').value = 'still here'

    expect(useDraft('r1').value).toBe('still here')
    expect(forgetDrafts).not.toThrow()
  })
})
