import { UserManager, type User } from 'oidc-client-ts'

export interface Session {
  token: () => string
  login: () => Promise<void>
  logout: () => Promise<void>
}

const callbackPath = '/auth/callback'

// startSession returns once someone is logged in. Until then the browser is away
// at the issuer, and the promise stays open.
export async function startSession(): Promise<Session> {
  const config = (await (await fetch('/api/config')).json()) as { issuer: string; clientId: string }
  const manager = new UserManager({
    authority: config.issuer,
    client_id: config.clientId,
    redirect_uri: `${location.origin}${callbackPath}`,
    post_logout_redirect_uri: location.origin,
    response_type: 'code',
    scope: 'openid profile email',
  })

  let user: User | null | undefined
  if (location.pathname === callbackPath) {
    user = await manager.signinRedirectCallback()
    history.replaceState(null, '', (user.state as string | undefined) ?? '/')
  } else {
    user = await manager.getUser()
  }

  const login = () => manager.signinRedirect({ state: location.pathname })
  if (!user || user.expired) {
    await login()
    return new Promise<never>(() => {})
  }

  const current = user
  return {
    token: () => current.access_token,
    login,
    logout: () => manager.signoutRedirect(),
  }
}
