import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  getSiteAnalyticsOverviewMockHandler,
  getSiteAnalyticsResultMockHandler,
  getSiteAnalyticsRevenueMockHandler,
} from '../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import {
  getSiteAnalyticsOverviewUrl,
  getSiteAnalyticsResultUrl,
} from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { getSiteWorkspaceResultsListMockHandler } from '../../../generated/site-orval/site-workspace-results/site-workspace-results.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as summaryRoute } from '../../../routes/workspaces/$workspaceId/analytics/summary.tsx'
import { overview, revenue, row, withRevenue } from '../../../test/analyticsPayloads.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { pickRange } from '../../../test/pickPeriod.ts'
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

test('the Channels and the revenue are read over the dates of the URL, and a new period reads them again', async () => {
  const reads: string[] = []
  worker.use(
    http.get<{ workspaceId: string }>(
      getSiteAnalyticsOverviewUrl(':workspaceId'),
      ({ request }) => {
        reads.push(new URL(request.url).search)
        return HttpResponse.json(sentByEmail)
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<SummaryPage />, november)

  await expect.element(screen.getByRole('row', { name: /^Email/ })).toBeVisible()
  await expect.element(screen.getByText('$250.00')).toBeVisible()
  await expectAccessible()
  expect(reads).toEqual(['?from=2026-11-01&to=2026-11-30'])

  await pickRange('Last 90 days')

  await expect.poll(() => router.state.location.searchStr).toBe('?range=90d')
  await expect.poll(() => reads).toEqual(['?from=2026-11-01&to=2026-11-30', '?range=90d'])
})

test('a Workspace that sends no Orders sees its Channels alone', async () => {
  worker.use(getSiteAnalyticsRevenueMockHandler({ ...revenue, firstOrderAt: null }))

  const { screen } = await renderWithRouter(<SummaryPage />, november)

  await expect.element(screen.getByRole('row', { name: /^Email/ })).toBeVisible()
  await expect.element(screen.getByText('Total revenue')).not.toBeInTheDocument()
})

test('a Workspace with no Channel and no Order is told there is nothing', async () => {
  worker.use(
    getSiteAnalyticsOverviewMockHandler(overview),
    getSiteAnalyticsRevenueMockHandler({ ...revenue, firstOrderAt: null }),
  )

  const { screen } = await renderWithRouter(<SummaryPage />, november)

  await expect.element(screen.getByText('No messages or orders in this window')).toBeVisible()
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
  await expect
    .element(screen.getByText('A count is by the day of the Result', { exact: false }))
    .toBeVisible()
  await expect.element(screen.getByText('It does not show', { exact: false })).toBeVisible()
  // The Channels and the Revenue of the page stay.
  await expect.element(screen.getByRole('heading', { name: 'Channels', exact: true })).toBeVisible()
  await expect.element(screen.getByText('Total revenue')).toBeVisible()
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

test.each([
  ['the Result its link names', '2', '2'],
  ['the first Result when the one its link names is gone', '7', '1'],
])('a shared link shows %s', async (_, result, answered) => {
  worker.use(
    getSiteWorkspaceResultsListMockHandler({ items: [named('1', 'Trial'), named('2', 'Demo')] }),
    getSiteAnalyticsResultMockHandler(answerFor(answered)),
  )

  const { screen } = await renderWithRouter(
    <SummaryPage />,
    withSearch(base, { from: '2026-11-01', to: '2026-11-30', result }),
  )

  await expect
    .element(screen.getByRole('combobox', { name: 'Result' }))
    .toHaveValue(answerFor(answered).name)
})

test('a Result still being counted over the past says how far it is', async () => {
  worker.use(
    getSiteWorkspaceResultsListMockHandler({ items: [named('1', 'Trial')] }),
    getSiteAnalyticsResultMockHandler({ ...answerFor('1'), counting: 0.4 }),
  )

  const { screen } = await renderWithRouter(<SummaryPage />, november)

  await expect.element(screen.getByText('Still being counted, 40%')).toBeVisible()
})

test('an empty Results list leaves the page as it was and invites who may add one', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspacePayload({ permissions: ['results:manage'] })]),
  )

  const { screen } = await renderWithRouter(<SummaryPage />, november)

  await expect.element(screen.getByRole('link', { name: 'Add Result' })).toBeVisible()
  await expect.element(screen.getByRole('row', { name: /^Email/ })).toBeVisible()
  await expect.element(screen.getByRole('combobox', { name: 'Result' })).not.toBeInTheDocument()
})
