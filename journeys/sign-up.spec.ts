import { faker } from '@faker-js/faker'
import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'

import { mailedLink } from './mail.ts'

// The Workspace's page is open: its content, under the menu that names the Workspace. The name is read in that menu,
// since the person's own address, in the account menu, holds the same domain.
async function expectWorkspace(page: Page, name: string) {
  await expect(page.getByRole('heading', { name: 'Overview' })).toBeVisible()
  const menu = page.getByRole('button', { name: /^Workspace/ })
  await expect(menu.getByText(name, { exact: true })).toBeVisible()
}

// A founder signs up, confirms the address from the mail, names the Organization, answers the survey
// and reaches the first Workspace, which is still theirs after a fresh sign-in (ADR 0411).
test('a founder signs up and reaches their first workspace', async ({ page, request, browser }) => {
  // A sign-up refuses a domain that accepts no mail, as the host's resolver reads it (ADR 0117). Any name
  // under localhost has an address there, which stands in for a mail exchanger.
  // The first Workspace is named by it.
  const domain = `founder-${faker.string.alphanumeric({ length: 8, casing: 'lower' })}.localhost`
  const email = `ada@${domain}`
  const password = faker.internet.password({ length: 20 })

  await test.step('sign up', async () => {
    await page.goto('/sign-up')
    await page.getByLabel('Name').fill('Ada Founder')
    await page.getByLabel('Email').fill(email)
    await page.getByRole('textbox', { name: 'Password', exact: true }).fill(password)
    await page.getByRole('textbox', { name: 'Confirm password' }).fill(password)
    await page.getByRole('button', { name: 'Sign up' }).click()
    await expect(page.getByRole('heading', { name: 'Check your email' })).toBeVisible()
  })

  await test.step('confirm the address from the mail', async () => {
    await page.goto(await mailedLink(request, email, '/verify-email'))
  })

  await test.step('name the organization', async () => {
    await expect(page.getByRole('heading', { name: 'Name your organization' })).toBeVisible()
    await page.getByLabel('Organization name').fill('Journey Labs')
    await page.getByRole('button', { name: 'Continue' }).click()
  })

  await test.step('answer the survey', async () => {
    await page.getByRole('radio', { name: 'Founder or business owner' }).click()
    await page.getByRole('button', { name: 'Next' }).click()
    await page.getByRole('radio', { name: 'Just me' }).click()
    await page.getByRole('button', { name: 'Next' }).click()
    await page.getByRole('radio', { name: 'Send campaigns' }).click()
    await page.getByRole('button', { name: 'Next' }).click()
    await page.getByRole('button', { name: 'Finish' }).click()
  })

  await test.step('reach the first workspace', async () => {
    await expect(page).toHaveURL(/\/workspaces\/\d+/)
    await expectWorkspace(page, domain)
  })

  await test.step('sign in again in another browser', async () => {
    const context = await browser.newContext()
    const again = await context.newPage()
    await again.goto('/sign-in')
    await again.getByLabel('Email').fill(email)
    await again.getByRole('textbox', { name: 'Password' }).fill(password)
    await again.getByRole('textbox', { name: 'Password' }).press('Enter')
    await expect(again).toHaveURL(new URL(page.url()).pathname)
    await expectWorkspace(again, domain)
    await context.close()
  })
})
