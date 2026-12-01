import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { handleSiteEventsActions, handleSiteEventsList } from '../../generated/site/msw.gen.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ActivityPage } from './page.tsx'

const WORKSPACE_ID = 'TestWs01'
const mount = routeMount(activityRoute, { workspaceId: WORKSPACE_ID })

const event = (n: number, over: Record<string, unknown> = {}) => ({
  id: testId(n),
  subjectId: `anon:${n}`,
  email: null,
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
    handleSiteEventsActions({
      body: eventActions(['email.opened', 'purchase']),
    }),
    handleSiteEventsList(({ request }) => {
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

  await screen.getByRole('button', { name: 'Filter by action' }).click()
  await screen.getByPlaceholder('Filter by action').click()
  await screen.getByRole('option', { name: /Opened an email/ }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ range: '30d', action: 'email.opened' })
  expect(router.state.location.pathname).toBe(mount.initialPath)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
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

  await screen.getByRole('button', { name: 'Filter by action' }).click()
  await expect.element(screen.getByPlaceholder('Filter by action')).toHaveValue('purchase')
  await expect.poll(() => queries.at(-1)).toEqual({ page: '1', action: 'purchase' })
})

test('an action in the URL the Workspace has not recorded stays the filter', async () => {
  const queries: Query[] = []
  serveEvents(queries)
  const { screen } = await renderWithRouter(
    <ActivityPage />,
    withSearch(mount, { action: 'signup' }),
  )

  await screen.getByRole('button', { name: 'Filter by action' }).click()
  await expect.element(screen.getByPlaceholder('Filter by action')).toHaveValue('signup')
  await expect.poll(() => queries.at(-1)).toEqual({ page: '1', action: 'signup' })
})

test('shows an error alert when the feed fails to load', async () => {
  worker.use(
    handleSiteEventsActions({
      body: eventActions(),
    }),
    handleSiteEventsList(() => problem(500)),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Failed to load activity').first()).toBeInTheDocument()
})
