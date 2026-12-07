import { expect, test } from 'vitest'

import { handleSiteAnalyticsEvents } from '../../../generated/site/msw.gen.ts'
import { Route as activityRoute } from '../../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as eventsRoute } from '../../../routes/workspaces/$workspaceId/analytics/events.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { EventsReportPage } from './eventsReport.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(eventsRoute, { workspaceId: '101' })
const mount = withSearch(base, { range: '7d' })
const feedPath = routeMount(activityRoute, { workspaceId: '101' }).initialPath

test('lists each action with its counts and last occurrence', async () => {
  worker.use(
    handleSiteAnalyticsEvents({
      body: {
        actions: [
          { action: 'purchase', count: 12, contacts: 7, lastAt: '2026-01-02T03:04:00Z' },
          { action: 'email.opened', count: 3, contacts: 2, lastAt: '2026-01-01T00:00:00Z' },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<EventsReportPage />, mount)

  await expect.element(screen.getByText('purchase')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Opened an email')).toBeInTheDocument()
  await expect.element(screen.getByText('12', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('7', { exact: true })).toBeInTheDocument()
})

test('an action opens the Activity feed filtered by it', async () => {
  worker.use(
    handleSiteAnalyticsEvents({
      body: {
        actions: [{ action: 'purchase', count: 12, contacts: 7, lastAt: '2026-01-02T03:04:00Z' }],
      },
    }),
  )

  const { screen } = await renderWithRouter(<EventsReportPage />, mount)

  await expect
    .element(screen.getByRole('link', { name: 'purchase' }))
    .toHaveAttribute('href', `${feedPath}?action=purchase`)
})

test("a System event shows its action under its words, a customer's action is its action", async () => {
  worker.use(
    handleSiteAnalyticsEvents({
      body: {
        actions: [
          { action: 'purchase', count: 12, contacts: 7, lastAt: '2026-01-02T03:04:00Z' },
          { action: 'email.opened', count: 3, contacts: 2, lastAt: '2026-01-01T00:00:00Z' },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<EventsReportPage />, mount)

  await expect.element(screen.getByText('email.opened')).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Opened an email' }))
    .toHaveAttribute('href', `${feedPath}?action=email.opened`)
  await expect.element(screen.getByRole('link', { name: 'purchase' })).toBeInTheDocument()
})

test('shows an empty state when the window holds no events', async () => {
  worker.use(handleSiteAnalyticsEvents({ body: { actions: [] } }))

  const { screen } = await renderWithRouter(<EventsReportPage />, mount)

  await expect.element(screen.getByText('No events in this window')).toBeInTheDocument()
})
