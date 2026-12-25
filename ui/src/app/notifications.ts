import { computed, ref } from 'vue'

const stored = 'ailink.notifications'
const storedNotified = 'ailink.notified'
const storedSignOut = 'ailink.signedOut'
const rememberedNotices = 100

// What a notification says and does. Its text can show on a locked screen, so it never
// holds what someone wrote.
export interface Notice {
  // The message that it is about.
  id: string
  roomId: string
  title: string
  body: string
  open: () => void
}

export type Notifications = 'unsupported' | 'blocked' | 'off' | 'on'

const supported = ref(false)
const permission = ref<NotificationPermission>('default')
const wanted = ref(false)
// Signing out keeps the browser's choice for the next login.
const signedOut = ref(false)

export const notifications = computed<Notifications>(() => {
  if (!supported.value) return 'unsupported'
  if (permission.value === 'denied') return 'blocked'
  return permission.value === 'granted' && wanted.value && !signedOut.value ? 'on' : 'off'
})

// Reads what the browser allows and what was chosen, and follows both from then
// on, because another tab or the browser's settings can change them.
export function restoreNotifications(signal?: AbortSignal) {
  supported.value = canNotify()
  signedOut.value = false
  readChoice()
  if (!supported.value) return
  readPermission()
  addEventListener('storage', followOtherTabs, { signal })
  navigator.permissions?.query({ name: 'notifications' }).then(
    (status) => status.addEventListener('change', readPermission, { signal }),
    // Without it, a change shows after the next click or reload.
    () => {},
  )
}

export async function turnNotificationsOn() {
  permission.value = await Notification.requestPermission()
  if (permission.value !== 'granted') return
  localStorage.setItem(stored, 'on')
  signedOut.value = false
  readChoice()
}

export function turnNotificationsOff() {
  localStorage.removeItem(stored)
  readChoice()
}

// Stops them in every tab until someone logs in again or turns them on.
export function stopNotifications() {
  signedOut.value = true
  localStorage.setItem(storedSignOut, String(Date.now()))
}

// Every tab finds the same message, a background tab maybe a minute later. The
// tag only replaces a notification that is still there, so without the list it
// would come back after it was dismissed.
export async function notifyOnce(notice: Notice) {
  await navigator.locks.request('ailink.notify', async () => {
    if (notifications.value !== 'on') return
    const notified = (localStorage.getItem(storedNotified) ?? '').split(' ')
    if (notified.includes(notice.id)) return
    localStorage.setItem(storedNotified, [...notified, notice.id].slice(-rememberedNotices).join(' '))
    if (!(await isLookedAt(notice.roomId))) show(notice)
  })
}

// Says to every tab that someone looks at the room, until the returned function
// is called. The browser also ends it when the tab closes or crashes.
export function lookAt(roomId: string) {
  let stopLooking = () => {}
  const looking = new Promise<void>((resolve) => (stopLooking = resolve))
  void navigator.locks.request(lookingAt(roomId), { mode: 'shared' }, () => looking)
  return stopLooking
}

async function isLookedAt(roomId: string) {
  const { held } = await navigator.locks.query()
  return held?.some(({ name }) => name === lookingAt(roomId)) ?? false
}

const lookingAt = (roomId: string) => `ailink.lookingAt.${roomId}`

function show({ id, title, body, open }: Notice) {
  try {
    const notification = new Notification(title, { body, tag: id })
    notification.addEventListener('click', () => {
      window.focus()
      open()
      notification.close()
    })
  } catch {
    supported.value = false
  }
}

// Some mobile browsers have Notification but throw when a page makes one. Before
// the permission is given, trying it shows nothing.
function canNotify() {
  if (!('Notification' in window) || !('locks' in navigator)) return false
  if (Notification.permission !== 'default') return true
  try {
    new Notification('')
    return true
  } catch {
    return false
  }
}

function readPermission() {
  permission.value = Notification.permission
}

function readChoice() {
  wanted.value = localStorage.getItem(stored) === 'on'
}

function followOtherTabs({ key }: StorageEvent) {
  if (key === storedSignOut) signedOut.value = true
  else readChoice()
}
