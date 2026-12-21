import { expect, test } from 'vitest'

import { getSiteAnalyticsSubscribedPeopleMockHandler } from '../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route as subscribedPeopleRoute } from '../../../routes/workspaces/$workspaceId/analytics/subscribed-people.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SubscribedPeoplePage } from './subscribedPeople.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(subscribedPeopleRoute, { workspaceId: '101' })
const mount = withSearch(base, { range: '7d' })

const quiet = [{ date: '2026-03-08', subscribed: 0, unsubscribed: 0, net: 0 }]

const report = {
  channels: [
    {
      channel: 'email' as const,
      current: 1234,
      series: [
        { date: '2026-03-08', subscribed: 5, unsubscribed: 2, net: 3 },
        { date: '2026-03-09', subscribed: 0, unsubscribed: 4, net: -4 },
      ],
    },
    {
      channel: 'telegram' as const,
      current: 56,
      series: [{ date: '2026-03-09', subscribed: 7, unsubscribed: 0, net: 7 }],
    },
    { channel: 'sms' as const, current: 89, series: quiet },
  ],
}

test('renders a section per Channel, each with its current number and its flow', async () => {
  worker.use(getSiteAnalyticsSubscribedPeopleMockHandler(report))
  const { screen } = await renderWithRouter(<SubscribedPeoplePage />, mount)

  const email = screen.getByRole('region', { name: 'Email' })
  const telegram = screen.getByRole('region', { name: 'Telegram' })
  const sms = screen.getByRole('region', { name: 'SMS' })
  await expect.element(email.getByText('1,234')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(email.getByText('+3')).toBeInTheDocument()
  await expect.element(email.getByText('-4')).toBeInTheDocument()
  await expect.element(telegram.getByText('56', { exact: true })).toBeInTheDocument()
  await expect.element(telegram.getByText('+7')).toBeInTheDocument()
  await expect.element(sms.getByText('89', { exact: true })).toBeInTheDocument()
  await expect
    .element(sms.getByText('Nobody subscribed or unsubscribed in this window'))
    .toBeInTheDocument()
})

test('a window without subscription changes shows the empty state, the current number stays', async () => {
  worker.use(
    getSiteAnalyticsSubscribedPeopleMockHandler({
      channels: [
        { channel: 'email', current: 7, series: quiet },
        { channel: 'telegram', current: 0, series: quiet },
        { channel: 'sms', current: 0, series: quiet },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<SubscribedPeoplePage />, mount)

  const email = screen.getByRole('region', { name: 'Email' })
  await expect
    .element(email.getByText('Nobody subscribed or unsubscribed in this window'))
    .toBeInTheDocument()
  await expect.element(email.getByText('7', { exact: true })).toBeInTheDocument()
})
