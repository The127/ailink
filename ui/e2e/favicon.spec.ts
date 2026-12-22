import { expect, test } from '@playwright/test'
import { readFileSync } from 'node:fs'

test("the page names ailink's icon, and the documentation uses the same one", async ({ request }) => {
  const page = await (await request.get('/')).text()
  const href = page.match(/<link rel="icon"[^>]*href="([^"]+)"/)?.[1]
  expect(href).toBeDefined()

  const icon = await request.get(href!)

  expect(icon.headers()['content-type']).toContain('image/svg+xml')
  expect(await icon.text()).toBe(readFileSync('../docs/content/favicon.svg', 'utf8'))
})
