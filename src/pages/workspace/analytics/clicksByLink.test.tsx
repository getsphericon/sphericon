import { expect, test } from 'vitest'

import { handleSiteAnalyticsClicksByLink } from '../../../generated/site/msw.gen.ts'
import { BroadcastChannel } from '../../../generated/site/types.gen.ts'
import type { SiteAnalyticsClicksByLink } from '../../../generated/site/types.gen.ts'
import { Route as clicksByLinkRoute } from '../../../routes/workspaces/$workspaceId/analytics/clicks-by-link.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { ClicksByLinkPage } from './clicksByLink.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(clicksByLinkRoute, { workspaceId: '101' })
const mountFor = (range: string) => withSearch(base, { range })

const report: SiteAnalyticsClicksByLink = {
  eventsRetentionDays: 400,
  links: [
    {
      url: 'https://shop.test/pricing',
      clicks: 3,
      owners: [
        { kind: 'broadcast', id: testId(200), name: 'Spring sale', channel: 'email', clicks: 2 },
        { kind: 'automation', id: testId(100), name: 'Welcome series', clicks: 1 },
      ],
    },
  ],
}

test('lists each link with its clicks and the Broadcast or Automation that carried it, linked to its report', async () => {
  worker.use(handleSiteAnalyticsClicksByLink({ body: report }))

  const { screen } = await renderWithRouter(<ClicksByLinkPage />, mountFor('30d'))

  await expect.element(screen.getByText('https://shop.test/pricing')).toBeInTheDocument()
  await expectAccessible()
  await expect
    .element(screen.getByRole('link', { name: 'Welcome series' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(100)}/report`)
})

test.each(Object.values(BroadcastChannel))(
  'links a %s Broadcast to the report of its Channel',
  async (channel) => {
    const owner = {
      kind: 'broadcast',
      id: testId(200),
      name: 'Spring sale',
      channel,
      clicks: 2,
    } as const
    worker.use(
      handleSiteAnalyticsClicksByLink({
        body: {
          ...report,
          links: [{ url: 'https://shop.test/pricing', clicks: 2, owners: [owner] }],
        },
      }),
    )

    const { screen, router } = await renderWithRouter(<ClicksByLinkPage />, mountFor('30d'))

    const { href } = router.buildLocation({
      to: broadcastRoutes[channel].report,
      params: { workspaceId: '101', broadcastId: testId(200) },
    })
    await expect
      .element(screen.getByRole('link', { name: 'Spring sale' }))
      .toHaveAttribute('href', href)
  },
)

const channelNames: Record<BroadcastChannel, string> = {
  email: 'Email',
  telegram: 'Telegram',
  sms: 'SMS',
}

test.each(Object.values(BroadcastChannel))(
  'names the Channel of a %s Broadcast and none for an Automation, which spans Channels',
  async (channel) => {
    worker.use(
      handleSiteAnalyticsClicksByLink({
        body: {
          ...report,
          links: [
            {
              url: 'https://shop.test/pricing',
              clicks: 3,
              owners: [
                { kind: 'broadcast', id: testId(200), name: 'Spring sale', channel, clicks: 2 },
                { kind: 'automation', id: testId(100), name: 'Welcome series', clicks: 1 },
              ],
            },
          ],
        },
      }),
    )

    const { screen } = await renderWithRouter(<ClicksByLinkPage />, mountFor('30d'))

    await expect
      .element(screen.getByText(`Broadcast on ${channelNames[channel]}: 2`, { exact: true }))
      .toBeInTheDocument()
    await expect.element(screen.getByText('Automation: 1', { exact: true })).toBeInTheDocument()
  },
)

test('a window without clicks shows the empty state', async () => {
  worker.use(handleSiteAnalyticsClicksByLink({ body: { ...report, links: [] } }))
  const { screen } = await renderWithRouter(<ClicksByLinkPage />, mountFor('30d'))

  await expect.element(screen.getByText('No links were clicked in this window')).toBeInTheDocument()
})

test('says so when the Event retention is shorter than the window', async () => {
  worker.use(handleSiteAnalyticsClicksByLink({ body: { ...report, eventsRetentionDays: 30 } }))
  const { screen } = await renderWithRouter(<ClicksByLinkPage />, mountFor('90d'))

  await expect.element(screen.getByText(/only the last 30 days/)).toBeInTheDocument()
})

test('shows no retention note when the window fits the retention', async () => {
  worker.use(handleSiteAnalyticsClicksByLink({ body: { ...report, eventsRetentionDays: 30 } }))
  const { screen } = await renderWithRouter(<ClicksByLinkPage />, mountFor('30d'))

  await expect.element(screen.getByText('https://shop.test/pricing')).toBeInTheDocument()
  await expect.element(screen.getByText(/only the last/)).not.toBeInTheDocument()
})

test('shows no retention note when Events are kept forever', async () => {
  worker.use(handleSiteAnalyticsClicksByLink({ body: { ...report, eventsRetentionDays: 0 } }))
  const { screen } = await renderWithRouter(<ClicksByLinkPage />, mountFor('90d'))

  await expect.element(screen.getByText('https://shop.test/pricing')).toBeInTheDocument()
  await expect.element(screen.getByText(/only the last/)).not.toBeInTheDocument()
})
