import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { Message, OpenQuestion } from '../api'
import { withApi } from '../api/withApi'
import { RoomThread, useQuestions } from '.'

const asks = (roomId: string, text: string): OpenQuestion => ({ roomId, messageId: text, agent: 'api', from: 'sam/web', text, askedAt: '2026-12-22T12:00:00Z' })

it('goes to the message in the address, and takes it out of there', async () => {
  const message = (id: string): Message => ({ id, author: 'sam', text: id, sentAt: '2026-12-22T12:00:00Z' })
  const history = vi.fn(() => Promise.resolve({ messages: [message('m1'), message('m2')], hasOlder: false }))
  const { plugins, provide } = withApi({ history, messages: () => new Promise(() => {}) })
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
  await router.push('/?message=m1&dialog=x')

  const thread = mount(RoomThread, {
    props: { roomId: 'r1', me: 'karo', agents: [], questions: [], permissionRequests: [] },
    attachTo: document.body,
    global: { plugins: [...plugins, router], provide },
  })
  await flushPromises()

  expect((document.activeElement as HTMLElement).dataset.message).toBe('m1')
  expect(router.currentRoute.value.query).toEqual({ dialog: 'x' })
  thread.unmount()
})

it('puts the keyboard into the conversation when the line about a private message goes away', async () => {
  const { plugins, provide } = withApi({ history: () => Promise.resolve({ messages: [], hasOlder: false }), messages: () => new Promise(() => {}) })
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
  const agent = { id: '1', owner: 'karo', name: 'api', connected: true }
  const thread = mount(RoomThread, {
    props: { roomId: 'r1', me: 'karo', agents: [{ ...agent, privateNews: 1 }], questions: [], permissionRequests: [] },
    attachTo: document.body,
    global: { plugins: [...plugins, router], provide },
  })
  await flushPromises()
  thread.get<HTMLElement>('[aria-label="Open the chat with karo/api"]').element.focus()

  await thread.setProps({ agents: [agent] })
  await flushPromises()

  expect(document.activeElement).toBe(thread.get('[role="log"]').element)
  thread.unmount()
})

describe('the questions of a room', () => {
  it('shows those of this room only, and as soon as they are asked', async () => {
    let say: (messages: Message[]) => void = () => {}
    const messages = vi.fn(() => new Promise<Message[]>((resolve) => (say = resolve)))
    const history = vi.fn(() => Promise.resolve({ messages: [], hasOlder: false }))
    const questions = vi.fn((): Promise<OpenQuestion[]> => Promise.resolve([]))
    // Stands in for the app, which reads the questions and hands them down.
    const Shell = defineComponent(() => {
      const { data } = useQuestions()
      return () => h(RoomThread, { roomId: 'r1', me: 'karo', agents: [], questions: data.value ?? [], permissionRequests: [] })
    })
    const { plugins, provide } = withApi({ history, messages, questions })
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
    const shell = mount(Shell, { global: { plugins: [...plugins, router], provide } })
    await flushPromises()
    expect(shell.find('section').exists()).toBe(false)

    questions.mockResolvedValue([asks('r1', 'asked here'), asks('r2', 'asked elsewhere')])
    say([{ id: '1', author: 'sam/web', text: 'asked here', sentAt: '2026-12-22T12:00:00Z' }])
    await flushPromises()

    expect(shell.get('section').text()).toContain('asked here')
    expect(shell.get('section').text()).not.toContain('asked elsewhere')
    shell.unmount()
  })
})
