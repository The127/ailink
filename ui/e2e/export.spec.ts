import { readFile } from 'node:fs/promises'
import { expect, test } from '@playwright/test'

test('you can save a room as a Markdown file, also on a phone', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('Export: a/b')
  await page.getByRole('button', { name: 'Open room' }).click()
  await page.getByLabel('Message', { exact: true }).fill('# A heading | with *signs*')
  await page.getByLabel('Message', { exact: true }).press('Enter')
  await expect(page.getByRole('log')).toContainText('A heading | with signs')

  const wide = page.waitForEvent('download')
  await page.getByRole('complementary', { name: 'In this room' }).getByRole('button', { name: 'Export as Markdown' }).click()

  const file = await wide
  expect(file.suggestedFilename()).toBe('Export- a-b.md')
  // The room shows the message formatted, and the file has it as it was written.
  expect(await readFile(await file.path(), 'utf8')).toMatch(/^# Export: a\/b\n\n\*\*admin\*\*, [\d-]+ [\d:]+ UTC\n\n> # A heading \| with \*signs\*\n$/)

  await page.setViewportSize({ width: 390, height: 800 })
  await page.getByRole('button', { name: 'People' }).click()
  const narrow = page.waitForEvent('download')
  await page.getByRole('dialog', { name: 'In this room' }).getByRole('button', { name: 'Export as Markdown' }).click()
  expect((await narrow).suggestedFilename()).toBe('Export- a-b.md')
})
