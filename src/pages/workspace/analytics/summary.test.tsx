import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  getSiteAnalyticsOverviewMockHandler,
  getSiteAnalyticsRevenueMockHandler,
} from '../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { getSiteAnalyticsResultUrl } from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { getSiteWorkspaceResultsListMockHandler } from '../../../generated/site-orval/site-workspace-results/site-workspace-results.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as summaryRoute } from '../../../routes/workspaces/$workspaceId/analytics/summary.tsx'
import { overview, row, withRevenue } from '../../../test/analyticsPayloads.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SummaryPage } from './summary.tsx'

const base = routeMount(summaryRoute, { workspaceId: '101' })
const november = withSearch(base, { from: '2026-11-01', to: '2026-11-30' })
const sentByEmail = { ...overview, channels: [row('email', { sent: 40 })] }

const named = (id: string, name: string) => ({
  id,
  name,
  matcher: { selection: { kind: 'customer' as const, action: name } },
  counting: null,
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
})

const figure = (count: number, rate: number) => ({ count, rate, counting: null })

const counts = (total: number, credited: number) => ({
  from: '2026-11-01',
  to: '2026-11-30',
  total,
  credited,
})

const answerFor = (resultId: string) => ({
  resultId,
  name: resultId === '1' ? 'Trial' : 'Demo',
  counting: null,
  visitorsDeletedUpTo: null,
  current: resultId === '1' ? counts(48, 12) : counts(9, 3),
  previous: counts(20, 5),
  series: [],
  channels: [
    {
      channel: 'email' as const,
      tracked: 40,
      previousTracked: 0,
      current: figure(12, 0.25),
      previous: figure(0, 0),
    },
  ],
})

beforeEach(() => {
  worker.use(
    getSiteWorkspaceResultsListMockHandler({ items: [] }),
    getSiteWorkspacesListMockHandler([workspacePayload({ permissions: [] })]),
    getSiteAnalyticsOverviewMockHandler(sentByEmail),
    getSiteAnalyticsRevenueMockHandler(
      withRevenue({ total: '250.00', credited: '100.00', orders: 5 }),
    ),
  )
})

test('the page opens on the first Result, and the picked one stays in the URL with the dates', async () => {
  const reads: string[] = []
  worker.use(
    getSiteWorkspaceResultsListMockHandler({ items: [named('1', 'Trial'), named('2', 'Demo')] }),
    http.get<{ workspaceId: string; resultId: string }>(
      getSiteAnalyticsResultUrl(':workspaceId', ':resultId'),
      ({ request, params }) => {
        reads.push(`${params.resultId}${new URL(request.url).search}`)
        return HttpResponse.json(answerFor(params.resultId))
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<SummaryPage />, november)

  await expect.element(screen.getByRole('combobox', { name: 'Result' })).toHaveValue('Trial')
  await expect.element(screen.getByText('25% of all')).toBeVisible()
  await expectAccessible()

  await screen.getByRole('combobox', { name: 'Result' }).click()
  await screen.getByRole('option', { name: 'Demo' }).click()

  await expect.element(screen.getByText('33.33% of all')).toBeVisible()
  expect(router.state.location.search).toEqual({
    from: '2026-11-01',
    to: '2026-11-30',
    result: '2',
  })
  expect(reads).toEqual(['1?from=2026-11-01&to=2026-11-30', '2?from=2026-11-01&to=2026-11-30'])
})

test('a count of a Result says that events of deleted visitors are missing', async () => {
  worker.use(
    getSiteWorkspaceResultsListMockHandler({ items: [named('1', 'Trial')] }),
    http.get(getSiteAnalyticsResultUrl(':workspaceId', ':resultId'), () =>
      HttpResponse.json({ ...answerFor('1'), visitorsDeletedUpTo: '2026-11-15T12:00:00Z' }),
    ),
  )

  const { screen } = await renderWithRouter(<SummaryPage />, november)

  await expect
    .element(screen.getByText(/the events of unidentified visitors are missing/))
    .toBeVisible()
})
