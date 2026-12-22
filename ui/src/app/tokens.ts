import { ErrorResponse, type User, type UserManager } from 'oidc-client-ts'

export type Manager = Pick<UserManager, 'getUser' | 'signinSilent' | 'removeUser' | 'signinRedirect' | 'signoutRedirect'>

// A tab in the background may run its timers only once a minute, and Keyline's
// refresh token runs out together with the access token. So renew well ahead.
const renewAheadSeconds = 300

const signedOutKey = 'ailink-signed-out'
const loggedInKey = 'ailink-logged-in'

// markLoggedIn notes when this tab logged in, to tell it apart from a login that
// someone has signed out of since.
export function markLoggedIn() {
  sessionStorage.setItem(loggedInKey, String(Date.now()))
}

// Keyline accepts a refresh token also after a sign out, so every tab has to see
// for itself that another one signed out. localStorage is what all tabs share.
export function signedOutElsewhere() {
  return Number(localStorage.getItem(signedOutKey)) > Number(sessionStorage.getItem(loggedInKey))
}

export type Tokens = ReturnType<typeof createTokens>

// createTokens keeps the login of this tab: it renews the access token, and it
// goes to the login page only when the provider refuses to renew.
export function createTokens(manager: Manager, onSignedOut: (providerReached: boolean) => void) {
  let renewing: Promise<User> | undefined
  let loggingIn: Promise<void> | undefined
  let signingOut = false
  let dropped = false

  function login() {
    loggingIn ??= manager.signinRedirect({ state: location.pathname }).finally(() => (loggingIn = undefined))
    return loggingIn
  }

  // The login leaves the page. It comes back here only if someone returns with
  // the back button, and then the call has to fail.
  async function loggedOut(): Promise<never> {
    await login()
    throw new Error('you are logged out')
  }

  async function stopIfSignedOut() {
    // The sign out of this tab removes the user itself, after reading it.
    if (!signingOut) {
      if (!signedOutElsewhere()) return
      await manager.removeUser()
      if (!dropped) {
        dropped = true
        onSignedOut(true)
      }
    }
    throw new Error('you are signed out')
  }

  // Two renewals at once would use one refresh token twice, which is refused.
  function renew() {
    renewing ??= manager
      .signinSilent()
      .then((user) => {
        if (!user) throw new Error('the login could not be renewed')
        return user
      })
      .finally(() => (renewing = undefined))
    return renewing
  }

  const runsOut = (user: User) => (user.expires_in ?? Infinity) < renewAheadSeconds

  // token returns an access token that is good for a while. Pass the one the
  // server refused to get another.
  async function token(refused?: string): Promise<string> {
    await stopIfSignedOut()
    const user = await manager.getUser()
    if (!user) return loggedOut()
    if (user.access_token !== refused && !runsOut(user)) return user.access_token
    // Without a refresh token, signinSilent would try a frame, which our
    // Content-Security-Policy refuses.
    if (!user.refresh_token) return loggedOut()

    let renewed: User
    try {
      renewed = await renew()
    } catch (error) {
      if (error instanceof ErrorResponse) return loggedOut()
      // The provider is out of reach. Going to its login page would lose the app.
      if (user.access_token !== refused && !user.expired) return user.access_token
      throw error
    }
    // A sign out during the renewal must not leave the new tokens behind.
    await stopIfSignedOut()
    return renewed.access_token
  }

  async function signOut() {
    // Keyline wants an ID token that hasn't run out to end its login.
    const user = await manager.getUser()
    // A renewal that is under way would store its tokens after the sign out.
    if (renewing || (user?.refresh_token && runsOut(user))) await renew().catch(() => {})
    signingOut = true
    localStorage.setItem(signedOutKey, String(Date.now()))
    try {
      await manager.signoutRedirect()
    } catch (error) {
      console.error(error)
      onSignedOut(false)
    }
  }

  return { token, login, signOut }
}
