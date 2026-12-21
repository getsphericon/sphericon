import { expect, test } from 'vitest'

import { getSiteAnalyticsNewPeopleMockHandler } from '../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route as newPeopleRoute } from '../../../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { NewPeoplePage } from './newPeople.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(newPeopleRoute, { workspaceId: '101' })
const mount = withSearch(base, { range: '30d' })

// The total counts sign-ups: the CSV import's Contact is in the series only.
const report = {
  total: 8,
  timeseries: [
    { date: '2026-03-07', manual: 3, api: 2, tracker: 2, eventSource: 1, dataSource: 3, import: 1 },
    { date: '2026-03-08', manual: 0, api: 0, tracker: 0, eventSource: 0, dataSource: 0, import: 0 },
  ],
}

test('shows how many people joined in the window and the legend of the sources', async () => {
  worker.use(getSiteAnalyticsNewPeopleMockHandler(report))

  const { screen } = await renderWithRouter(<NewPeoplePage />, mount)

  await expect.element(screen.getByText('8', { exact: true })).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Manual')).toBeInTheDocument()
  await expect.element(screen.getByText('Tracker')).toBeInTheDocument()
  await expect.element(screen.getByText('Event source')).toBeInTheDocument()
  await expect.element(screen.getByText('Data source', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('CSV import')).toBeInTheDocument()
})

test('a window without new people shows the empty state instead of the chart', async () => {
  worker.use(getSiteAnalyticsNewPeopleMockHandler({ total: 0, timeseries: [] }))
  const { screen } = await renderWithRouter(<NewPeoplePage />, mount)

  await expect.element(screen.getByText('No new people in this window')).toBeInTheDocument()
})

test('a window whose only new people were imported shows the chart, not the empty state', async () => {
  worker.use(
    getSiteAnalyticsNewPeopleMockHandler({
      total: 0,
      timeseries: [
        {
          date: '2026-03-07',
          manual: 0,
          api: 0,
          tracker: 0,
          eventSource: 0,
          dataSource: 0,
          import: 4,
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<NewPeoplePage />, mount)

  await expect.element(screen.getByText('CSV import')).toBeInTheDocument()
  await expect.element(screen.getByText('No new people in this window')).not.toBeInTheDocument()
})
