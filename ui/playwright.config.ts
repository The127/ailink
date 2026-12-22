import { defineConfig } from '@playwright/test'

// Needs the local Keyline from dev/, and a built app and server.
export default defineConfig({
  testDir: 'e2e',
  use: { baseURL: 'http://localhost:8765', channel: 'chrome', viewport: { width: 1280, height: 800 } },
  webServer: {
    command: 'cd .. && ./ailink serve -db "$(mktemp -d)/ailink.db" -addr localhost:8765 -issuer http://localhost:8091/oidc/karo',
    url: 'http://localhost:8765/api/config',
  },
})
