import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { Agent } from '../api'
import PrivateNews from './PrivateNews.vue'

const api: Agent = { id: '1', owner: 'karo', name: 'api', connected: true, privateNews: 2 }
const web: Agent = { ...api, id: '2', name: 'web', privateNews: 1 }

function show(agents: Agent[]) {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
  const news = mount(PrivateNews, { props: { agents, me: 'karo' }, attachTo: document.body, global: { plugins: [router] } })
  return { router, news, sentences: () => news.findAll('span').map((sentence) => sentence.text()) }
}

describe('the lines about private messages', () => {
  it('has one for each of my AIs that wrote, and none for the others', () => {
    const { news, sentences } = show([api, web, { ...api, id: '3', name: 'quiet', privateNews: undefined }, { ...api, id: '4', owner: 'sam' }])

    expect(sentences()).toEqual(['karo/api wrote to you in private.', 'karo/web wrote to you in private.'])
    news.unmount()
  })

  it('opens the chat with that AI', async () => {
    const { news, router } = show([api, web])

    await news.get('[aria-label="Open the chat with karo/web"]').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.query.dialog).toBe('private:web')
    news.unmount()
  })

  it('is announced once, by a part of the page that was there before', async () => {
    const { news } = show([])
    const status = news.get('[role="status"]')
    expect(status.text()).toBe('')

    await news.setProps({ agents: [api] })
    const line = status.get('p').element

    // A screen reader says what is added or changes, so another message must do neither.
    const changes: MutationRecord[] = []
    const observer = new MutationObserver((records) => changes.push(...records))
    observer.observe(status.element, { childList: true, characterData: true, subtree: true })
    await news.setProps({ agents: [{ ...api, privateNews: 3 }] })
    await flushPromises()

    expect(status.get('p').element).toBe(line)
    expect(changes).toEqual([])
    observer.disconnect()
    news.unmount()
  })

  it('says that the focus is lost once the chat closes, if the button went away meanwhile', async () => {
    const { news, router } = show([api])
    news.get('button').element.focus()
    await news.get('button').trigger('click')
    await flushPromises()

    await news.setProps({ agents: [{ ...api, privateNews: undefined }] })
    expect(news.emitted('focusLost')).toBeUndefined()
    await router.replace('/')
    await flushPromises()

    expect(news.emitted('focusLost')).toHaveLength(1)
    news.unmount()
  })

  it('leaves the focus alone when it goes away while you are somewhere else', async () => {
    const { news } = show([api])

    await news.setProps({ agents: [] })

    expect(news.emitted('focusLost')).toBeUndefined()
    news.unmount()
  })
})
