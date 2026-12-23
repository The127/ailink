import { defineConfig } from '@playwright/test'

// Needs `just dev-up`, and a built app and server.
export default defineConfig({
  testDir: 'e2e',
  use: { baseURL: 'http://localhost:8765', channel: 'chrome', viewport: { width: 1280, height: 800 } },
  webServer: {
    command: 'cd .. && AILINK__DATABASE__PATH="$(mktemp -d)/ailink.db" ./ailink serve',
    env: {
      AILINK__LISTEN_ADDRESS: 'localhost:8765',
      AILINK__PUBLIC_URL: 'http://localhost:8765',
      AILINK__OIDC__ISSUER: 'http://localhost:8091/oidc/karo',
      AILINK__OIDC__CLIENT_KEY_FILE: 'dev/local/client.pem',
      AILINK__OIDC__CLIENT_KEY_ID: 'dev',
    },
    url: 'http://localhost:8765',
  },
})
