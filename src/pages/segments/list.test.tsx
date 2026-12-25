import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  getSiteSegmentsListMockHandler,
  getSiteSegmentsPreviewMockHandler,
} from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import {
  getSiteSegmentsListUrl,
  getSiteSegmentsArchiveUrl,
  getSiteSegmentsPreviewUrl,
  getSiteSegmentsUnarchiveUrl,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { Route as segmentsRoute } from '../../routes/workspaces/$workspaceId/segments/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { EMPTY_CONDITION, page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SegmentsListPage } from './list.tsx'

const WORKSPACE_ID = { workspaceId: '101' }
const LIST_ROUTE = routeMount(segmentsRoute, WORKSPACE_ID)
const LIST_REQUEST = 'GET /ui/workspaces/101/segments?page=1&pageSize=10&sort=updatedAt'
const ARCHIVED_ROUTE = withSearch(LIST_ROUTE, { archived: 'true' })

const VIPS = {
  id: testId(1),
  name: 'VIP customers',
  condition: EMPTY_CONDITION,
  authors: [],
  revision: 1,
  version: 1,
  archivedAt: null,
  uses: 0,
  ...TIMESTAMPS,
}
const TRIAL = { ...VIPS, id: testId(2), name: 'Trial users' }

// Every row asks for its count.
beforeEach(() => {
  worker.use(getSiteSegmentsPreviewMockHandler({ count: 1234, contacts: [], unknownEngagement: 0 }))
})

test('says each segment condition in words, and every contact for an empty one', async () => {
  const tested = {
    ...VIPS,
    condition: {
      kind: 'group' as const,
      combinator: 'and' as const,
      entries: [
        { kind: 'tag' as const, name: 'newsletter', operator: 'has' as const },
        {
          kind: 'group' as const,
          combinator: 'or' as const,
          entries: [
            {
              kind: 'customField' as const,
              key: 'plan',
              test: { kind: 'text' as const, operator: 'eq' as const, value: 'pro' },
            },
            {
              kind: 'customField' as const,
              key: 'plan',
              test: { kind: 'text' as const, operator: 'eq' as const, value: 'team' },
            },
          ],
        },
        {
          kind: 'event' as const,
          selection: { kind: 'customer' as const, action: 'viewed_pricing' },
          operator: 'atLeast' as const,
          times: 1,
        },
      ],
    },
  }
  worker.use(getSiteSegmentsListMockHandler(page([tested, TRIAL])))

  const { screen } = await renderWithRouter(<SegmentsListPage />, LIST_ROUTE)

  await expect
    .element(
      screen.getByRole('row', { name: /VIP customers/ }).getByRole('cell', {
        name: 'Has tag "newsletter" and (plan is "pro" or plan is "team") and Did "viewed_pricing"',
      }),
    )
    .toBeVisible()
  await expectAccessible()
  await expect
    .element(
      screen.getByRole('row', { name: /Trial users/ }).getByRole('cell', { name: 'Every contact' }),
    )
    .toBeVisible()
})

test('a row says how many contacts match now and how many uses it has, which open its uses', async () => {
  worker.use(getSiteSegmentsListMockHandler(page([{ ...VIPS, uses: 2 }, TRIAL])))

  const { screen } = await renderWithRouter(<SegmentsListPage />, LIST_ROUTE)

  const used = screen.getByRole('row', { name: /VIP customers/ })
  await expect.element(used.getByRole('cell', { name: '1,234' })).toBeVisible()
  await expect
    .element(used.getByRole('link', { name: '2', exact: true }))
    .toHaveAttribute('href', `/workspaces/101/segments/${testId(1)}?tab=uses`)
  const unused = screen.getByRole('row', { name: /Trial users/ })
  await expect.element(unused.getByRole('cell', { name: '0', exact: true })).toBeVisible()
  await expectAccessible()
})

test('a count the server does not give is a dash, and the list stays', async () => {
  worker.use(
    getSiteSegmentsListMockHandler(page([VIPS])),
    http.post<{ workspaceId: string }>(getSiteSegmentsPreviewUrl(':workspaceId'), () =>
      siteRefusal(500),
    ),
  )

  const { screen } = await renderWithRouter(<SegmentsListPage />, LIST_ROUTE)

  const row = screen.getByRole('row', { name: /VIP customers/ })
  await expect.element(row.getByRole('cell', { name: '-', exact: true })).toBeVisible()
})

test('a sortable header orders the list; the default order is the plain URL', async () => {
  worker.use(getSiteSegmentsListMockHandler(page([VIPS])))

  const { screen, router } = await renderWithRouter(<SegmentsListPage />, LIST_ROUTE)
  await screen.getByRole('columnheader', { name: /^Name/ }).getByRole('button').click()
  await expect.poll(() => router.state.location.search).toEqual({ sort: 'name' })

  // Back to the last changed first, the default order, is the plain URL; turned round, the oldest.
  const updated = screen.getByRole('columnheader', { name: /^Updated/ }).getByRole('button')
  await updated.click()
  await expect.poll(() => router.state.location.search).toEqual({})
  await updated.click()
  await expect.poll(() => router.state.location.search).toEqual({ direction: 'asc' })
})

test('a row starts a broadcast to its segment', async () => {
  worker.use(getSiteSegmentsListMockHandler(page([VIPS])))

  const { screen } = await renderWithRouter(<SegmentsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()

  const start = screen.getByRole('menuitem', { name: 'Create broadcast' })
  await expect.element(start).toBeVisible()
  const target = new URL(start.element().getAttribute('href') ?? '', window.location.origin)
  expect(target.pathname).toBe('/workspaces/101/broadcasts/new')
  expect(target.searchParams.get('segmentId')).toBe(JSON.stringify(testId(1)))
})

test('archiving a segment calls archive and refreshes the list', async () => {
  const archived: string[] = []
  const listRequests: string[] = []
  let listed = [VIPS, TRIAL]
  worker.use(
    http.get<{ workspaceId: string }>(getSiteSegmentsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page(listed, 2))
    }),
    http.post<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsArchiveUrl(':workspaceId', ':segmentId'),
      ({ params }) => {
        archived.push(params.segmentId)
        listed = [TRIAL]
        return HttpResponse.json({ ...VIPS, archivedAt: '2026-01-01T00:00:00Z' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<SegmentsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('VIP customers')).toBeInTheDocument()

  await screen
    .getByRole('row', { name: /VIP customers/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.poll(() => archived).toEqual([testId(1)])
  await expect.element(screen.getByText('Segment archived')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.element(screen.getByText('VIP customers')).not.toBeInTheDocument()
})

// The contract's archive may answer 409 naming what uses the resource; the list shows that refusal
// and keeps the row.
test('an archive the server refuses names what uses the segment and keeps it', async () => {
  worker.use(
    getSiteSegmentsListMockHandler(page([VIPS])),
    http.post<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsArchiveUrl(':workspaceId', ':segmentId'),
      () =>
        siteRefusal(409, {
          fields: {},
          usedBy: [{ kind: 'broadcast', id: testId(7), name: 'Summer sale teaser' }],
        }),
    ),
  )

  const { screen } = await renderWithRouter(<SegmentsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('VIP customers')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.element(screen.getByText('Failed to archive segment')).toBeInTheDocument()
  await expect.element(screen.getByText(/Broadcast "Summer sale teaser"/)).toBeInTheDocument()
  await expect.element(screen.getByText('VIP customers')).toBeInTheDocument()
})

test('the Archived chip filters the list through the URL', async () => {
  worker.use(getSiteSegmentsListMockHandler(page([])))

  const { screen, router } = await renderWithRouter(<SegmentsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'Archived', exact: true }).click()

  await expect.poll(() => router.state.location.search).toEqual({ archived: true })
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
})

// An archived segment is read-only until it is restored: its menu offers no Edit.
test('the archived filter lists archived segments and restores one', async () => {
  const flags: (string | null)[] = []
  const restored: string[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteSegmentsListUrl(':workspaceId'), ({ request }) => {
      flags.push(new URL(request.url).searchParams.get('archived'))
      return HttpResponse.json(page([{ ...VIPS, archivedAt: '2026-01-01T00:00:00Z' }]))
    }),
    http.post<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsUnarchiveUrl(':workspaceId', ':segmentId'),
      ({ params }) => {
        restored.push(params.segmentId)
        return HttpResponse.json(VIPS)
      },
    ),
  )

  const { screen } = await renderWithRouter(<SegmentsListPage />, ARCHIVED_ROUTE)
  await expect.poll(() => flags).toEqual(['true'])

  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Restore' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Edit' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()

  await expect.poll(() => restored).toEqual([testId(1)])
  await expect.element(screen.getByText('Segment restored')).toBeInTheDocument()
})
