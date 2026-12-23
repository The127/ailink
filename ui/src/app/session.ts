import { UserManager, type User } from 'oidc-client-ts'
import { readConfig } from '../api'

export interface Session {
  token: () => string
  login: () => Promise<void>
  logout: () => Promise<void>
}

const callbackPath = '/auth/callback'

// startSession returns once someone is logged in. Until then the browser is away
// at the issuer or shows the home page, and the promise stays open. A link to
// anything but the start leads right to the login, because it has a destination.
export async function startSession(showHome: (login: () => Promise<void>) => void): Promise<Session> {
  const config = await readConfig()
  const manager = new UserManager({
    authority: config.issuer,
    client_id: config.clientId,
    redirect_uri: `${location.origin}${callbackPath}`,
    post_logout_redirect_uri: location.origin,
    response_type: 'code',
    scope: config.scopes,
  })

  let user: User | null | undefined
  if (location.pathname === callbackPath) {
    user = await manager.signinRedirectCallback()
    history.replaceState(null, '', (user.state as string | undefined) ?? '/')
  } else {
    user = await manager.getUser()
  }

  const login = () => manager.signinRedirect({ state: location.pathname + location.search })
  if (!user || user.expired) {
    if (location.pathname === '/') showHome(login)
    else await login()
    return new Promise<never>(() => {})
  }

  // The library renews the token before it runs out and hands over the new one.
  let current = user
  manager.events.addUserLoaded((renewed) => {
    current = renewed
  })
  return {
    token: () => current.access_token,
    login,
    logout: () => manager.signoutRedirect(),
  }
}
