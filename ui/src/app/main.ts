import '@fontsource/atkinson-hyperlegible-next/400.css'
import '@fontsource/atkinson-hyperlegible-next/500.css'
import '@fontsource/atkinson-hyperlegible-next/700.css'
import '@fontsource/atkinson-hyperlegible-next/800.css'
import '@fontsource/atkinson-hyperlegible-mono/400.css'
import '../design/tokens.css'
import '../design/base.css'
import { VueQueryPlugin } from '@tanstack/vue-query'
import { createApp } from 'vue'
import { apiKey, createApi, createQueryClient } from '../api'
import { HomePage } from '../home'
import { restoreDrafts } from '../thread'
import AppShell from './AppShell.vue'
import { restoreNotifications } from './notifications'
import { appRouter } from './router'
import { startSession } from './session'
import { restoreTheme } from './theme'

async function start() {
  restoreTheme()
  restoreNotifications()
  const session = await startSession((login) => createApp(HomePage, { login }).mount('#app'))
  const api = createApi({ token: session.token, onLoggedOut: () => void session.login() })
  // The server names you, because it knows which claim holds the username.
  const { username } = await api.me()
  restoreDrafts(username)
  createApp(AppShell, { me: username, logout: session.logout })
    .provide(apiKey, api)
    .use(VueQueryPlugin, { queryClient: createQueryClient() })
    .use(appRouter())
    .mount('#app')
}

start().catch((error: Error) => {
  console.error(error)
  const retry = document.createElement('a')
  retry.href = '/'
  retry.textContent = 'Try again'
  document.getElementById('app')?.replaceChildren(`Login failed: ${error.message}. `, retry)
})
