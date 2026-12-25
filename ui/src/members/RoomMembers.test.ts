import { flushPromises, mount } from '@vue/test-utils'
import { beforeAll, describe, expect, it, onTestFinished, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { Api, Member } from '../api'
import { withApi } from '../api/withApi'
import { RoomMembers } from '.'

const everyone: Member[] = [
  { id: '1', username: 'karo', manages: true },
  { id: '2', username: 'sam' },
  { id: '3', username: 'lea' },
]

beforeAll(() => {
  // The test browser can't show a dialog on top of the page.
  HTMLDialogElement.prototype.showModal ??= () => {}
})

// The people of a room that karo manages, as the person me sees them.
async function people(me: string, api: Partial<Api> = {}, address = '/') {
  const checkUsername = () => Promise.resolve({ hasUsedAilink: true })
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] })
  await router.push(address)
  const { plugins, provide } = withApi({ members: () => Promise.resolve(everyone), suggestPeople: () => Promise.resolve([]), checkUsername, ...api })
  const panel = mount(RoomMembers, {
    props: { roomId: 'r1', me },
    global: { plugins: [...plugins, router], provide },
  })
  onTestFinished(() => panel.unmount())
  await flushPromises()
  const click = async (selector: string, text: string) => {
    await panel.findAll(selector).find((button) => button.text() === text)!.trigger('click')
    await flushPromises()
  }
  return { panel, router, click }
}

const labels = (panel: Awaited<ReturnType<typeof people>>['panel']) =>
  panel.findAll('li button').map((button) => button.attributes('aria-label'))

describe('the people in a room', () => {
  it('can be removed by who manages the room, who can only hand it over', async () => {
    const { panel } = await people('karo')

    expect(panel.findAll('li b').map((name) => name.text())).toEqual(['karo', 'sam', 'lea'])
    expect(labels(panel)).toEqual(['Hand over this room', 'Remove sam', 'Remove lea'])
  })

  it('can only leave if they do not manage the room', async () => {
    const { panel } = await people('sam')

    expect(labels(panel)).toEqual(['Leave this room'])
  })

  it("aren't claimed to be none while they can't be loaded", async () => {
    const { panel } = await people('karo', { members: () => Promise.reject(new Error('the server is down')) })

    expect(panel.find('ul').exists()).toBe(false)
    expect(panel.get('[role="status"]').text()).toBe("The people can't be loaded: the server is down. Trying again.")
  })
})

describe('removing a person', () => {
  it('asks first, and Cancel keeps them', async () => {
    const removeMember = vi.fn()
    const { panel, click } = await people('karo', { removeMember })

    await panel.get('[aria-label="Remove sam"]').trigger('click')
    await flushPromises()
    expect(panel.get('dialog').text()).toContain('Remove sam?')
    await click('dialog button', 'Cancel')

    expect(removeMember).not.toHaveBeenCalled()
    expect(panel.find('dialog').exists()).toBe(false)
  })

  it('asks the server once when Remove is clicked twice, and then closes', async () => {
    let answer: () => void = () => {}
    const removeMember = vi.fn(() => new Promise<never>((resolve) => (answer = resolve as () => void)))
    const { panel, click } = await people('karo', { removeMember }, '/?dialog=remove-person:2')

    await click('dialog button', 'Remove')
    await click('dialog button', 'Remove')
    expect(removeMember).toHaveBeenCalledExactlyOnceWith('r1', '2')
    answer()
    await flushPromises()

    expect(panel.find('dialog').exists()).toBe(false)
    expect(panel.emitted('left')).toBeUndefined()
  })

  it('says why when it fails', async () => {
    const { panel, click } = await people(
      'karo',
      { removeMember: () => Promise.reject(new Error('the server is down')) },
      '/?dialog=remove-person:2',
    )

    await click('dialog button', 'Remove')

    expect(panel.get('dialog [role="alert"]').text()).toBe("Removing the person failed: the server is down")
  })

  it.each([
    ['karo', '2', true],
    ['karo', '1', false],
    ['sam', '2', true],
    ['sam', '3', false],
  ])('opens by the address for %s and member %s: %s', async (me, memberId, opens) => {
    const { panel } = await people(me, {}, `/?dialog=remove-person:${memberId}`)

    expect(panel.find('dialog').exists()).toBe(opens)
  })
})

it('tells the page when you left', async () => {
  const removeMember = vi.fn(() => Promise.resolve(undefined as never))
  const { panel, click } = await people('sam', { removeMember }, '/?dialog=remove-person:2')
  expect(panel.get('dialog').text()).toContain('Leave this room?')
  expect(panel.get('dialog').text()).toContain('you can then only delete those with images, in your settings')

  await click('dialog button', 'Leave')

  expect(removeMember).toHaveBeenCalledExactlyOnceWith('r1', '2')
  expect(panel.emitted('left')).toHaveLength(1)
})

describe('handing over the room', () => {
  it('sends who was chosen, offers only the others, and closes', async () => {
    const handOverRoom = vi.fn(() => Promise.resolve(undefined as never))
    const { panel, click } = await people('karo', { handOverRoom })

    await click('button', 'Hand over')
    expect(panel.findAll('dialog option:not(:disabled)').map((option) => option.text())).toEqual(['sam', 'lea'])
    await panel.get('dialog select').setValue('3')
    await panel.get('dialog form').trigger('submit')
    await flushPromises()

    expect(handOverRoom).toHaveBeenCalledExactlyOnceWith('r1', '3')
    expect(panel.find('dialog').exists()).toBe(false)
  })

  it('says why when it fails', async () => {
    const handOverRoom = () => Promise.reject(new Error('there is no such person in the room'))
    const { panel } = await people('karo', { handOverRoom }, '/?dialog=hand-over')

    await panel.get('dialog select').setValue('3')
    await panel.get('dialog form').trigger('submit')
    await flushPromises()

    expect(panel.get('dialog [role="alert"]').text()).toBe("The room wasn't handed over: there is no such person in the room")
  })

  it("isn't offered to the others, or when nobody else is there", async () => {
    const { panel: ofSam } = await people('sam', {}, '/?dialog=hand-over')
    const { panel: alone } = await people('karo', { members: () => Promise.resolve(everyone.slice(0, 1)) }, '/?dialog=hand-over')

    expect(ofSam.find('dialog').exists()).toBe(false)
    expect(alone.find('dialog').exists()).toBe(false)
    expect(labels(alone)).toEqual([])
  })
})

describe('taking over the room', () => {
  const karoAway = [{ ...everyone[0]!, away: true }, ...everyone.slice(1)]

  it('asks first, and is only offered while the manager is away', async () => {
    const takeOverRoom = vi.fn(() => Promise.resolve(undefined as never))
    const members = vi.fn(() => Promise.resolve(karoAway))
    const { panel, click } = await people('sam', { members, takeOverRoom })

    await click('li button', 'Take over')
    expect(panel.get('dialog').text()).toContain("karo hasn't used ailink for a long time")
    expect(takeOverRoom).not.toHaveBeenCalled()
    members.mockResolvedValue([{ id: '1', username: 'karo' }, { id: '2', username: 'sam', manages: true }])
    await click('dialog button', 'Take over')

    expect(takeOverRoom).toHaveBeenCalledExactlyOnceWith('r1')
    expect(panel.find('dialog').exists()).toBe(false)
    expect(labels(panel)).toEqual(['Remove karo', 'Hand over this room'])
  })

  it('says that the manager is back, if they come while the dialog is open', async () => {
    const members = vi.fn(() => Promise.resolve(karoAway))
    const takeOverRoom = () => Promise.reject(new Error('too late'))
    const { panel, click } = await people('sam', { members, takeOverRoom }, '/?dialog=take-over')

    members.mockResolvedValue(everyone)
    await click('dialog button', 'Take over')

    expect(panel.get('dialog').text()).toContain('karo was here again, so nobody can take over the room.')
    expect(panel.findAll('dialog button').map((button) => button.text())).toEqual(['Cancel'])
  })
})

describe('inviting a person', () => {
  it('sends the username without spaces around it, and shows the person', async () => {
    const members = vi.fn(() => Promise.resolve(everyone.slice(0, 1)))
    const invitePerson = vi.fn(() => Promise.resolve(everyone[1]))
    const { panel, click } = await people('karo', { members, invitePerson })

    await click('button', 'Invite someone')
    await panel.get('dialog input').setValue(' sam ')
    members.mockResolvedValue(everyone.slice(0, 2))
    await panel.get('dialog form').trigger('submit')
    await flushPromises()

    expect(invitePerson).toHaveBeenCalledExactlyOnceWith('r1', 'sam')
    expect(panel.find('dialog').exists()).toBe(false)
    expect(panel.findAll('li b').map((name) => name.text())).toEqual(['karo', 'sam'])
  })

  it('asks before it invites a name that nobody has used ailink with', async () => {
    const checkUsername = vi.fn(() => Promise.resolve({ hasUsedAilink: false }))
    const invitePerson = vi.fn(() => Promise.resolve(everyone[1]!))
    const { panel, click } = await people('karo', { checkUsername, invitePerson }, '/?dialog=invite-person')

    await panel.get('dialog input').setValue('smam')
    for (let presses = 0; presses < 2; presses++) {
      await panel.get('dialog form').trigger('submit')
      await flushPromises()
    }

    expect(invitePerson).not.toHaveBeenCalled()
    expect(panel.get('dialog [role="alert"]').text()).toContain('Nobody called smam has used ailink yet.')

    await click('dialog button', 'Invite smam anyway')
    expect(invitePerson).toHaveBeenCalledExactlyOnceWith('r1', 'smam')
    expect(panel.find('dialog').exists()).toBe(false)
  })

  it('takes the answer to its question while the list of people is still loading', async () => {
    const members = vi.fn(() => Promise.resolve(everyone.slice(0, 1)))
    const checkUsername = () => Promise.resolve({ hasUsedAilink: false })
    const invitePerson = vi.fn(() => Promise.resolve(everyone[1]!))
    const { panel, click } = await people('karo', { members, checkUsername, invitePerson }, '/?dialog=invite-person')
    members.mockReturnValue(new Promise(() => {}))

    await panel.get('dialog input').setValue('smam')
    await panel.get('dialog form').trigger('submit')
    await flushPromises()
    await click('dialog button', 'Invite smam anyway')

    expect(invitePerson).toHaveBeenCalledExactlyOnceWith('r1', 'smam')
  })

  it('takes the question back when the name is changed', async () => {
    const checkUsername = vi.fn((username: string) => Promise.resolve({ hasUsedAilink: username === 'sam' }))
    const invitePerson = vi.fn(() => Promise.resolve(everyone[1]!))
    const { panel } = await people('karo', { checkUsername, invitePerson }, '/?dialog=invite-person')

    await panel.get('dialog input').setValue('smam')
    await panel.get('dialog form').trigger('submit')
    await flushPromises()
    await panel.get('dialog input').setValue('sam')
    expect(panel.find('dialog [role="alert"]').exists()).toBe(false)
    await panel.get('dialog form').trigger('submit')
    await flushPromises()

    expect(invitePerson).toHaveBeenCalledExactlyOnceWith('r1', 'sam')
  })

  it('asks once when it is submitted twice, and says why when it fails', async () => {
    let refuse: (error: Error) => void = () => {}
    const invitePerson = vi.fn(() => new Promise<never>((_, reject) => (refuse = reject)))
    const { panel } = await people('karo', { invitePerson }, '/?dialog=invite-person')

    await panel.get('dialog input').setValue('sam')
    await panel.get('dialog form').trigger('submit')
    await panel.get('dialog form').trigger('submit')
    refuse(new Error('the server is down'))
    await flushPromises()

    expect(invitePerson).toHaveBeenCalledOnce()
    expect(panel.get('dialog [role="alert"]').text()).toBe('Nobody was invited: the server is down')
  })
})
