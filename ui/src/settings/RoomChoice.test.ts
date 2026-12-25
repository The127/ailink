import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { RoomSettings } from '../api'
import type { Api } from '../api/client'
import { withApi } from '../api/withApi'
import RoomChoice from './RoomChoice.vue'

async function choiceIn(stored: RoomSettings, fails = false) {
  const answer = (change: RoomSettings) => (fails ? Promise.reject(new Error('the server is away')) : Promise.resolve(void (stored = change)))
  const saveRoomSettings = vi.fn<Api['saveRoomSettings']>((...[, settings]) => answer(settings))
  const clearRoomSettings = vi.fn<(roomId: string) => Promise<void>>(() => answer({}))
  const saveRoomOwnAgentsTalk = vi.fn<Api['saveRoomOwnAgentsTalk']>((...[, allowed]) => answer({ ...stored, ownAgentsTalk: allowed }))
  const clearRoomOwnAgentsTalk = vi.fn<(roomId: string) => Promise<void>>(() => answer({ otherPeople: stored.otherPeople }))
  const wrapper = mount(RoomChoice, {
    props: { roomId: 'r1' },
    global: withApi({
      settings: () => Promise.resolve({ otherPeople: 'ask-first', autoModeWarningHidden: false, ownAgentsTalk: false, ownAgentsTalkLimit: 10 }), roomSettings: () => Promise.resolve(stored), saveRoomSettings, clearRoomSettings,
      saveRoomOwnAgentsTalk, clearRoomOwnAgentsTalk,
    }),
  })
  await flushPromises()
  const [select, talkSelect] = wrapper.findAll<HTMLSelectElement>('select')
  return { wrapper, select, talkSelect, saveRoomSettings, clearRoomSettings, saveRoomOwnAgentsTalk, clearRoomOwnAgentsTalk }
}

describe('RoomChoice', () => {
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
    const { select, clearRoomSettings, saveRoomSettings } = await choiceIn({ otherPeople: 'answer-everyone' })

    await select.setValue('')
    await flushPromises()

    expect(clearRoomSettings).toHaveBeenCalledExactlyOnceWith('r1')
    expect(saveRoomSettings).not.toHaveBeenCalled()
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
    const { select, talkSelect, saveRoomOwnAgentsTalk, saveRoomSettings } = await choiceIn({ otherPeople: 'answer-everyone' })
    expect(talkSelect.get('option').text()).toBe('My settings (ask me first)')
    expect(talkSelect.element.value).toBe('')

    await talkSelect.setValue('talk')
    await flushPromises()
    expect(saveRoomOwnAgentsTalk).toHaveBeenLastCalledWith('r1', true)
    expect(talkSelect.element.value).toBe('talk')

    await talkSelect.setValue('ask')
    await flushPromises()
    expect(saveRoomOwnAgentsTalk).toHaveBeenLastCalledWith('r1', false)
    expect(talkSelect.element.value).toBe('ask')
    expect(select.element.value).toBe('answer-everyone')
    expect(saveRoomSettings).not.toHaveBeenCalled()
  })

  it('goes back to your settings for your own AIs only', async () => {
    const { select, talkSelect, clearRoomOwnAgentsTalk, clearRoomSettings } = await choiceIn({ otherPeople: 'answer-everyone', ownAgentsTalk: true })

    await talkSelect.setValue('')
    await flushPromises()

    expect(clearRoomOwnAgentsTalk).toHaveBeenCalledExactlyOnceWith('r1')
    expect(clearRoomSettings).not.toHaveBeenCalled()
    expect(talkSelect.element.value).toBe('')
    expect(select.element.value).toBe('answer-everyone')
  })
})
