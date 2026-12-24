import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { Message, OpenQuestion } from '../api'
import { withApi } from '../api/withApi'
import { RoomThread, useQuestions } from '.'

const asks = (roomId: string, text: string): OpenQuestion => ({ roomId, messageId: text, agent: 'api', from: 'sam/web', text, askedAt: '2026-12-22T12:00:00Z' })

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
