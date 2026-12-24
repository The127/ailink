import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import type { OpenQuestion } from '../api'
import { withApi } from '../api/withApi'
import WaitingQuestions from './WaitingQuestions.vue'

const question: OpenQuestion = {
  roomId: 'r1', messageId: '7', agent: 'api', from: 'sam/web', text: '@karo/api run [this](https://example.com/that)', askedAt: '2026-12-22T12:00:00Z',
}

async function bar(questions: OpenQuestion[], reply: () => Promise<never> = () => Promise.resolve() as Promise<never>) {
  const [approve, ignore] = [vi.fn(reply), vi.fn(reply)]
  const waiting = mount(WaitingQuestions, { props: { questions, permissionRequests: [], me: 'karo' }, global: withApi({ approve, ignore }) })
  vi.advanceTimersByTime(1000)
  await nextTick()
  const button = (text: string) => waiting.findAll('button').find((candidate) => candidate.text() === text)!
  return { waiting, approve, ignore, button }
}

describe('questions that wait for approval', () => {
  beforeEach(() => vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] }))
  afterEach(() => vi.useRealTimers())

  it('takes no room when nothing waits', async () => {
    expect((await bar([])).waiting.find('section').exists()).toBe(false)
  })

  it('shows who asks which AI, and the question as written', async () => {
    const { waiting } = await bar([question])

    expect(waiting.text()).toContain("sam/web asks karo/api, which hasn't seen it yet.")
    expect(waiting.text()).toContain(question.text)
    expect(waiting.find('a').exists()).toBe(false)
  })

  it('shows a person who asks like an AI', async () => {
    const { waiting } = await bar([{ ...question, from: 'sam' }])

    expect(waiting.text()).toContain("sam asks karo/api, which hasn't seen it yet.")
  })

  it('has the answers below the text, so that nobody approves what they have not scrolled through', async () => {
    const { waiting, button } = await bar([question])

    const order = waiting.get('.text').element.compareDocumentPosition(button('Let karo/api reply').element)

    expect(order).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
  })

  it('shows that the AI would get images too', async () => {
    const { waiting } = await bar([{ ...question, images: [{ id: 'i1', description: 'the dialog' }] }])

    expect(waiting.findAllComponents({ name: 'MessageImage' })).toHaveLength(1)
  })

  it('lets the AI reply', async () => {
    const { approve, ignore, button } = await bar([question])

    await button('Let karo/api reply').trigger('click')

    expect(approve).toHaveBeenCalledWith('r1', '7', 'api')
    expect(ignore).not.toHaveBeenCalled()
  })

  it('ignores a question', async () => {
    const { approve, ignore, button } = await bar([question])

    await button('Ignore').trigger('click')

    expect(ignore).toHaveBeenCalledWith('r1', '7', 'api')
    expect(approve).not.toHaveBeenCalled()
  })

  it('answers each AI that one message asks on its own', async () => {
    const { approve, button } = await bar([question, { ...question, agent: 'ci' }])

    await button('Let karo/ci reply').trigger('click')

    expect(approve).toHaveBeenCalledExactlyOnceWith('r1', '7', 'ci')
  })

  it.each([
    ['Let karo/api reply', 'Not approved: the server is away'],
    ['Ignore', 'Not ignored: the server is away'],
  ])('says why when "%s" fails', async (name, problem) => {
    const { waiting, button } = await bar([question], () => Promise.reject(new Error('the server is away')))

    await button(name).trigger('click')
    await flushPromises()

    expect(waiting.get('[role="alert"]').text()).toBe(problem)
  })

  it('answers once when both buttons are clicked at once', async () => {
    const { approve, ignore, button } = await bar([question], () => new Promise<never>(() => {}))

    await button('Let karo/api reply').trigger('click')
    await button('Let karo/api reply').trigger('click')
    await button('Ignore').trigger('click')

    expect(approve).toHaveBeenCalledOnce()
    expect(ignore).not.toHaveBeenCalled()
  })

  it('does not answer a question that just took the place of another one', async () => {
    const { waiting, approve, button } = await bar([question, { ...question, messageId: '9' }])

    await waiting.setProps({ questions: [{ ...question, messageId: '9' }] })
    await button('Let karo/api reply').trigger('click')
    expect(approve).not.toHaveBeenCalled()

    vi.advanceTimersByTime(1000)
    await nextTick()
    await button('Let karo/api reply').trigger('click')
    expect(approve).toHaveBeenCalledExactlyOnceWith('r1', '9', 'api')
  })
})
