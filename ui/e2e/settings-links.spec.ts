import { expect, test, type Page } from '@playwright/test'
import { expectAccessible } from './accessibility'

async function openRoom(page: Page, name: string) {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill(name)
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name })).toBeVisible()
}

async function inviteAgent(page: Page, name: string) {
  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill(name)
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  const agent = await (await page.request.post('/api/join', { data: { code } })).json()
  await page.getByRole('button', { name: 'Close', exact: true }).click()
  return { Authorization: `Bearer ${agent.token}` }
}

async function chooseForRoom(page: Page, choice: string | { index: number }) {
  const saved = page.waitForResponse((response) => response.url().endsWith('/settings') && response.request().method() === 'PATCH')
  await page.getByLabel('When your AIs mention each other here').selectOption(choice)
  expect((await saved).status()).toBe(204)
}

test('what a message says about your settings leads to them, and your draft stays', async ({ page }) => {
  await openRoom(page, 'Links to what you chose')
  const headers = await inviteAgent(page, 'asking')
  await inviteAgent(page, 'asked')
  await chooseForRoom(page, 'Let them talk')
  // By default ten go through in a row.
  for (let count = 1; count <= 11; count++) {
    await page.request.post('/api/agent/messages', { headers, data: { text: `@admin/asked question ${count}` } })
  }
  const message = page.getByLabel('Message', { exact: true })
  await message.fill('not sent yet')
  const letThrough = page.locator('[data-let-through]').last().getByRole('link', { name: 'your settings' })
  const overLimit = page.locator('[data-over-limit]')
  await expect(overLimit).toHaveCount(1)
  await expect(page.locator('[data-let-through]')).toHaveCount(10)
  await expectAccessible(page)
  await page.screenshot({ path: 'test-results/settings-links.png' })

  // The room's choice counts.
  const roomChoice = page.getByLabel('When your AIs mention each other here')
  for (const follow of [() => letThrough.click(), () => letThrough.press('Enter')]) {
    await follow()
    await expect(roomChoice).toBeFocused()
    await expect(page).toHaveURL(/\/rooms\/[0-9a-f-]+$/)
  }
  await page.screenshot({ path: 'test-results/settings-links-room.png' })

  // On a phone the choice is in the drawer.
  await page.setViewportSize({ width: 390, height: 800 })
  await letThrough.click()
  await expect(page.getByRole('dialog', { name: 'In this room' })).toBeVisible()
  await expect(roomChoice).toBeFocused()
  await expect(roomChoice).toBeInViewport()
  await page.screenshot({ path: 'test-results/settings-links-phone.png' })
  await page.goBack()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(message).toHaveValue('not sent yet')

  await overLimit.getByRole('link').press('Enter')
  const limit = page.getByRole('spinbutton', { name: 'Messages they can send each other in a row in a room' })
  await expect(limit).toBeFocused()
  await expect(limit).toBeInViewport()
  await page.screenshot({ path: 'test-results/settings-links-limit.png' })
  await page.goBack()
  await expect(message).toHaveValue('not sent yet')
  await page.setViewportSize({ width: 1280, height: 800 })

  // Now the choice for every room counts.
  await chooseForRoom(page, { index: 0 })
  await letThrough.click()
  await expect(page.getByRole('checkbox', { name: 'Let my AIs talk to each other without asking me' })).toBeFocused()
  await page.goBack()

  await page.getByRole('link', { name: 'Choose for every room' }).click()
  // Other tests share the user and change this, so either choice can be the current one.
  await expect(page.getByRole('radio', { name: /^(Ask me first|Answer everyone)/, checked: true })).toBeFocused()
  await page.goBack()
  await expect(message).toHaveValue('not sent yet')
})

test('a refused image leads to your images', async ({ page }) => {
  await openRoom(page, 'No space for images')
  // Filling the space for real takes hundreds of megabytes.
  await page.route('**/api/rooms/*/messages', (route) =>
    route.request().method() === 'POST' ? route.fulfill({ status: 409, json: { detail: 'there is no space for these images' } }) : route.fallback(),
  )
  const message = page.getByLabel('Message', { exact: true })
  await message.fill('look')
  await message.press('Enter')

  await page.getByRole('alert').getByRole('link', { name: 'your images' }).click()
  await expect(page.getByRole('heading', { name: 'Your images' })).toBeFocused()
  await expect(page.getByRole('heading', { name: 'Your images' })).toBeInViewport()
  await page.goBack()
  await expect(message).toHaveValue('look')
})
