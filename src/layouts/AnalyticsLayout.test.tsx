import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { getSiteAnalyticsEventsMockHandler } from '../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { EventsReportPage } from '../pages/workspace/analytics/eventsReport.tsx'
import { Route as eventsRoute } from '../routes/workspaces/$workspaceId/analytics/events.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { pickRange } from '../test/pickPeriod.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { AnalyticsLayout } from './AnalyticsLayout.tsx'

// The layout is mounted on a report other than the one the section opens on (the email report), where a
// navigation to the section itself would land through its redirect, in a period not the default.
async function renderReport(search: Record<string, string> = { range: '30d' }) {
  worker.use(getSiteAnalyticsEventsMockHandler({ actions: [] }))
  return renderWithRouter(
    <>
      <AnalyticsLayout />
      <EventsReportPage />
    </>,
    withSearch(routeMount(eventsRoute, { workspaceId: '1' }), search),
  )
}

test('choosing a period keeps the report and puts the period in the URL', async () => {
  const { screen, router } = await renderReport()

  await expect.element(screen.getByRole('heading', { level: 1, name: 'Events' })).toBeVisible()
  await expectAccessible()

  await pickRange('Last 90 days')

  await expect.poll(() => router.state.location.search).toEqual({ range: '90d' })
  expect(router.state.location.pathname).toBe('/workspaces/1/analytics/events')
  router.history.back()
  await expect.poll(() => router.state.location.search).toEqual({ range: '30d' })
  expect(router.state.location.pathname).toBe('/workspaces/1/analytics/events')
})

test('choosing the default period leaves it out of the URL', async () => {
  const { router } = await renderReport()

  await pickRange('Last 7 days')

  await expect.poll(() => router.state.location.searchStr).toBe('')
  expect(router.state.location.pathname).toBe('/workspaces/1/analytics/events')
})

test('dates picked by hand are the period, and one date alone changes nothing', async () => {
  await page.viewport(1280, 900)
  const { screen, router } = await renderReport({ from: '2026-03-02', to: '2026-03-04' })
  const period = screen.getByRole('button', { name: 'Period' })
  await expect.element(period).toHaveTextContent('03/02/2026 – 03/04/2026')

  await period.click()
  await screen.getByRole('button', { name: '9 March 2026' }).click()
  await userEvent.keyboard('{Escape}')
  await expect.element(period).toHaveTextContent('03/02/2026 – 03/04/2026')

  await period.click()
  await screen.getByRole('button', { name: '20 March 2026' }).click()
  await screen.getByRole('button', { name: '10 March 2026' }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ from: '2026-03-10', to: '2026-03-20' })
})

test('a narrow screen, whose picker is a drawer, offers no dates further than a year from the first', async () => {
  const { screen, router } = await renderReport({ from: '2026-03-02', to: '2026-03-04' })

  await screen.getByRole('button', { name: 'Period' }).click()
  await screen.getByRole('button', { name: '10 March 2026' }).click()
  await screen.getByRole('button', { name: 'March 2026', exact: true }).click()
  await screen.getByRole('button', { name: '2026', exact: true }).click()
  await screen.getByRole('button', { name: '2025', exact: true }).click()

  await expect.element(screen.getByRole('button', { name: 'Feb', exact: true })).toBeDisabled()
  await screen.getByRole('button', { name: 'Mar', exact: true }).click()
  await expect.element(screen.getByRole('button', { name: '9 March 2025' })).toBeDisabled()
  await screen.getByRole('button', { name: '10 March 2025' }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ from: '2025-03-10', to: '2026-03-10' })
})
