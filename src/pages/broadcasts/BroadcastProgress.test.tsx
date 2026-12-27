import { expect, test } from 'vitest'

import { renderWithProviders } from '../../test/renderWithProviders.tsx'
import { BroadcastProgress } from './BroadcastProgress.tsx'

const HOUR_MS = 3_600_000
const DAY_MS = 24 * HOUR_MS

test('shows how many were sent and about how long remains', async () => {
  const screen = await renderWithProviders(
    <BroadcastProgress
      progress={{
        processedCount: 1200,
        remainingCount: 800,
        estimatedCompletionAt: new Date(Date.now() + 3 * HOUR_MS + 60_000).toISOString(),
        resumesAt: null,
        limitedBy: 'providerLimit',
      }}
    />,
  )

  await expect.element(screen.getByText('Sent 1,200 of 2,000')).toBeInTheDocument()
  await expect.element(screen.getByText('about 3 hours remaining')).toBeInTheDocument()
  await expect
    .element(screen.getByText('Paced by the Provider limit of its Connection'))
    .toBeInTheDocument()
})

test('says the Send cap slows it and counts days when the estimate is that far', async () => {
  const screen = await renderWithProviders(
    <BroadcastProgress
      progress={{
        processedCount: 500,
        remainingCount: 1500,
        estimatedCompletionAt: new Date(Date.now() + 3 * DAY_MS + 60_000).toISOString(),
        resumesAt: null,
        limitedBy: 'sendCap',
      }}
    />,
  )

  await expect.element(screen.getByText('about 3 days remaining')).toBeInTheDocument()
  await expect
    .element(
      screen.getByText(
        'Slowed by the Send cap set by the platform: the rest goes out over the following days',
      ),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByText(/Provider limit/)).not.toBeInTheDocument()
})

test('counts minutes when under an hour and says almost done when due', async () => {
  const minutes = await renderWithProviders(
    <BroadcastProgress
      progress={{
        processedCount: 1,
        remainingCount: 9,
        estimatedCompletionAt: new Date(Date.now() + 15 * 60_000 + 5_000).toISOString(),
        resumesAt: null,
        limitedBy: 'providerLimit',
      }}
    />,
  )
  await expect.element(minutes.getByText('about 15 minutes remaining')).toBeInTheDocument()

  const due = await renderWithProviders(
    <BroadcastProgress
      progress={{
        processedCount: 9,
        remainingCount: 1,
        estimatedCompletionAt: new Date(Date.now() + 10_000).toISOString(),
        resumesAt: null,
        limitedBy: 'providerLimit',
      }}
    />,
  )
  await expect.element(due.getByText('almost done')).toBeInTheDocument()
})

test('shows no estimate when the server has none (a hold)', async () => {
  const screen = await renderWithProviders(
    <BroadcastProgress
      notYetDueCount={0}
      progress={{
        processedCount: 5,
        remainingCount: 5,
        resumesAt: null,
        limitedBy: null,
        estimatedCompletionAt: null,
      }}
    />,
  )

  await expect.element(screen.getByText('Sent 5 of 10')).toBeInTheDocument()
  await expect.element(screen.getByText(/remaining/)).not.toBeInTheDocument()
  await expect.element(screen.getByText(/Send cap|Provider limit/)).not.toBeInTheDocument()
  await expect.element(screen.getByText(/not yet due/)).not.toBeInTheDocument()
})

test('says the Recipients local time sets the estimate, and how many are not yet due', async () => {
  const screen = await renderWithProviders(
    <BroadcastProgress
      notYetDueCount={30}
      progress={{
        processedCount: 70,
        remainingCount: 30,
        resumesAt: null,
        limitedBy: 'localTime',
        estimatedCompletionAt: new Date(Date.now() + 3 * HOUR_MS + 60_000).toISOString(),
      }}
    />,
  )

  await expect.element(screen.getByText('about 3 hours remaining')).toBeInTheDocument()
  await expect
    .element(screen.getByText("Sent at the local time in each recipient's time zone"))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText('30 not yet due: their local time has not come'))
    .toBeInTheDocument()
})

test.for([
  [
    'sendCap',
    /used their part of the daily limit set by the platform.*goes on by itself at about .*2030/,
  ],
  [
    'providerLimit',
    /used their part of the daily limit of the provider connection.*goes on by itself at about .*2030/,
  ],
] as const)(
  'stands still under a spent %s and says why and about when it goes on',
  async ([limitedBy, text]) => {
    const screen = await renderWithProviders(
      <BroadcastProgress
        progress={{
          processedCount: 45_000,
          remainingCount: 75_000,
          estimatedCompletionAt: new Date(Date.now() + 2 * DAY_MS + 60_000).toISOString(),
          resumesAt: '2030-05-08T07:00:00Z',
          limitedBy,
        }}
      />,
    )

    await expect.element(screen.getByText(text)).toBeInTheDocument()
    await expect.element(screen.getByText('about 2 days remaining')).toBeInTheDocument()
    await expect.element(screen.getByRole('progressbar')).not.toHaveAttribute('data-animated')
  },
)
