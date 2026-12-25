import { expect, test, type Page } from '@playwright/test'

async function logIn(page: Page, address: string) {
  await page.goto(address)
  // Any other address leads right to the login.
  if (address === '/') await page.getByRole('button', { name: 'Log in' }).click()
  // Another page of the browser may be logged in at the provider already.
  const username = page.getByLabel('Username')
  await expect(username.or(page.getByText('Signed in as admin'))).toBeAttached()
  if (!(await username.isVisible())) return
  await username.fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
}

async function openRoom(page: Page, name: string) {
  await logIn(page, '/')
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill(name)
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name })).toBeVisible()
}

async function write(page: Page, text: string) {
  await page.getByLabel('Message', { exact: true }).fill(text)
  await page.getByLabel('Message', { exact: true }).press('Enter')
  await expect(page.getByRole('log')).toContainText(text)
}

test('you can delete a message with the keyboard, and other open pages drop it', async ({ page, context }) => {
  await openRoom(page, 'A password in the room')
  await write(page, 'The password is hunter2.')
  await write(page, 'Never mind.')
  const otherPage = await context.newPage()
  await logIn(otherPage, page.url())
  await expect(otherPage.getByRole('log')).toContainText('hunter2')

  // The button shows on the message under the mouse, and when it has the focus.
  const message = page.getByRole('article').filter({ hasText: 'hunter2' })
  const button = message.getByRole('button', { name: 'Delete this message by admin' })
  await page.mouse.move(0, 0)
  await expect(button).toHaveCSS('opacity', '0')
  await message.hover()
  await expect(button).toHaveCSS('opacity', '1')
  await page.screenshot({ path: 'test-results/delete-hover.png' })
  await page.mouse.move(0, 0)
  await page.getByRole('button', { name: 'Close room' }).focus()
  while (!(await button.evaluate((element) => element === document.activeElement))) await page.keyboard.press('Tab')
  await expect(button).toHaveCSS('opacity', '1')

  // Enter asks first, with the focus on what changes nothing.
  await page.keyboard.press('Enter')
  const dialog = page.getByRole('dialog', { name: 'Delete this message?' })
  await expect(dialog).toContainText('The password is hunter2.')
  await expect(dialog.getByRole('button', { name: 'Cancel' })).toBeFocused()
  for (const colorScheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme })
    await page.screenshot({ path: `test-results/delete-dialog-${colorScheme}.png` })
  }
  await page.keyboard.press('Escape')
  await expect(dialog).toBeHidden()
  await expect(message).toBeVisible()

  // A failure keeps the dialog open and says why.
  await message.hover()
  await button.click()
  await page.route('**/messages/*', (route) => route.fulfill({ status: 500, body: 'the server failed, see its log' }))
  await dialog.getByRole('button', { name: 'Delete' }).click()
  await expect(dialog.getByRole('alert')).toHaveText('Deleting failed: the server failed, see its log')
  await page.screenshot({ path: 'test-results/delete-failed.png' })
  await page.unroute('**/messages/*')

  await page.keyboard.press('Enter')
  await expect(dialog).toBeHidden()
  for (const open of [page, otherPage]) {
    await expect(open.getByRole('log')).not.toContainText('hunter2')
    await expect(open.getByRole('article').first()).toContainText('This message was deleted.')
    await expect(open.getByRole('article')).toHaveCount(2)
  }
  await expect(page).not.toHaveURL(/dialog=/)
  await otherPage.screenshot({ path: 'test-results/deleted.png' })
  await page.reload()
  await expect(page.getByRole('log')).toContainText('Never mind.')
  await expect(page.getByRole('log')).not.toContainText('hunter2')
})

test.describe('on a phone', () => {
  test.use({ viewport: { width: 390, height: 800 }, hasTouch: true, isMobile: true })

  test('the delete button shows without a mouse', async ({ page }) => {
    await openRoom(page, 'A password from a phone')
    await write(page, 'The password is hunter2.')

    const button = page.getByRole('article').getByRole('button', { name: 'Delete this message by admin' })
    await expect(button).toHaveCSS('opacity', '1')
    expect((await button.boundingBox())!.height).toBeGreaterThanOrEqual(24)
    await page.screenshot({ path: 'test-results/delete-phone.png' })
    await button.tap()
    await page.screenshot({ path: 'test-results/delete-phone-dialog.png' })
    await page.getByRole('dialog').getByRole('button', { name: 'Delete' }).tap()

    await expect(page.getByRole('article')).toContainText('This message was deleted.')
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390)
    await page.screenshot({ path: 'test-results/delete-phone-done.png' })
  })
})

test('you can delete a room after typing its name, and other open pages lose it', async ({ page, context }) => {
  await openRoom(page, 'A room to delete')
  await write(page, 'Nobody should keep this.')
  const address = page.url()
  const otherPage = await context.newPage()
  await logIn(otherPage, address)
  await expect(otherPage.getByRole('log')).toContainText('Nobody should keep this.')

  await page.getByRole('button', { name: 'Delete room' }).click()
  const dialog = page.getByRole('dialog', { name: 'Delete this room?' })
  const name = dialog.getByLabel('To delete the room, type its name')
  await expect(name).toBeFocused()
  await name.fill('another room')
  await name.press('Enter')
  await expect(dialog.getByRole('alert')).toContainText('nothing was deleted')
  for (const colorScheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme })
    await page.screenshot({ path: `test-results/delete-room-${colorScheme}.png` })
  }
  await page.setViewportSize({ width: 390, height: 800 })
  await page.screenshot({ path: 'test-results/delete-room-narrow.png' })
  await page.setViewportSize({ width: 1280, height: 800 })
  // The wide page has a dialog of its own, which starts empty.
  await expect(name).toHaveValue('')

  await name.fill('a room to delete')
  await name.press('Enter')
  await expect(dialog).toHaveCount(0)
  await expect(page).toHaveURL('/')
  await expect(page.getByRole('link', { name: 'A room to delete' })).toHaveCount(0)
  await expect(otherPage.getByText("There's no such room.")).toBeVisible({ timeout: 10_000 })
})
