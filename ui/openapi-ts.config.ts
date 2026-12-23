import { defineConfig } from '@hey-api/openapi-ts'

// `just generate-client` writes the input.
export default defineConfig({
  input: '../bin/openapi.json',
  output: 'src/api/generated',
  plugins: [
    '@hey-api/typescript',
    { name: '@hey-api/client-fetch', throwOnError: true },
    // Every call names its client, because the generated default one sends no token.
    { name: '@hey-api/sdk', client: false, responseStyle: 'data' },
  ],
})
