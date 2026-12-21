import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'

import type { SiteEventResource } from '../../generated/site-orval/models.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteEventsListUrl } from '../../generated/site-orval/site-events/site-events.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ActivityPage } from './page.tsx'

const WORKSPACE_ID = '101'
const mount = routeMount(activityRoute, { workspaceId: WORKSPACE_ID })

const event = (n: number, over: Partial<SiteEventResource> = {}): SiteEventResource => ({
  id: testId(n),
  subjectId: `anon:${n}`,
  email: null,
  contactId: null,
  emailSubject: null,
  tag: null,
  customField: null,
  automation: null,
  topic: null,
  broadcast: null,
  action: 'page_view',
  properties: {},
  occurredAt: '2026-01-02T00:00:00Z',
  createdAt: '2026-01-02T00:00:00Z',
  ...over,
})

interface Query {
  page: string | null
  action: string | null
}

function serveEvents(queries: Query[], totalItems = 1) {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['email.opened', 'purchase'])),
    http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), ({ request }) => {
      const params = new URL(request.url).searchParams
      queries.push({ page: params.get('page'), action: params.get('action') })
      return HttpResponse.json({
        items: [event(1)],
        page: Number(params.get('page') ?? 1),
        pageSize: 25,
        totalItems,
        totalPages: Math.ceil(totalItems / 25),
      })
    }),
  )
}

test('an event without an email shows its subject id', async () => {
  serveEvents([])
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('anon:1')).toBeInTheDocument()
  await expectAccessible()
})

test('picking a System event by its name puts its action in the URL, on the first page, in the same window', async () => {
  serveEvents([], 60)
  const { screen, router } = await renderWithRouter(
    <ActivityPage />,
    withSearch(mount, { range: '30d', page: '2' }),
  )

  await screen.getByRole('button', { name: 'Action', exact: true }).click()
  await screen.getByRole('radio', { name: 'Opened an email' }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ range: '30d', action: 'email.opened' })
  expect(router.state.location.pathname).toBe(mount.initialPath)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
})

test('history offers a System event before it occurs', async () => {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions([])),
    getSiteEventsListMockHandler({
      items: [],
      page: 1,
      pageSize: 25,
      totalItems: 0,
      totalPages: 0,
    }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await screen.getByRole('button', { name: 'Action', exact: true }).click()
  await expect.element(screen.getByRole('radio', { name: 'Opened an email' })).toBeVisible()
})

test('a redacted System event shows its Channel and only retained details', async () => {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions([])),
    getSiteEventsListMockHandler({
      items: [
        event(1, {
          action: 'message.clicked',
          channel: 'email',
          system: {
            action: 'message.clicked',
            channel: 'email',
            properties: { channel: 'email', machine: false, sendingDomain: 'example.com' },
            redacted: true,
          },
          properties: { legacyField: 'Unretained detail' },
        }),
      ],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('Channel', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Personal properties were erased.')).toBeVisible()
  await expect.element(screen.getByText(/example\.com/)).toBeVisible()
  await expect.element(screen.getByText(/Unretained detail/)).not.toBeInTheDocument()
})

test('the page in the URL is the page of the feed requested', async () => {
  const queries: Query[] = []
  serveEvents(queries, 60)
  await renderWithRouter(<ActivityPage />, withSearch(mount, { page: '2', action: 'purchase' }))

  await expect.poll(() => queries.at(-1)).toEqual({ page: '2', action: 'purchase' })
})

test('the action search param is the starting filter', async () => {
  const queries: Query[] = []
  serveEvents(queries)
  const { screen } = await renderWithRouter(
    <ActivityPage />,
    withSearch(mount, { action: 'purchase' }),
  )

  await screen.getByRole('button', { name: /^Action/ }).click()
  await expect.element(screen.getByRole('radio', { name: 'purchase' })).toBeChecked()
  await expect.poll(() => queries.at(-1)).toEqual({ page: '1', action: 'purchase' })
})

test('an action in the URL the Workspace has not recorded stays the filter', async () => {
  const queries: Query[] = []
  serveEvents(queries)
  const { screen } = await renderWithRouter(
    <ActivityPage />,
    withSearch(mount, { action: 'signup' }),
  )

  await screen.getByRole('button', { name: /^Action/ }).click()
  await expect.element(screen.getByRole('radio', { name: 'signup' })).toBeChecked()
  await expect.poll(() => queries.at(-1)).toEqual({ page: '1', action: 'signup' })
})

test('shows an error alert when the feed fails to load', async () => {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions()),
    http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), () => siteRefusal(500)),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Failed to load activity')).toBeInTheDocument()
})

const feedPage = (items: object[], pageNumber: number, totalItems: number) => ({
  items,
  page: pageNumber,
  pageSize: 25,
  totalItems,
  totalPages: Math.ceil(totalItems / 25),
})

test('pages the feed through the route and a filter matching nothing offers Clear', async () => {
  const pages = new Map([
    ['1|', feedPage([event(1)], 1, 60)],
    ['2|', feedPage([event(2)], 2, 60)],
    ['1|purchase', feedPage([], 1, 0)],
  ])
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchase'])),
    http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), ({ request }) => {
      const params = new URL(request.url).searchParams
      return HttpResponse.json(
        answerOf(pages, `${params.get('page')}|${params.get('action') ?? ''}`),
      )
    }),
  )
  const { screen, router } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('anon:1')).toBeVisible()
  await screen.getByRole('button', { name: 'Next page' }).click()
  await expect.element(screen.getByText('anon:2')).toBeVisible()
  expect(router.state.location.search).toMatchObject({ page: 2 })

  await screen.getByRole('button', { name: 'Action', exact: true }).click()
  await screen.getByRole('radio', { name: 'purchase' }).click()
  await expect.element(screen.getByText('No matching records')).toBeVisible()
  expect(router.state.location.search).toEqual({ action: 'purchase' })

  await screen.getByRole('button', { name: 'Clear filter' }).click()
  await expect.element(screen.getByText('anon:1')).toBeVisible()
  expect(router.state.location.search).toEqual({})
})

test('live mode refetches the feed at its interval until it is switched off', async () => {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'] })
  try {
    // Each read of the feed brings the next event, so a refetch shows as a new row.
    const reads: number[] = []
    worker.use(
      getSiteEventsActionsMockHandler(eventActions()),
      http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), () => {
        const served = reads.length + 1
        reads.push(served)
        return HttpResponse.json(feedPage([event(served)], 1, 1))
      }),
    )
    const { screen } = await renderWithRouter(<ActivityPage />, mount)
    await expect.element(screen.getByText('anon:1')).toBeVisible()

    await vi.advanceTimersByTimeAsync(5000)
    await expect.element(screen.getByText('anon:2')).toBeVisible()

    await screen.getByLabelText('Live').click()
    const paused = [...reads]
    await vi.advanceTimersByTimeAsync(15_000)
    expect(reads).toEqual(paused)
  } finally {
    vi.useRealTimers()
  }
})
