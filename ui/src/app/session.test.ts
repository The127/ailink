import { beforeEach, describe, expect, it, vi } from 'vitest'
import { startSession } from './session'

const manager = vi.hoisted(() => ({
  getUser: vi.fn(),
  signinRedirect: vi.fn(),
  events: { addUserLoaded: vi.fn() },
}))

vi.mock('oidc-client-ts', () => ({
  UserManager: class {
    constructor() {
      return manager
    }
  },
}))
vi.mock('../api', () => ({ readConfig: async () => ({ issuer: 'https://auth.example.com', clientId: 'ailink-web', scopes: 'openid' }) }))

describe('startSession', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    manager.getUser.mockResolvedValue(null)
  })

  it('shows the home page at the start address and logs in only when asked', async () => {
    history.replaceState(null, '', '/')
    const showHome = vi.fn()

    void startSession(showHome)
    await vi.waitFor(() => expect(showHome).toHaveBeenCalledOnce())
    expect(manager.signinRedirect).not.toHaveBeenCalled()

    await showHome.mock.calls[0][0]()
    expect(manager.signinRedirect).toHaveBeenCalledWith({ state: '/' })
  })

  it('leads from a link to a room right to the login', async () => {
    history.replaceState(null, '', '/rooms/1?dialog=invite')
    const showHome = vi.fn()

    void startSession(showHome)
    await vi.waitFor(() => expect(manager.signinRedirect).toHaveBeenCalledWith({ state: '/rooms/1?dialog=invite' }))
    expect(showHome).not.toHaveBeenCalled()
  })

  it('shows the home page when the login has run out', async () => {
    history.replaceState(null, '', '/')
    manager.getUser.mockResolvedValue({ expired: true })
    const showHome = vi.fn()

    void startSession(showHome)
    await vi.waitFor(() => expect(showHome).toHaveBeenCalledOnce())
  })

  it('skips the home page for someone who is logged in', async () => {
    history.replaceState(null, '', '/')
    manager.getUser.mockResolvedValue({ expired: false, access_token: 'token' })
    const showHome = vi.fn()

    const session = await startSession(showHome)

    expect(session.token()).toBe('token')
    expect(showHome).not.toHaveBeenCalled()
  })
})
