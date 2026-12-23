import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { ApiError, type Agent, type Message } from '../api'
import { withApi } from '../api/withApi'
import MessageList from './MessageList.vue'
import { roomIdKey } from './writeToThread'

const sentAt = '2026-12-22T12:00:00Z'
const question: Message = { id: 'q', author: 'karo/api', text: 'Which way?', sentAt, choices: ['Retry **it**', 'Let karo/api reply'] }
const answer: Message = {
  id: 'a', author: 'karo', text: '@karo/api Retry **it**', sentAt, mentions: ['karo/api'], answer: { messageId: 'q', choice: 'Retry **it**' },
}
const api: Agent = { id: '1', owner: 'karo', name: 'api', connected: true }

describe('the choices of a question', () => {
  const lists: { unmount: () => void }[] = []

  function open({ me = 'karo', agents = [api], news = [question], choose = vi.fn(() => new Promise<Message>(() => {})) } = {}) {
    const { plugins, provide } = withApi({ choose })
    const list = mount(MessageList, {
      props: { history: [], news, older: 'none', me, agents },
      global: { plugins, provide: { ...provide, [roomIdKey as symbol]: ref('r1') } },
      attachTo: document.body,
    })
    lists.push(list)
    return { list, choose, buttons: () => list.findAll('[data-choices] button') }
  }

  afterEach(() => lists.splice(0).forEach((list) => list.unmount()))

  it('are buttons for the owner, as plain text and named with the question', () => {
    const { list, buttons } = open()
    const group = list.get('[data-choices]')
    const name = group.attributes('aria-labelledby')!.split(' ').map((id) => document.getElementById(id)?.textContent).join(' ')

    expect(buttons().map((button) => button.text())).toEqual(['Retry **it**', 'Let karo/api reply'])
    expect(group.attributes('role')).toBe('group')
    expect(name).toBe('karo/api lets you choose Which way?')
  })

  it.each([
    ['for someone else', 'sam', [api]],
    ['when the AI is not in the room', 'karo', [{ ...api, name: 'cli' }]],
    ["when only another person's AI of that name is there", 'karo', [{ ...api, owner: 'sam' }]],
  ])('are text %s', (_, me, agents) => {
    const { list, buttons } = open({ me, agents })

    expect(buttons()).toHaveLength(0)
    expect(list.findAll('[data-choices] li').map((choice) => choice.text())).toEqual(question.choices)
  })

  it('sends one answer, also after a second click', async () => {
    const { buttons, choose } = open()

    await buttons()[0].trigger('click')
    await buttons()[1].trigger('click')
    await flushPromises()

    expect(choose.mock.calls).toEqual([['r1', 'q', 'Retry **it**']])
    expect(buttons()[0].attributes('aria-disabled')).toBe('true')
  })

  it('give way to what was chosen, and keep the focus', async () => {
    const { list, buttons } = open()
    ;(buttons()[1].element as HTMLElement).focus()

    await list.setProps({ news: [question, answer] })

    expect(buttons()).toHaveLength(0)
    expect(list.get('[data-choices]').text()).toMatch(/^karo chose Retry \*\*it\*\*\s*\d\d:\d\d$/)
    expect(document.activeElement).toBe(list.get('[data-choices]').element)
  })

  it("leave the focus where it is when it isn't on them", async () => {
    const { list } = open()

    await list.setProps({ news: [question, answer] })

    expect(document.activeElement).toBe(document.body)
  })

  it('say why an answer was refused, and show what someone chose in another tab', async () => {
    const choose = vi.fn(() => Promise.reject(new ApiError(409, 'that question is already answered')))
    const { list, buttons } = open({ choose })

    await buttons()[1].trigger('click')
    await flushPromises()
    expect(list.get('[data-choices] [role="alert"]').text()).toBe('Not sent: that question is already answered')

    await list.setProps({ news: [question, answer] })
    expect(list.find('[role="alert"]').exists()).toBe(false)
    expect(list.get('[data-choices]').text()).toContain('karo chose Retry')
  })

  it('go away with a deleted question, and the focus goes to the conversation', async () => {
    const { list, buttons } = open()
    ;(buttons()[0].element as HTMLElement).focus()

    await list.setProps({ news: [{ id: 'q', author: 'karo/api', text: '', sentAt, deleted: true }] })

    expect(list.find('[data-choices]').exists()).toBe(false)
    expect(document.activeElement).toBe(list.get('[role="log"]').element)
  })

  it('make an answer that shows as it is and that only the question can take away', () => {
    const { list } = open({ news: [question, answer] })
    const line = list.findAll('article')[1]

    expect(line.text()).toContain('@karo/api Retry **it**')
    expect(line.findAll('button').map((button) => button.text())).toEqual(['Reply'])
  })
})
