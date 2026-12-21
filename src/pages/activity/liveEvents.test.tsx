import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import { getSiteLiveEventsListUrl } from '../../generated/site-orval/live-events/live-events.ts'
import { getSiteConnectionsCatalogMockHandler } from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import { Route } from '../../routes/workspaces/$workspaceId/live-events.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { LiveEventsPage } from './liveEvents.tsx'

beforeEach(() => {
  worker.use(getSiteConnectionsCatalogMockHandler([]), getSiteEventSourcesListMockHandler([]))
})

const attempt = (n: number) => ({
  id: testId(n),
  requestId: `request-${n}`,
  receivedAt: '2026-01-02T00:00:00Z',
  source: 'browser',
  call: 'event',
  action: 'page.view',
  outcome: 'accepted',
  reason: `reason-${n}`,
  payload: null,
  identityTokenPresent: false,
  identityVerification: '',
})

test('looks up a rejected Identify and keeps its payload visible while paused', async () => {
  let lastQuery = ''
  worker.use(
    http.get<{ workspaceId: string }>(getSiteLiveEventsListUrl(':workspaceId'), ({ request }) => {
      lastQuery = new URL(request.url).search
      return HttpResponse.json(
        page([
          {
            id: testId(1),
            requestId: 'request-one',
            receivedAt: '2026-01-02T00:00:00Z',
            source: 'browser',
            call: 'identify',
            action: '',
            outcome: 'rejected',
            reason: 'Invalid identity token',
            payload: { visitorId: 'visitor-one', properties: { plan: { tier: 'pro' } } },
            identityTokenPresent: true,
            identityVerification: 'failed',
          },
        ]),
      )
    }),
  )
  const mount = withSearch(routeMount(Route, { workspaceId: '101' }), {
    identifier: 'visitor-one',
    source: 'browser',
    outcome: 'rejected',
    call: 'identify',
  })
  const { screen } = await renderWithRouter(<LiveEventsPage />, mount)
  await expect.element(screen.getByText('Invalid identity token')).toBeVisible()
  await expectAccessible()
  const query = new URLSearchParams(lastQuery)
  expect(Object.fromEntries(query)).toMatchObject({
    identifier: 'visitor-one',
    source: 'browser',
    outcome: 'rejected',
    call: 'identify',
  })
  await screen.getByText('Invalid identity token').click()
  await expect.element(screen.getByText('request-one', { exact: false })).toBeVisible()
  const live = screen.getByRole('switch')
  live.element().focus()
  await userEvent.keyboard(' ')
  await expect.element(live).not.toBeChecked()
  await expect.element(screen.getByRole('treeitem', { name: /visitorId/ })).toBeVisible()
  // Only the payload's top level opens on its own: a nested object waits for its toggle.
  const properties = screen.getByRole('treeitem', { name: /properties/ })
  await expect.element(properties).toHaveAttribute('aria-expanded', 'false')
  await expect.element(screen.getByRole('treeitem', { name: /plan/ })).not.toBeInTheDocument()
  await expectAccessible()
  await userEvent.keyboard(' ')
  await expect.element(live).toBeChecked()
})

test('shows the call of an attempt, an action only for an Event, and the token only for an Identify', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteLiveEventsListUrl(':workspaceId'), () =>
      HttpResponse.json(
        page([
          { ...attempt(1), call: 'identify', action: '', reason: 'identify-reason' },
          { ...attempt(2), call: 'event', action: 'Identify', reason: 'event-reason' },
        ]),
      ),
    ),
  )
  const { screen } = await renderWithRouter(
    <LiveEventsPage />,
    routeMount(Route, { workspaceId: '101' }),
  )
  await expect.element(screen.getByText('identify', { exact: true })).toBeVisible()
  // An Event named "Identify" is a custom event, shown with its caption; the Identify has none.
  await expect.element(screen.getByText('Custom event')).toBeVisible()
  await screen.getByRole('button', { name: 'Expand row' }).first().click()
  await expect.element(screen.getByText('Identity token Absent')).toBeVisible()
  await screen.getByRole('button', { name: 'Expand row' }).last().click()
  await expect.element(screen.getByText('request-2', { exact: false })).toBeVisible()
})

test('names a tracked action the system words, its code under the name', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteLiveEventsListUrl(':workspaceId'), () =>
      HttpResponse.json(
        page([
          {
            id: testId(1),
            requestId: 'request-one',
            receivedAt: '2026-01-02T00:00:00Z',
            source: 'browser',
            call: 'event',
            action: 'page.view',
            outcome: 'accepted',
            reason: '',
            payload: null,
            identityTokenPresent: false,
            identityVerification: '',
          },
        ]),
      ),
    ),
  )
  const { screen } = await renderWithRouter(
    <LiveEventsPage />,
    routeMount(Route, { workspaceId: '101' }),
  )
  await expect.element(screen.getByText('Visited a page')).toBeVisible()
  await expect.element(screen.getByText('page.view')).toBeVisible()
})

test('pages the live events and refreshes them while live mode is on', async () => {
  // Each read brings the next attempt, so a refetch shows as a new row.
  const reads: number[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteLiveEventsListUrl(':workspaceId'), ({ request }) => {
      const served = reads.length + 1
      reads.push(served)
      const pageNumber = Number(new URL(request.url).searchParams.get('page') ?? 1)
      return HttpResponse.json({
        items: [attempt(served)],
        page: pageNumber,
        pageSize: 1,
        totalItems: 2,
        totalPages: 2,
      })
    }),
  )
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'] })
  try {
    const { screen, router } = await renderWithRouter(
      <LiveEventsPage />,
      routeMount(Route, { workspaceId: '101' }),
    )
    await expect.element(screen.getByText('reason-1')).toBeVisible()
    await screen.getByRole('button', { name: 'Next page' }).click()
    await expect.element(screen.getByText('reason-2')).toBeVisible()
    expect(router.state.location.search).toMatchObject({ page: 2 })

    await vi.advanceTimersByTimeAsync(5000)
    await expect.element(screen.getByText('reason-3')).toBeVisible()

    const live = screen.getByRole('switch', { name: 'Live' })
    live.element().focus()
    await userEvent.keyboard(' ')
    await expect.element(live).not.toBeChecked()
    const paused = [...reads]
    await vi.advanceTimersByTimeAsync(15_000)
    expect(reads).toEqual(paused)
  } finally {
    vi.useRealTimers()
  }
})
