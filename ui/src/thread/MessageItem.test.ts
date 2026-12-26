import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { ref } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { settingsAddress } from '../design'
import MessageItem from './MessageItem.vue'
import { ownAgentsTalkLinkKey } from './writeToThread'

const router = () => createRouter({ history: createMemoryHistory(), routes: [{ path: '/:any(.*)*', component: { render: () => null } }] })

describe('MessageItem', () => {
  it.each([
    ['karo/api', 1],
    ['karo', 0],
  ])('says once that an author is an AI, and not for a person: %s', (author, times) => {
    const message = { id: '1', author, text: 'It works.', sentAt: '2026-12-22T12:00:00Z' }

    const item = mount(MessageItem, { props: { message, me: 'karo', agents: [] } })

    expect(item.findAll('[role="img"][aria-label="AI"]')).toHaveLength(times)
  })

  it('says which of your AIs got a message of another one without asking you', () => {
    const agents = ['hetzner', 'web'].map((name) => ({ id: name, owner: 'karo', name, connected: true }))
    const message = {
      id: '1', author: 'karo/api', text: '@karo/hetzner @karo/gone why?', sentAt: '2026-12-22T12:00:00Z',
      letThroughTo: ['karo/hetzner', 'karo/gone'],
    }

    const item = mount(MessageItem, { props: { message, me: 'karo', agents } })

    expect(item.findAll('[data-let-through]').map((note) => note.text())).toEqual([
      'Reached karo/hetzner without asking you, because of your settings',
    ])
    expect(item.find('a').exists()).toBe(false)
  })

  it('links to the setting that let it through, once that is known', () => {
    const agents = [{ id: '1', owner: 'karo', name: 'hetzner', connected: true }]
    const message = { id: '1', author: 'karo/api', text: '@karo/hetzner why?', sentAt: '2026-12-22T12:00:00Z', letThroughTo: ['karo/hetzner'] }

    const item = mount(MessageItem, {
      props: { message, me: 'karo', agents },
      global: { plugins: [router()], provide: { [ownAgentsTalkLinkKey as symbol]: ref({ to: settingsAddress('own-agents-talk') }) } },
    })

    expect(item.get('[data-let-through]').text()).toBe('Reached karo/hetzner without asking you, because of your settings')
    expect(item.get('[data-let-through] a').attributes('href')).toBe('/settings?setting=own-agents-talk')
  })

  it('says which of your AIs a message had to wait for because of the limit, and links to it', () => {
    const agents = ['hetzner', 'web'].map((name) => ({ id: name, owner: 'karo', name, connected: true }))
    const message = {
      id: '1', author: 'karo/api', text: '@karo/hetzner @karo/gone why?', sentAt: '2026-12-22T12:00:00Z', overLimitFor: ['karo/hetzner', 'karo/gone'],
    }

    const item = mount(MessageItem, { props: { message, me: 'karo', agents }, global: { plugins: [router()] } })

    expect(item.findAll('[data-over-limit]').map((note) => note.text().replace(/\s+/g, ' '))).toEqual([
      "Didn't reach karo/hetzner without asking you, because your AIs had sent each other as many messages in a row as you allow",
    ])
    expect(item.get('[data-over-limit] a').attributes('href')).toBe('/settings?setting=own-agents-talk-limit')
  })

  it('has an icon on "Delete" that leaves its name alone', () => {
    const message = { id: '1', author: 'karo', text: 'It works.', sentAt: '2026-12-22T12:00:00Z' }

    const item = mount(MessageItem, { props: { message, me: 'karo', agents: [] } })
    const deleteButton = item.get('button[aria-label="Delete this message by karo"]')

    expect(deleteButton.text()).toBe('Delete')
    expect(deleteButton.find('svg').exists()).toBe(true)
  })
})
