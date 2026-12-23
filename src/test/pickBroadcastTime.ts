import { vi } from 'vitest'
import { page } from 'vitest/browser'

import type { Screen } from './renderWithProviders.tsx'

// Open the "At a time" choice with the calendar in the fixture month, leaving browser interaction
// timers running.
async function inFixtureMonth(screen: Screen, pick: () => Promise<void>) {
  await page.viewport(1280, 800)
  vi.setSystemTime(new Date('2030-05-01T12:00:00Z'))
  try {
    await screen.getByText('At a time').click()
    await pick()
  } finally {
    vi.useRealTimers()
  }
}

export async function pickBroadcastTime(screen: Screen, at: string) {
  await inFixtureMonth(screen, async () => {
    await screen.getByLabelText('Schedule for').click()
    const picker = screen.getByRole('dialog')
    const day = Number(at.slice(8, 10))
    await picker.getByRole('button', { name: `${day} May 2030` }).click()
    await picker.getByRole('spinbutton', { name: 'Hours' }).fill(at.slice(11, 13))
    await picker.getByRole('spinbutton', { name: 'Minutes' }).fill(at.slice(14, 16))
    await picker.getByRole('button', { name: 'Save' }).click()
  })
}

// The Local-time form of the Send row (ADR 0157): the form choice, a day of the fixture month and a
// time of day.
export async function pickBroadcastLocalTime(screen: Screen, date: string, time: string) {
  await inFixtureMonth(screen, async () => {
    await screen.getByLabelText("Local time in each recipient's zone").click()
    await screen.getByLabelText('Date', { exact: true }).click()
    const day = Number(date.slice(8, 10))
    await screen.getByRole('button', { name: `${day} May 2030` }).click()
    await screen.getByLabelText('Time of day').fill(time)
  })
}
