import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  getSiteSegmentsListMockHandler,
  getSiteSegmentsPreviewMockHandler,
} from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteSegmentsArchiveUrl } from '../../generated/site-orval/site-segments/site-segments.ts'
import { Route as segmentsRoute } from '../../routes/workspaces/$workspaceId/segments/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { EMPTY_CONDITION, page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SegmentsListPage } from './list.tsx'

const WORKSPACE_ID = { workspaceId: '101' }
const LIST_ROUTE = routeMount(segmentsRoute, WORKSPACE_ID)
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

// Every row asks for its count.
beforeEach(() => {
  worker.use(getSiteSegmentsPreviewMockHandler({ count: 1234, contacts: [], unknownEngagement: 0 }))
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
  await expectAccessible()
})
