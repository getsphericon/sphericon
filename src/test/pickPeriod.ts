import { page } from 'vitest/browser'

// pickRange picks a range that ends today, one of the presets of a report's period.
export async function pickRange(name: 'Last 7 days' | 'Last 30 days' | 'Last 90 days') {
  await page.getByRole('button', { name: 'Period' }).click()
  await page.getByRole('button', { name, exact: true }).click()
  // On a narrow screen, the one a test starts at, the picker is a drawer, which applies the pick on Save.
  await page.getByRole('button', { name: 'Save' }).click()
}
