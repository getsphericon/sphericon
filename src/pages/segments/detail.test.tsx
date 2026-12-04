import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteSegmentContactsList,
  handleSiteSegmentsGet,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type { SiteContactResource } from '../../generated/site/types.gen.ts'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  EMPTY_CONDITION,
  testId,
  TIMESTAMPS,
  workspace,
  NO_CONTACT_FIELDS,
} from '../../test/payloads.ts'
import { serveRemoteImage } from '../../test/remoteImage.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { SegmentDetailPage } from './detail.tsx'

const MOUNT = routeMount(segmentsDetailRoute, { workspaceId: '101', segmentId: testId(1) })

// The Workspace as its Owner sees it, who may export the Segment's contacts.
beforeEach(() => {
  worker.use(handleSiteWorkspacesList({ body: [workspace({ permissions: ['contacts:export'] })] }))
})

function contact(id: number, email: string): SiteContactResource {
  return { ...NO_CONTACT_FIELDS, id: testId(id), email, tags: [], revision: 1, ...TIMESTAMPS }
}

const SEGMENT = handleSiteSegmentsGet({
  body: {
    archivedAt: null,
    id: testId(1),
    name: 'VIP customers',
    condition: EMPTY_CONDITION,
    authors: [],
    revision: 1,
    ...TIMESTAMPS,
  },
})

test('shows the segment name and the contacts it matches', async () => {
  worker.use(
    SEGMENT,
    handleSiteSegmentContactsList({
      body: { nextCursor: null, items: [contact(7, 'vip@example.com')] },
    }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await expect.element(screen.getByText('VIP customers')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('vip@example.com')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Load more contacts' }))
    .not.toBeInTheDocument()
})

const PHOTO = 'https://pixel.test/vip.gif'

test("asks for a member's photo only after its click, which leaves the row closed", async () => {
  const requests = serveRemoteImage(PHOTO)
  worker.use(
    SEGMENT,
    handleSiteSegmentContactsList({
      body: { nextCursor: null, items: [{ ...contact(7, 'vip@example.com'), avatar: PHOTO }] },
    }),
  )

  const { screen, router } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  const show = screen.getByRole('button', { name: 'Show the photo from pixel.test' })
  await expect.element(show).toBeVisible()
  await expect.element(screen.getByRole('img', { name: 'vip@example.com' })).not.toBeInTheDocument()
  expect(requests).toEqual([])

  await show.click()

  await expect
    .element(screen.getByRole('img', { name: 'vip@example.com' }))
    .toHaveAttribute('src', PHOTO)
  await expect.poll(() => requests).toEqual([PHOTO])
  expect(router.state.location.pathname).toBe(MOUNT.initialPath)
})

test('loading more reads the next page by its cursor, below the first', async () => {
  const cursors: (string | null)[] = []
  // The answer to each cursor: the first page asks with an empty one.
  const pages = new Map<string | null, () => Response>([
    ['', () => HttpResponse.json({ items: [contact(7, 'vip@example.com')], nextCursor: 'c7' })],
    ['c7', () => HttpResponse.json({ items: [contact(8, 'second@example.com')] })],
  ])
  worker.use(
    SEGMENT,
    handleSiteSegmentContactsList(({ request }) => {
      const cursor = new URL(request.url).searchParams.get('cursor')
      cursors.push(cursor)
      return answerOf(pages, cursor)()
    }),
  )
  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await screen.getByRole('button', { name: 'Load more contacts' }).click()

  await expect.element(screen.getByText('second@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('vip@example.com')).toBeInTheDocument()
  expect(cursors).toContain('c7')
})

test('says so when no contact matches', async () => {
  worker.use(SEGMENT, handleSiteSegmentContactsList({ body: { nextCursor: null, items: [] } }))

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await expect.element(screen.getByText('No contacts match this segment')).toBeInTheDocument()
})

test('the table refreshes the matching contacts and opens the segment export', async () => {
  let reads = 0
  worker.use(
    SEGMENT,
    handleSiteSegmentContactsList(() =>
      HttpResponse.json({ nextCursor: null, items: [contact(7, `vip-${++reads}@example.com`)] }),
    ),
  )
  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)
  await expect.element(screen.getByText('vip-1@example.com')).toBeVisible()
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.element(screen.getByText('vip-2@example.com')).toBeVisible()
  await screen.getByRole('button', { name: 'Export CSV' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
})
