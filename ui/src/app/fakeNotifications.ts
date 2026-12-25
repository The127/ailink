import { vi } from 'vitest'

type Click = () => void

// Gives a test what the browser has for notifications, because happy-dom has
// none of it. Every tab of a test shares it.
export function fakeNotifications({ permission = 'granted' as NotificationPermission, answer = 'granted' as NotificationPermission, refuses = false } = {}) {
  const shown: { title: string; body?: string; tag?: string; click: Click; closed: boolean }[] = []
  let permissionChanged = () => {}

  class FakeNotification {
    static permission = permission
    static requestPermission = vi.fn(() => {
      FakeNotification.permission = answer
      return Promise.resolve(answer)
    })
    private readonly entry
    constructor(title: string, { body, tag }: NotificationOptions = {}) {
      if (refuses) throw new TypeError('Illegal constructor')
      this.entry = { title, body, tag, click: () => {}, closed: false }
      if (FakeNotification.permission === 'granted') shown.push(this.entry)
    }
    addEventListener(_: 'click', click: Click) {
      this.entry.click = click
    }
    close() {
      this.entry.closed = true
    }
  }

  vi.stubGlobal('Notification', FakeNotification)
  vi.stubGlobal('navigator', {
    locks: fakeLocks(),
    permissions: { query: () => Promise.resolve({ addEventListener: (_: string, changed: () => void) => (permissionChanged = changed) }) },
  })

  return {
    shown,
    requestPermission: FakeNotification.requestPermission,
    changePermission(changed: NotificationPermission) {
      FakeNotification.permission = changed
      permissionChanged()
    },
  }
}

function fakeLocks() {
  const held: { name: string }[] = []
  const exclusive = new Map<string, Promise<void>>()

  async function hold(name: string, whileHeld: () => Promise<void>) {
    const lock = { name }
    held.push(lock)
    await whileHeld()
    held.splice(held.indexOf(lock), 1)
  }

  return {
    query: () => Promise.resolve({ held: [...held] }),
    request(name: string, ...rest: [() => Promise<void>] | [LockOptions, () => Promise<void>]) {
      const [options, whileHeld] = rest.length === 2 ? rest : [{}, rest[0]]
      if (options.mode === 'shared') return hold(name, whileHeld)
      const before = exclusive.get(name) ?? Promise.resolve()
      const holding = before.then(() => (options.signal?.aborted ? undefined : hold(name, whileHeld)))
      exclusive.set(name, holding)
      return holding
    },
  }
}
