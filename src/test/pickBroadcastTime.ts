import { vi } from 'vitest'
import { page } from 'vitest/browser'

import type { Screen } from './renderWithProviders.tsx'

// Start the calendar in the fixture month while leaving browser interaction timers running.
export async function pickBroadcastTime(screen: Screen, at: string) {
  await page.viewport(1280, 800)
  vi.setSystemTime(new Date('2030-05-01T12:00:00Z'))
  try {
    await screen.getByText('At a time').click()
    await screen.getByLabelText('Schedule for').click()
    const picker = screen.getByRole('dialog')
    const day = Number(at.slice(8, 10))
    await picker.getByRole('button', { name: `${day} May 2030` }).click()
    await picker.getByRole('spinbutton', { name: 'Hours' }).fill(at.slice(11, 13))
    await picker.getByRole('spinbutton', { name: 'Minutes' }).fill(at.slice(14, 16))
    await picker.getByRole('button', { name: 'Save' }).click()
  } finally {
    vi.useRealTimers()
  }
}
