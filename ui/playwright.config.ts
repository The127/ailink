import { defineConfig } from '@playwright/test'

// Needs the local Keyline from dev/, and a built app and server.
export default defineConfig({
  testDir: 'e2e',
  use: { baseURL: 'http://localhost:8765', channel: 'chrome', viewport: { width: 1280, height: 800 } },
  webServer: {
    command: 'cd .. && AILINK__DATABASE__PATH="$(mktemp -d)/ailink.db" ./ailink serve',
    env: { AILINK__LISTEN_ADDRESS: 'localhost:8765', AILINK__OIDC__ISSUER: 'http://localhost:8091/oidc/karo' },
    url: 'http://localhost:8765/api/config',
  },
})
