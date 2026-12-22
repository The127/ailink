import { expect, test, type Page } from '@playwright/test'

const accessToken = (page: Page) =>
  page.evaluate(() => {
    const key = Object.keys(sessionStorage).find((name) => name.startsWith('oidc.user:'))!
    return (JSON.parse(sessionStorage.getItem(key)!) as { access_token: string }).access_token
  })

async function write(page: Page, text: string) {
  await page.getByLabel('Message').fill(text)
  await page.getByLabel('Message').press('Enter')
  await expect(page.getByRole('log')).toContainText(text)
}

// Tokens issued within the same second are the same, byte for byte.
const nextSecond = () => new Promise((resolve) => setTimeout(resolve, 1100))

// Keyline's tokens last an hour. The test moves the browser's clock instead of
// waiting, and refuses the old token the way the server does once it ran out.
test('stay logged in past the lifetime of a token', async ({ page, context }) => {
  await page.clock.install()
  await page.goto('/')
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await expect(page.getByText('Signed in as admin')).toBeVisible()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('The token runs out')
  await page.getByRole('button', { name: 'Open room' }).click()
  await write(page, 'With the first token.')
  const room = page.url()

  // Shortly before the token runs out, the page renews it and stays.
  const first = await accessToken(page)
  let left = false
  page.on('request', (request) => request.isNavigationRequest() && (left = true))
  await nextSecond()
  await page.clock.fastForward('56:00')
  await expect.poll(() => accessToken(page)).not.toBe(first)
  await context.route('**/api/**', (route) =>
    route.request().headers().authorization === `Bearer ${first}` ? route.fulfill({ status: 401 }) : route.fallback(),
  )
  await write(page, 'With the second token.')

  // A token the server refuses is renewed, and the message is sent with the new one.
  const second = await accessToken(page)
  await nextSecond()
  await context.route('**/api/**', (route) =>
    route.request().headers().authorization === `Bearer ${second}` ? route.fulfill({ status: 401 }) : route.fallback(),
  )
  await write(page, 'After the second one was refused.')
  expect(await accessToken(page)).not.toBe(second)
  expect(left).toBe(false)

  // When Keyline refuses to renew, the login page is visited, and unsent text stays.
  let refusals = 0
  await context.route('**/oidc/*/token', (route) => {
    if (!route.request().postData()?.includes('grant_type=refresh_token')) return route.fallback()
    refusals++
    return route.fulfill({ status: 400, headers: { 'Access-Control-Allow-Origin': '*' }, json: { error: 'invalid_grant' } })
  })
  await page.getByLabel('Message').fill('Half a thought')
  await page.clock.fastForward('56:00')
  await expect.poll(() => left).toBe(true)
  await expect(page).toHaveURL(room)
  await expect(page.getByLabel('Message')).toHaveValue('Half a thought')
  expect(refusals).toBeGreaterThan(0)
  await context.unroute('**/oidc/*/token')

  // Signing out in one tab signs out the others, although their refresh tokens
  // would still work.
  const other = await context.newPage()
  await other.goto(room)
  await expect(other.getByText('Signed in as admin')).toBeVisible()
  await page.getByRole('button', { name: 'Sign out' }).click()
  await expect(page.getByLabel('Password')).toBeVisible()
  await expect(other.getByText("You're signed out.")).toBeVisible({ timeout: 15000 })
  await other.getByRole('link', { name: 'Log in' }).click()
  await expect(other.getByLabel('Password')).toBeVisible()
})
