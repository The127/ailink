import '@fontsource/atkinson-hyperlegible-next/400.css'
import '@fontsource/atkinson-hyperlegible-next/500.css'
import '@fontsource/atkinson-hyperlegible-next/700.css'
import '@fontsource/atkinson-hyperlegible-next/800.css'
import '@fontsource/atkinson-hyperlegible-mono/400.css'
import '../design/tokens.css'
import '../design/base.css'
import { createApp } from 'vue'
import { ApiError, apiKey, createApi } from '../api'
import AppShell from './AppShell.vue'
import { router } from './router'
import { restoreTheme } from './theme'

// The server logs people in, and comes back to the page they were on.
const login = () => location.assign(`/auth/login?return=${encodeURIComponent(location.pathname)}`)

async function start() {
  restoreTheme()
  const api = createApi({ onLoggedOut: login })
  const { username } = await api.me()
  const logout = async () => location.assign(await api.logout())
  createApp(AppShell, { me: username, logout }).provide(apiKey, api).use(router).mount('#app')
}

start().catch((error: Error) => {
  // The browser is on its way to the login.
  if (error instanceof ApiError && error.status === 401) return
  console.error(error)
  const retry = document.createElement('a')
  retry.href = '/'
  retry.textContent = 'Try again'
  document.getElementById('app')?.replaceChildren(`ailink couldn't start: ${error.message}. `, retry)
})
