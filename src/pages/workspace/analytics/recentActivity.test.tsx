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
  await expect.element(screen.getByLabelText('Report day')).toHaveTextContent('01/02/2026')
  await expectAccessible()
  await expect
    .element(screen.getByRole('link', { name: 'shop-customer' }))
    .toHaveAttribute('href', routeMount(history, { workspaceId, contactId }).initialPath)

  await screen.getByLabelText('Report day').click()
  await screen.getByRole('button', { name: '3 January 2026' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => router.state.location.search).toEqual({ day: '2026-01-03' })
  await screen.getByRole('button', { name: 'Clear filter' }).click()
  await expect.poll(() => router.state.location.search).toEqual({})
})

test('shows when no Contacts acted on the selected day', async () => {
  worker.use(getSiteAnalyticsRecentActivityMockHandler({ day: '2026-01-02', items: [] }))
  const { screen } = await renderWithRouter(
    <RecentActivityPage />,
    routeMount(Route, { workspaceId }),
  )
  await expect.element(screen.getByText('Contact', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Refresh' })).toBeVisible()
  await expect.element(screen.getByText('No contacts acted on this day')).toBeVisible()
})
