import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { defineComponent, ref } from 'vue'
import type { RoomSettings } from '../api'
import { withApi } from '../api/withApi'
import { useOwnAgentsTalkLink } from './useOwnAgentsTalkLink'

afterEach(() => vi.unstubAllGlobals())

async function linkWith(inRoom: () => Promise<RoomSettings>, narrow = false, roomId: string | undefined = 'r1') {
  vi.stubGlobal('matchMedia', () => ({ matches: narrow, addEventListener: () => {}, removeEventListener: () => {} }))
  let link: ReturnType<typeof useOwnAgentsTalkLink> | undefined
  const Shell = defineComponent(() => {
    link = useOwnAgentsTalkLink(ref(roomId))
    return () => null
  })
  mount(Shell, { global: withApi({ roomSettings: inRoom }) })
  await flushPromises()
  return link?.value
}

it('leads to the settings page when the room has no choice of its own', async () => {
  expect(await linkWith(() => Promise.resolve({ otherPeople: 'ask-first' }))).toEqual({ to: { path: '/settings', query: { setting: 'own-agents-talk' } } })
})

it.each([true, false])('leads to the choice for the room if there is one: %s', async (ownAgentsTalk) => {
  const link = await linkWith(() => Promise.resolve({ ownAgentsTalk }))

  expect(link).toEqual({ to: { path: '/rooms/r1', query: { setting: 'own-agents-talk' } }, replace: true })
})

it('opens the drawer for it on a narrow screen', async () => {
  const link = await linkWith(() => Promise.resolve({ ownAgentsTalk: true }), true)

  expect(link).toEqual({ to: { path: '/rooms/r1', query: { drawer: 'agents', setting: 'own-agents-talk' } } })
})

it('leads nowhere while the choice is unknown', async () => {
  expect(await linkWith(() => Promise.reject(new Error('the server is away')))).toBeUndefined()
})

it('asks for nothing without a room', async () => {
  const inRoom = vi.fn(() => Promise.resolve({}))
  await linkWith(inRoom, false, '')

  expect(inRoom).not.toHaveBeenCalled()
})
