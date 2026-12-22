import '@fontsource/atkinson-hyperlegible-next/400.css'
import '@fontsource/atkinson-hyperlegible-next/500.css'
import '@fontsource/atkinson-hyperlegible-next/700.css'
import '@fontsource/atkinson-hyperlegible-next/800.css'
import '@fontsource/atkinson-hyperlegible-mono/400.css'
import '../design/tokens.css'
import '../design/base.css'
import { createApp } from 'vue'
import { apiKey, createApi } from '../api'
import { clearDrafts } from '../thread'
import AppShell from './AppShell.vue'
import { appRouter } from './router'
import { startSession } from './session'
import { restoreTheme } from './theme'

async function start() {
  restoreTheme()
  // The session can end while the app still starts, before there is anything to unmount.
  let unmount = () => {}
  const session = await startSession((providerReached) => {
    unmount()
    showWithLink(
      providerReached
        ? "You're signed out. "
        : "You're signed out here, but the login provider couldn't be reached, so you're still logged in there. ",
      'Log in',
    )
  })
  const api = createApi({ token: session.token, onLoggedOut: () => void session.login().catch(console.error) })
  // The server names you: Keyline puts the username only into the access token.
  const { username } = await api.me()
  const logout = () => {
    clearDrafts()
    return session.logout()
  }
  const app = createApp(AppShell, { me: username, logout }).provide(apiKey, api).use(appRouter())
  app.mount('#app')
  unmount = () => app.unmount()
}

// A new load of the page starts over with the login.
function showWithLink(text: string, label: string) {
  const link = document.createElement('a')
  link.href = '/'
  link.textContent = label
  document.getElementById('app')?.replaceChildren(text, link)
}

start().catch((error: Error) => {
  console.error(error)
  showWithLink(`Login failed: ${error.message}. `, 'Try again')
})
