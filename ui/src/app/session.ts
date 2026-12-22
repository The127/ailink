import { UserManager } from 'oidc-client-ts'
import { createTokens, markLoggedIn, signedOutElsewhere } from './tokens'

export interface Session {
  token: (refused?: string) => Promise<string>
  login: () => Promise<void>
  logout: () => Promise<void>
}

const callbackPath = '/auth/callback'

// startSession returns once someone is logged in. Until then the browser is away
// at the issuer, and the promise stays open.
export async function startSession(onSignedOut: (providerReached: boolean) => void): Promise<Session> {
  const config = (await (await fetch('/api/config')).json()) as { issuer: string; clientId: string }
  const manager = new UserManager({
    authority: config.issuer,
    client_id: config.clientId,
    redirect_uri: `${location.origin}${callbackPath}`,
    post_logout_redirect_uri: location.origin,
    response_type: 'code',
    scope: 'openid profile email',
    // tokens.ts renews, so that only one place uses the refresh token.
    automaticSilentRenew: false,
  })
  const tokens = createTokens(manager, onSignedOut)

  if (location.pathname === callbackPath) {
    const user = await manager.signinRedirectCallback()
    markLoggedIn()
    history.replaceState(null, '', (user.state as string | undefined) ?? '/')
  } else if (signedOutElsewhere()) {
    await manager.removeUser()
  }

  if (!(await manager.getUser())) {
    await tokens.login()
    return new Promise<never>(() => {})
  }
  // Renews a token that ran out while the page was closed.
  await tokens.token()

  return { token: tokens.token, login: tokens.login, logout: tokens.signOut }
}
