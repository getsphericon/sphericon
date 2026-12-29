import { expect, test } from 'vitest'
import { page } from 'vitest/browser'

import { getSiteAnalyticsRecentActivityMockHandler } from '../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/analytics/recent-activity.tsx'
import { Route as history } from '../../../routes/workspaces/$workspaceId/contacts_/$contactId/events.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { formatDay } from '../../../utils/datetime.ts'
import { RecentActivityPage } from './recentActivity.tsx'

const workspaceId = '101'
test('the selected day shows the Contact and links to their history', async () => {
  await page.viewport(390, 844)
  const contactId = testId(2)
  worker.use(
    getSiteAnalyticsRecentActivityMockHandler({
      day: '2026-01-02',
      items: [
        {
          contactId,
          contactLabel: 'shop-customer',
          action: 'Order Completed',
          occurredAt: '2026-01-02T11:30:00Z',
        },
      ],
    }),
  )
  const { screen, router } = await renderWithRouter(
    <RecentActivityPage />,
    routeMount(Route, { workspaceId }),
  )
  const day = screen.getByRole('button', { name: /^Report day/ })
  await expect.element(day).toHaveTextContent(`Report day${formatDay('2026-01-02', 'en')}`)
  await expectAccessible()
  await expect
    .element(screen.getByRole('link', { name: 'shop-customer' }))
    .toHaveAttribute('href', routeMount(history, { workspaceId, contactId }).initialPath)

  await day.click()
  await screen.getByRole('button', { name: '3 January 2026' }).click()
  await expect.poll(() => router.state.location.search).toEqual({ day: '2026-01-03' })
  await screen.getByRole('button', { name: 'Clear filter' }).click()
  await expect.poll(() => router.state.location.search).toEqual({})
})
