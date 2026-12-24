import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import type { OpenQuestion, PermissionRequest } from '../api'
import { withApi } from '../api/withApi'
import WaitingQuestions from './WaitingQuestions.vue'

const request: PermissionRequest = {
  id: 'p1', roomId: 'r1', agent: 'api', tool: 'Bash', description: 'List <b>files</b>', arguments: '{ "command": "ls [x](https://example.com) @karo <img src=x>" }',
  argumentsComplete: true, askedAt: '2026-12-22T12:00:00Z',
}
const question: OpenQuestion = { roomId: 'r1', messageId: '7', agent: 'api', from: 'sam', text: '@karo/api why?', askedAt: '2026-12-22T12:00:00Z' }

async function bar(permissionRequests: PermissionRequest[], reply: () => Promise<never> = () => Promise.resolve() as Promise<never>, questions: OpenQuestion[] = []) {
  const [answerPermission, approve] = [vi.fn(reply), vi.fn(reply)]
  const waiting = mount(WaitingQuestions, { props: { questions, permissionRequests, me: 'karo' }, global: withApi({ answerPermission, approve }) })
  vi.advanceTimersByTime(1000)
  await nextTick()
  const button = (text: string) => waiting.findAll('button').find((candidate) => candidate.text() === text)
  return { waiting, answerPermission, approve, button }
}

describe('what your AI wants to do', () => {
  beforeEach(() => vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] }))
  afterEach(() => vi.useRealTimers())

  it('shows the tool and its arguments as plain text, and what the AI says apart from them', async () => {
    const { waiting } = await bar([request])

    expect(waiting.text()).toContain('karo/api wants to use Bash on your machine')
    expect(waiting.get('pre').element.textContent).toBe(request.arguments)
    expect(waiting.text()).toContain('karo/api says about it: List <b>files</b>')
    expect(waiting.find('a, img').exists()).toBe(false)
  })

  it('has the answers below the arguments, so that nobody allows what they have not scrolled through', async () => {
    const { waiting, button } = await bar([request])

    const order = waiting.get('pre').element.compareDocumentPosition(button('Allow once')!.element)

    expect(order).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
  })

  it.each([
    ['Allow once', 'allow'],
    ['Deny', 'deny'],
  ])('answers with "%s"', async (name, verdict) => {
    const { answerPermission, button } = await bar([request])

    await button(name)!.trigger('click')

    expect(answerPermission).toHaveBeenCalledExactlyOnceWith('p1', verdict)
  })

  it('only offers to deny what may not show in full', async () => {
    const { waiting, button } = await bar([{ ...request, argumentsComplete: false }])

    expect(waiting.findAll('button').map((candidate) => candidate.text())).toEqual(['Deny'])
    expect(waiting.text()).toContain('To allow it, look in your terminal.')
    expect(button('Allow once')).toBeUndefined()
  })

  it.each([
    ['Allow once', 'Not allowed: that question is already answered'],
    ['Deny', 'Not denied: that question is already answered'],
  ])('says why when "%s" fails', async (name, problem) => {
    const { waiting, button } = await bar([request], () => Promise.reject(new Error('that question is already answered')))

    await button(name)!.trigger('click')
    await flushPromises()

    expect(waiting.get('[role="alert"]').text()).toBe(problem)
  })

  it('answers once when both buttons are clicked at once', async () => {
    const { answerPermission, button } = await bar([request], () => new Promise<never>(() => {}))

    await button('Deny')!.trigger('click')
    await button('Allow once')!.trigger('click')

    expect(answerPermission).toHaveBeenCalledExactlyOnceWith('p1', 'deny')
  })

  it('does not take a click that was meant for what was there before', async () => {
    const { waiting, answerPermission, approve, button } = await bar([], undefined, [question])

    await waiting.setProps({ permissionRequests: [request] })
    await button('Allow once')!.trigger('click')
    await button('Let karo/api reply')!.trigger('click')

    expect(answerPermission).not.toHaveBeenCalled()
    expect(approve).not.toHaveBeenCalled()
  })
})
