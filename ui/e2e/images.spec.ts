import { expect, test, type Page } from '@playwright/test'
import { expectAccessible } from './accessibility'

const picture = {
  name: 'dialog.png',
  mimeType: 'image/png',
  buffer: Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==', 'base64'),
}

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

const isLoaded = (image: HTMLElement) => (image as HTMLImageElement).naturalWidth > 0

for (const [device, viewport] of [
  ['a wide screen', { width: 1280, height: 800 }],
  ['a phone', { width: 390, height: 800 }],
] as const) {
  test.describe(`on ${device}`, () => {
    test.use({ viewport })

    test('you can send an image, open it and delete it', async ({ page }) => {
      await openRoom(page, `An error dialog on ${device}`)
      await page.locator('input[type="file"]').setInputFiles(picture)
      await page.getByLabel('Describe image 1').fill('The error dialog')
      await expectAccessible(page)
      await page.getByLabel('Message', { exact: true }).fill('Look at this')
      await page.getByRole('button', { name: 'Send' }).click()

      const image = page.getByRole('log').getByRole('img', { name: 'The error dialog' })
      await expect(image).toBeVisible()
      expect(await image.evaluate(isLoaded)).toBe(true)
      await expect(page.getByLabel('Describe image 1')).toBeHidden()
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(viewport.width)
      await expectAccessible(page)
      await page.screenshot({ path: `test-results/image-${viewport.width}.png` })

      const opened = page.waitForEvent('popup')
      await image.click()
      await expect((await opened).locator('img')).toBeVisible()

      await page.getByRole('article').hover()
      await page.getByRole('button', { name: 'Delete this message by admin' }).click()
      await page.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()
      await expect(page.getByRole('article')).toContainText('This message was deleted.')
      await expect(image).toBeHidden()
    })
  })
}
