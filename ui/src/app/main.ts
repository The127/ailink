import '@fontsource/atkinson-hyperlegible-next/400.css'
import '@fontsource/atkinson-hyperlegible-next/500.css'
import '@fontsource/atkinson-hyperlegible-next/700.css'
import '@fontsource/atkinson-hyperlegible-next/800.css'
import '@fontsource/atkinson-hyperlegible-mono/400.css'
import '../design/tokens.css'
import '../design/base.css'
import { createApp } from 'vue'
import { apiKey, createApi } from '../api'
import AppShell from './AppShell.vue'
import { appRouter } from './router'
import { startSession } from './session'
import { restoreTheme } from './theme'

async function start() {
  restoreTheme()
  const session = await startSession()
  const api = createApi({ token: session.token, onLoggedOut: () => void session.login() })
  // The server names you: Keyline puts the username only into the access token.
  const { username } = await api.me()
  createApp(AppShell, { me: username, logout: session.logout }).provide(apiKey, api).use(appRouter()).mount('#app')
}

start().catch((error: Error) => {
  console.error(error)
  const retry = document.createElement('a')
  retry.href = '/'
  retry.textContent = 'Try again'
  document.getElementById('app')?.replaceChildren(`Login failed: ${error.message}. `, retry)
})
