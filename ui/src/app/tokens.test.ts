import { ErrorResponse, type User } from 'oidc-client-ts'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createTokens, markLoggedIn, type Manager } from './tokens'

const hour = 3600

const user = (token: string, expiresIn: number) =>
  ({ access_token: token, refresh_token: `refresh of ${token}`, expires_in: expiresIn, expired: expiresIn <= 0 }) as User

// A manager that holds one user, whose renewal is the given one.
function manager(first: User | null, renewal: () => Promise<User> = () => Promise.resolve(user('new', hour))) {
  let stored = first
  return {
    getUser: vi.fn(() => Promise.resolve(stored)),
    signinSilent: vi.fn(async () => (stored = await renewal())),
    removeUser: vi.fn(async () => {
      stored = null
    }),
    signinRedirect: vi.fn(() => Promise.resolve()),
    signoutRedirect: vi.fn(() => Promise.resolve()),
  } satisfies Manager
}

const refused = () => Promise.reject(new ErrorResponse({ error: 'invalid_grant' }))
const unreachable = () => Promise.reject(new TypeError('Failed to fetch'))

describe('tokens', () => {
  beforeEach(() => {
    localStorage.clear()
    sessionStorage.clear()
  })

  it('gives the token it has while it lasts', async () => {
    // arrange
    const oidc = manager(user('old', hour))

    // act
    const token = await createTokens(oidc, () => {}).token()

    // assert
    expect(token).toBe('old')
    expect(oidc.signinSilent).not.toHaveBeenCalled()
  })

  it('renews a token that is about to run out', async () => {
    // arrange
    const oidc = manager(user('old', 200))

    // act
    const token = await createTokens(oidc, () => {}).token()

    // assert
    expect(token).toBe('new')
  })

  it('renews a token the server refused', async () => {
    // arrange
    const oidc = manager(user('old', hour))

    // act
    const token = await createTokens(oidc, () => {}).token('old')

    // assert
    expect(token).toBe('new')
  })

  it('renews once for calls at the same time, because a refresh token works once', async () => {
    // arrange
    const oidc = manager(user('old', 200))
    const tokens = createTokens(oidc, () => {})

    // act
    const found = await Promise.all([tokens.token(), tokens.token(), tokens.token()])

    // assert
    expect(found).toEqual(['new', 'new', 'new'])
    expect(oidc.signinSilent).toHaveBeenCalledTimes(1)
  })

  it('goes to the login when renewing is refused', async () => {
    // arrange
    const oidc = manager(user('old', 0), refused)

    // act
    const token = createTokens(oidc, () => {}).token()

    // assert
    await expect(token).rejects.toThrow('logged out')
    expect(oidc.signinRedirect).toHaveBeenCalledTimes(1)
  })

  it('goes to the login when there is no refresh token', async () => {
    // arrange
    const oidc = manager({ ...user('old', 0), refresh_token: undefined } as User)

    // act
    const token = createTokens(oidc, () => {}).token()

    // assert
    await expect(token).rejects.toThrow('logged out')
    expect(oidc.signinSilent).not.toHaveBeenCalled()
  })

  it('stays on the page when the provider cannot be reached', async () => {
    // arrange
    const oidc = manager(user('old', 200), unreachable)

    // act
    const token = await createTokens(oidc, () => {}).token()

    // assert
    expect(token).toBe('old')
    expect(oidc.signinRedirect).not.toHaveBeenCalled()
  })

  it('fails without leaving the page when the token ran out and the provider cannot be reached', async () => {
    // arrange
    const oidc = manager(user('old', 0), unreachable)

    // act
    const token = createTokens(oidc, () => {}).token()

    // assert
    await expect(token).rejects.toThrow('Failed to fetch')
    expect(oidc.signinRedirect).not.toHaveBeenCalled()
  })

  it('drops the login after a sign out in another tab', async () => {
    // arrange: this tab logged in, then another one signed out
    vi.useFakeTimers({ now: 1000 })
    markLoggedIn()
    vi.setSystemTime(2000)
    await createTokens(manager(user('other', hour)), () => {}).signOut()
    sessionStorage.setItem('ailink-logged-in', '1000')
    vi.useRealTimers()
    const oidc = manager(user('old', 200))
    const onSignedOut = vi.fn()
    const tokens = createTokens(oidc, onSignedOut)

    // act
    const token = tokens.token()

    // assert
    await expect(token).rejects.toThrow('signed out')
    expect(oidc.removeUser).toHaveBeenCalled()
    expect(oidc.signinSilent).not.toHaveBeenCalled()
    expect(oidc.signinRedirect).not.toHaveBeenCalled()
    expect(onSignedOut).toHaveBeenCalledTimes(1)
  })

  it('keeps a login that came after the sign out', async () => {
    // arrange
    localStorage.setItem('ailink-signed-out', '1000')
    markLoggedIn()

    // act
    const token = await createTokens(manager(user('old', hour)), () => {}).token()

    // assert
    expect(token).toBe('old')
  })

  it('does not log in again while it signs out', async () => {
    // arrange
    const oidc = manager(user('old', hour))
    const tokens = createTokens(oidc, () => {})
    await tokens.signOut()

    // act
    const token = tokens.token()

    // assert
    await expect(token).rejects.toThrow('signed out')
    expect(oidc.signinRedirect).not.toHaveBeenCalled()
    // The sign out itself removes the user, after reading what Keyline needs.
    expect(oidc.removeUser).not.toHaveBeenCalled()
  })

  it('lets a renewal finish before it signs out, so that no tokens stay behind', async () => {
    // arrange
    let finish: (renewed: User) => void = () => {}
    const oidc = manager(user('old', hour), () => new Promise<User>((resolve) => (finish = resolve)))
    const tokens = createTokens(oidc, () => {})
    const token = tokens.token('old').catch(() => {})
    await vi.waitFor(() => expect(oidc.signinSilent).toHaveBeenCalled())

    // act
    const signedOut = tokens.signOut()
    await new Promise((resolve) => setTimeout(resolve))

    // assert
    expect(oidc.signoutRedirect).not.toHaveBeenCalled()
    finish(user('new', hour))
    await Promise.all([signedOut, token])
    expect(oidc.signoutRedirect).toHaveBeenCalled()
    expect(oidc.signinSilent).toHaveBeenCalledTimes(1)
  })

  it('forgets a token that was renewed during a sign out', async () => {
    // arrange
    let finish: (renewed: User) => void = () => {}
    const oidc = manager(user('old', 200), () => new Promise<User>((resolve) => (finish = resolve)))
    const tokens = createTokens(oidc, () => {})
    const token = tokens.token()
    await vi.waitFor(() => expect(oidc.signinSilent).toHaveBeenCalled())
    localStorage.setItem('ailink-signed-out', String(Date.now() + 1000))

    // act
    finish(user('new', hour))

    // assert
    await expect(token).rejects.toThrow('signed out')
    expect(await oidc.getUser()).toBeNull()
  })
})
