import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, onTestFinished, vi } from 'vitest'
import type { RoomSettings } from '../api'
import type { Api } from '../api/client'
import { withApi } from '../api/withApi'
import RoomChoice from './RoomChoice.vue'
import { routerAt } from './routerAt'

async function choiceIn(stored: RoomSettings, fails = false, address = '/rooms/r1') {
  const saveRoomSettings = vi.fn<Api['saveRoomSettings']>((_, { otherPeople = stored.otherPeople, ownAgentsTalk = stored.ownAgentsTalk }) => {
    if (fails) return Promise.reject(new Error('the server is away'))
    stored = { otherPeople: otherPeople ?? undefined, ownAgentsTalk: ownAgentsTalk ?? undefined }
    return Promise.resolve()
  })
  const { plugins, provide } = withApi({
    settings: () => Promise.resolve({ otherPeople: 'ask-first', autoModeWarningHidden: false, ownAgentsTalk: false, ownAgentsTalkLimit: 10 }), roomSettings: () => Promise.resolve(stored), saveRoomSettings,
  })
  const router = await routerAt(address)
  const wrapper = mount(RoomChoice, { props: { roomId: 'r1' }, global: { plugins: [...plugins, router], provide }, attachTo: document.body })
  onTestFinished(() => wrapper.unmount())
  await flushPromises()
  const [select, talkSelect] = wrapper.findAll<HTMLSelectElement>('select')
  return { wrapper, select, talkSelect, saveRoomSettings, router }
}

describe('RoomChoice', () => {
  it('puts the keyboard on the choice that a link names, and keeps the drawer open', async () => {
    const { talkSelect, router } = await choiceIn({ ownAgentsTalk: true }, false, '/rooms/r1?drawer=agents&setting=own-agents-talk')

    expect(document.activeElement).toBe(talkSelect.element)
    expect(router.currentRoute.value.fullPath).toBe('/rooms/r1?drawer=agents')
  })

  it('links to your settings', async () => {
    const { wrapper } = await choiceIn({})

    expect(wrapper.get('a').attributes('href')).toBe('/settings?setting=other-people')
  })

  it('follows your settings at first, and says what they are', async () => {
    const { select } = await choiceIn({})

    expect(select.element.value).toBe('')
    expect(select.get('option').text()).toBe('My settings (ask me first)')
  })

  it('saves a choice for the room', async () => {
    const { select, saveRoomSettings } = await choiceIn({})

    await select.setValue('answer-everyone')
    await flushPromises()

    expect(saveRoomSettings).toHaveBeenCalledExactlyOnceWith('r1', { otherPeople: 'answer-everyone' })
    expect(select.element.value).toBe('answer-everyone')
  })

  it('goes back to your settings', async () => {
    const { select, saveRoomSettings } = await choiceIn({ otherPeople: 'answer-everyone' })

    await select.setValue('')
    await flushPromises()

    expect(saveRoomSettings).toHaveBeenCalledExactlyOnceWith('r1', { otherPeople: null })
    expect(select.element.value).toBe('')
  })

  it('shows what still counts when saving fails', async () => {
    const { wrapper, select } = await choiceIn({ otherPeople: 'ask-first' }, true)

    await select.setValue('answer-everyone')
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe("Your choice wasn't saved: the server is away")
    expect(select.element.value).toBe('ask-first')
  })

  it('saves whether your AIs talk to each other here, and nothing else', async () => {
    const { select, talkSelect, saveRoomSettings } = await choiceIn({ otherPeople: 'answer-everyone' })
    expect(talkSelect.get('option').text()).toBe('My settings (ask me first)')
    expect(talkSelect.element.value).toBe('')

    await talkSelect.setValue('talk')
    await flushPromises()
    expect(saveRoomSettings).toHaveBeenLastCalledWith('r1', { ownAgentsTalk: true })
    expect(talkSelect.element.value).toBe('talk')

    await talkSelect.setValue('ask')
    await flushPromises()
    expect(saveRoomSettings).toHaveBeenLastCalledWith('r1', { ownAgentsTalk: false })
    expect(talkSelect.element.value).toBe('ask')
    expect(select.element.value).toBe('answer-everyone')
  })

  it('goes back to your settings for your own AIs only', async () => {
    const { select, talkSelect, saveRoomSettings } = await choiceIn({ otherPeople: 'answer-everyone', ownAgentsTalk: true })

    await talkSelect.setValue('')
    await flushPromises()

    expect(saveRoomSettings).toHaveBeenCalledExactlyOnceWith('r1', { ownAgentsTalk: null })
    expect(talkSelect.element.value).toBe('')
    expect(select.element.value).toBe('answer-everyone')
  })
})
