import { expect, test } from 'vitest'

import { handleSiteAnalyticsEvents } from '../generated/site/msw.gen.ts'
import { EventsReportPage } from '../pages/workspace/analytics/eventsReport.tsx'
import { Route as eventsRoute } from '../routes/workspaces/$workspaceId/analytics/events.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { AnalyticsLayout } from './AnalyticsLayout.tsx'

// The layout is mounted on a report other than the section's first (Email metrics), where a
// navigation to the section itself would land through its redirect.
const mount = (range: string) =>
  withSearch(routeMount(eventsRoute, { workspaceId: 'AcmeWs01' }), { range })

test('choosing a window keeps the report and puts the window in the URL', async () => {
  worker.use(handleSiteAnalyticsEvents({ body: { actions: [] } }))
  const { screen, router } = await renderWithRouter(
    <>
      <AnalyticsLayout />
      <EventsReportPage />
    </>,
    mount('30d'),
  )

  await expect.element(screen.getByRole('heading', { level: 1, name: 'Events' })).toBeVisible()
  await expectAccessible()

  await screen.getByText('Last 90 days').click()

  await expect.poll(() => router.state.location.search).toEqual({ range: '90d' })
  expect(router.state.location.pathname).toBe('/workspaces/AcmeWs01/analytics/events')
  router.history.back()
  await expect.poll(() => router.state.location.search).toEqual({ range: '30d' })
  expect(router.state.location.pathname).toBe('/workspaces/AcmeWs01/analytics/events')
})

test('choosing the default window leaves it out of the URL', async () => {
  worker.use(handleSiteAnalyticsEvents({ body: { actions: [] } }))
  const { screen, router } = await renderWithRouter(
    <>
      <AnalyticsLayout />
      <EventsReportPage />
    </>,
    mount('30d'),
  )

  await screen.getByText('Last 7 days').click()

  await expect.poll(() => router.state.location.searchStr).toBe('')
  expect(router.state.location.pathname).toBe('/workspaces/AcmeWs01/analytics/events')
})
