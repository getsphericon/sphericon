import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteBroadcastsListUrl,
  getSiteBroadcastsUnscheduleUrl,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { broadcastSummary, SUMMARY_FIGURES, page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { BroadcastsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(broadcastsRoute, { workspaceId: '101' })

// The audience is counted when the send is planned: a draft and a held send have no count yet.
const UNCOUNTED = SUMMARY_FIGURES
const SEGMENT = { id: testId(9), name: 'Active learners', archivedAt: null, version: 1 }
const DRAFT = {
  ...broadcastSummary(),
  id: testId(1),
  name: 'Spring launch',
  channel: 'email',
  segment: null,
  sendState: 'draft',
  stats: UNCOUNTED,
}
const HELD = {
  ...broadcastSummary(),
  id: testId(2),
  name: 'Autumn digest',
  channel: 'email',
  segment: SEGMENT,
  sendState: 'sending',
  holdReason: 'unverified_domain',
  stats: UNCOUNTED,
}

type Screen = Awaited<ReturnType<typeof renderWithRouter>>['screen']

// The actions menu of the row by that name.
function rowActions(screen: Screen, name: RegExp) {
  return screen.getByRole('row', { name }).getByRole('button', { name: 'More actions' })
}

// Unschedule takes a scheduled Broadcast back on the click (Schedule undoes it), and only a
// scheduled one has a schedule to take back.
test('a scheduled broadcast is unscheduled from its row, which becomes a draft', async () => {
  const unscheduled: string[] = []
  const scheduled = {
    ...DRAFT,
    id: testId(3),
    name: 'Summer sale',
    sendState: 'scheduled',
    schedule: { kind: 'moment', at: '2030-05-06T07:08:00Z' },
  }
  let listed = [scheduled, DRAFT, HELD]
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page(listed)),
    ),
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsUnscheduleUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        unscheduled.push(params.broadcastId)
        const draft = { ...scheduled, sendState: 'draft', schedule: null }
        listed = [draft, DRAFT, HELD]
        return HttpResponse.json(draft)
      },
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  const row = screen.getByRole('row', { name: /Summer sale/ })
  const unschedule = screen.getByRole('menuitem', { name: 'Unschedule' })
  await expect.element(row).toBeVisible()
  await expectAccessible()

  await rowActions(screen, /Spring launch/).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Report' })).toBeInTheDocument()
  await expect.element(unschedule).not.toBeInTheDocument()
  await rowActions(screen, /Spring launch/).click()
  await rowActions(screen, /Autumn digest/).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Report' })).toBeInTheDocument()
  await expect.element(unschedule).not.toBeInTheDocument()
  await rowActions(screen, /Autumn digest/).click()
  await rowActions(screen, /Summer sale/).click()
  await unschedule.click()

  await expect.poll(() => unscheduled).toEqual([testId(3)])
  await expect
    .element(
      screen.getByText('The broadcast is a draft again and will not be sent at its scheduled time'),
    )
    .toBeInTheDocument()
  await expect.element(row.getByText('Draft')).toBeInTheDocument()
})

// The status filter lists every status a broadcast can be in, cancelled included (ADR 0150), and
// keeps the choice in the URL; a list opened on a status asks the API for it.
test('the list filters by status through the URL', async () => {
  const statuses: string[][] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      statuses.push(new URL(request.url).searchParams.getAll('sendState'))
      return HttpResponse.json(page([DRAFT]))
    }),
  )

  const { screen, router } = await renderWithRouter(
    <BroadcastsListPage />,
    withSearch(LIST_ROUTE, { sendState: JSON.stringify(['sending']) }),
  )
  await expect.element(screen.getByText('Spring launch')).toBeInTheDocument()
  await screen.getByRole('button', { name: /^Status/ }).click()
  await screen.getByRole('checkbox', { name: 'Cancelled' }).click()

  // The status joins the ones picked, replacing the entry, and the list is asked for them anew.
  await expect
    .poll(() => router.state.location.search)
    .toEqual({ sendState: ['sending', 'cancelled'] })
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  await expect.poll(() => statuses).toEqual([['sending'], ['sending', 'cancelled']])
})

test('one chip clears its column and Clear filters clears every chip, Archived too', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([DRAFT])),
    ),
  )
  const { screen, router } = await renderWithRouter(
    <BroadcastsListPage />,
    withSearch(LIST_ROUTE, {
      channel: JSON.stringify(['email']),
      sendState: JSON.stringify(['draft']),
      archived: 'true',
      page: '2',
      extra: 'retained',
    }),
  )
  const pathname = router.state.location.pathname
  await screen.getByRole('button', { name: 'Clear Status filter' }).click()
  await expect
    .poll(() => router.state.location.search)
    .toEqual({ channel: ['email'], archived: true, extra: 'retained' })
  const clear = screen.getByRole('button', { name: 'Clear filters', exact: true })
  await clear.click()
  await expect.poll(() => router.state.location.search).toEqual({ extra: 'retained' })
  expect(router.state.location.pathname).toBe(pathname)
  await expect.element(clear).not.toBeInTheDocument()
})
