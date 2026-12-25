import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { Room } from '../api'
import RoomsPanel from './RoomsPanel.vue'

const openRoom: Room = { id: '1', name: 'login fails', openedBy: 'karo', openedAt: '2026-12-22T12:00:00Z' }
const closedRoom: Room = { ...openRoom, id: '2', name: 'slow build', closedBy: 'sam', closedAt: '2026-12-23T12:00:00Z' }

function panelWith(rooms: Room[], waiting = new Map<string, number>()) {
  return mount(RoomsPanel, {
    props: { me: 'karo', logout: () => Promise.resolve(), problem: '', rooms, waiting },
    global: { stubs: { AccountLine: true, RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' } } },
  })
}

describe('RoomsPanel', () => {
  it('keeps closed rooms out of the open ones, in a list that is folded at first', () => {
    const panel = panelWith([closedRoom, openRoom])
    const closedRooms = panel.get('details')

    expect(panel.findAll('li').map((item) => item.get('b').text())).toEqual(['login fails', 'slow build'])
    expect(closedRooms.findAll('li').map((item) => item.get('b').text())).toEqual(['slow build'])
    expect(closedRooms.attributes('open')).toBeUndefined()
  })

  it('links to the settings', () => {
    expect(panelWith([]).get('a[href="/settings"]').text()).toBe('Settings')
  })

  it('has an icon in front of every action', () => {
    const actions = panelWith([]).findAll('.actions > *')

    expect(actions.map((action) => action.findAll('svg').length)).toEqual([1, 1, 1, 1])
  })

  it('has no list of closed rooms when there are none', () => {
    expect(panelWith([openRoom]).find('details').exists()).toBe(false)
  })

  it('shows on the folded list how many questions wait in closed rooms', () => {
    const panel = panelWith([openRoom, closedRoom, { ...closedRoom, id: '3' }], new Map([['1', 1], ['2', 2], ['3', 3]]))

    expect(panel.get('summary [role="img"]').attributes('aria-label')).toBe('5 waiting for you in closed rooms')
  })

  it('marks the folded list when a closed room has new messages, and not for an open one', () => {
    const unread = { unread: true }
    const markOn = (rooms: Room[]) => panelWith(rooms).find('summary [role="img"]')

    expect(markOn([openRoom, { ...closedRoom, ...unread }]).attributes('aria-label')).toBe('new messages in closed rooms')
    expect(markOn([{ ...openRoom, ...unread }, closedRoom]).exists()).toBe(false)
  })

  it('marks the folded list when your AI wrote to you in private in a closed room', () => {
    const markOf = (news: Partial<Room>) => panelWith([openRoom, { ...closedRoom, ...news }]).get('summary [role="img"]').attributes('aria-label')

    expect(markOf({ hasPrivateNews: true })).toBe('new private messages in closed rooms')
    expect(markOf({ hasPrivateNews: true, unread: true })).toBe('new messages in closed rooms, new private messages in closed rooms')
  })

  it('marks the folded list when someone invited you to a closed room', () => {
    const panel = panelWith([openRoom, { ...closedRoom, invitedBy: 'sam' }])

    expect(panel.get('summary [role="img"]').attributes('aria-label')).toBe('someone invited you to a closed room')
  })
})
