import { flushPromises, mount } from '@vue/test-utils'
import { beforeAll, describe, expect, it, onTestFinished, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { Api, Message } from '../api'
import { withApi } from '../api/withApi'
import { RoomThread } from '.'

const said = (id: string, author: string, text: string): Message => ({ id, author, text, sentAt: '2026-12-22T12:00:00Z' })

describe('deleting a message', () => {
  beforeAll(() => {
    // The test browser can't show a dialog on top of the page.
    HTMLDialogElement.prototype.showModal ??= () => {}
  })

  // A room in which karo is logged in. The news come when the test says so.
  async function room(deleteMessage: Api['deleteMessage'], address = '/') {
    let tell: (news: Message[]) => void = () => {}
    const messages = [said('1', 'karo', 'hunter2'), said('2', 'karo/api', 'by my AI'), said('3', 'sam', 'by sam')]
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
    await router.push(address)
    const { plugins, provide } = withApi({
      history: () => Promise.resolve({ messages, hasOlder: false }),
      messages: () => new Promise<Message[]>((resolve) => (tell = resolve)),
      questions: () => Promise.resolve([]),
      deleteMessage,
    })
    const page = mount(RoomThread, {
      props: { roomId: 'r1', me: 'karo', agents: [], questions: [], permissionRequests: [] },
      global: { plugins: [...plugins, router], provide },
    })
    onTestFinished(() => page.unmount())
    await flushPromises()
    const click = async (text: string) => {
      await page.findAll('dialog button').find((button) => button.text() === text)!.trigger('click')
      await flushPromises()
    }
    return {
      page, router, click,
      ask: async () => {
        await page.get('article button[aria-label^="Delete"]').trigger('click')
        await flushPromises()
      },
      tell: async (news: Message[]) => {
        tell(news)
        await flushPromises()
      },
    }
  }

  it('asks first, showing the message, and Cancel keeps it', async () => {
    const deleteMessage = vi.fn()
    const { page, router, ask, click } = await room(deleteMessage)

    await ask()
    expect(page.get('dialog').text()).toContain('hunter2')
    expect(page.get('dialog').text()).toContain("You can't undo this.")
    await click('Cancel')

    expect(deleteMessage).not.toHaveBeenCalled()
    expect(page.find('dialog').exists()).toBe(false)
    expect(router.currentRoute.value.fullPath).toBe('/')
  })

  it('lets the keyboard scroll a long message, and starts on what changes nothing', async () => {
    const { page, ask } = await room(vi.fn())

    await ask()

    expect(page.get('dialog [role="group"]').attributes()).toMatchObject({ 'aria-label': 'The message', tabindex: '0' })
    expect(page.findAll('dialog [autofocus]').map((element) => element.text())).toEqual(['Cancel'])
  })

  it('asks the server once when Delete is clicked twice, and then closes', async () => {
    let answer: () => void = () => {}
    const deleteMessage = vi.fn(() => new Promise<never>((resolve) => (answer = resolve as () => void)))
    const { page, router, ask, click } = await room(deleteMessage)
    await ask()

    await click('Delete')
    await click('Delete')
    expect(deleteMessage).toHaveBeenCalledExactlyOnceWith('r1', '1')
    answer()
    await flushPromises()

    expect(page.find('dialog').exists()).toBe(false)
    expect(router.currentRoute.value.fullPath).toBe('/')
  })

  it.each(['before', 'after'])('drops the text when the news come %s the answer', async (order) => {
    let answer: () => void = () => {}
    const { page, router, ask, click, tell } = await room(() => new Promise<never>((resolve) => (answer = resolve as () => void)))
    await ask()
    await click('Delete')

    const steps = [() => tell([{ ...said('4', 'karo', ''), deletes: '1' }]), async () => (answer(), await flushPromises())]
    for (const step of order === 'before' ? steps : steps.reverse()) await step()

    expect(page.text()).not.toContain('hunter2')
    expect(page.get('article').text()).toContain('This message was deleted.')
    expect(page.find('dialog').exists()).toBe(false)
    expect(router.currentRoute.value.fullPath).toBe('/')
  })

  it('says why when it fails, and lets you try again', async () => {
    const deleteMessage = vi.fn(() => Promise.reject(new Error('the server is down')))
    const { page, ask, click } = await room(deleteMessage)
    await ask()

    await click('Delete')
    expect(page.get('dialog [role="alert"]').text()).toBe('Deleting failed: the server is down')
    await click('Delete')

    expect(deleteMessage).toHaveBeenCalledTimes(2)
    expect(page.get('article').text()).toContain('hunter2')
  })

  it('says that it failed also when the dialog was closed before', async () => {
    let fail: (reason: Error) => void = () => {}
    const { page, ask, click } = await room(() => new Promise<never>((_, reject) => (fail = reject)))
    await ask()
    await click('Delete')
    await click('Cancel')

    fail(new Error('the server is down'))
    await flushPromises()

    expect(page.find('dialog').exists()).toBe(false)
    expect(page.get('[role="alert"]').text()).toBe('Deleting failed: the server is down')
  })

  it.each([
    ['1', true],
    ['2', true],
    ['3', false],
    ['unknown', false],
  ])('opens by the address of message %s: %s', async (id, opens) => {
    const { page } = await room(vi.fn(), `/?dialog=delete:${id}`)

    expect(page.find('dialog').exists()).toBe(opens)
  })
})
