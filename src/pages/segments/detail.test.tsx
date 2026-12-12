import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteSegmentContactsList,
  handleSiteSegmentsArchive,
  handleSiteSegmentsGet,
  handleSiteSegmentsUnarchive,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type {
  LineKey,
  SiteContactResource,
  SiteSegmentResource,
} from '../../generated/site/types.gen.ts'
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

const SEGMENT_BODY: SiteSegmentResource = {
  archivedAt: null,
  id: testId(1),
  name: 'VIP customers',
  condition: EMPTY_CONDITION,
  authors: [],
  revision: 1,
  ...TIMESTAMPS,
}

const SEGMENT = handleSiteSegmentsGet({ body: SEGMENT_BODY })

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

test('names a matching contact as the contacts list does: the name, with the email under it', async () => {
  worker.use(
    SEGMENT,
    handleSiteSegmentContactsList({
      body: {
        nextCursor: null,
        items: [{ ...contact(7, 'ada@example.com'), firstName: 'Ada', lastName: 'Lovelace' }],
      },
    }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await expect.element(screen.getByRole('link', { name: 'Ada Lovelace' })).toBeVisible()
  await expect.element(screen.getByText('ada@example.com')).toBeVisible()
})

test('says in a line what the order tests of the segment condition ask', async () => {
  const condition: SiteSegmentResource['condition'] = {
    kind: 'group',
    combinator: 'and',
    entries: [
      { kind: 'order', test: { measure: 'count', operator: 'atLeast', times: 2 } },
      { kind: 'order', test: { measure: 'count', operator: 'atMost', times: 0, withinDays: 90 } },
      { kind: 'order', test: { measure: 'count', operator: 'atMost', times: 1 } },
      {
        kind: 'order',
        test: {
          measure: 'last',
          when: { kind: 'moment', operator: 'before', at: '2026-03-01T00:00:00Z' },
        },
      },
      { kind: 'order', test: { measure: 'last', when: { kind: 'withinLast', days: 30 } } },
    ],
  }
  worker.use(
    handleSiteSegmentsGet({ body: { ...SEGMENT_BODY, condition } }),
    handleSiteSegmentContactsList({ body: { nextCursor: null, items: [] } }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  // The day is written in the User's Regional format, so the test reads the rest of the line.
  await expect
    .element(
      screen.getByText(
        /At least 2 Orders and No Orders in the last 90 days and At most 1 Order and Last Order placed is before .*2026 and Last Order placed within the last 30 days/,
      ),
    )
    .toBeVisible()
})

test('says in a line what the revenue tests of the segment condition ask, in their currency', async () => {
  const condition: SiteSegmentResource['condition'] = {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'order',
        test: { measure: 'revenue', operator: 'atLeast', amount: 50000, currency: 'EUR' },
      },
      {
        kind: 'order',
        test: {
          measure: 'revenue',
          operator: 'atMost',
          amount: 1000,
          currency: 'USD',
          withinDays: 30,
        },
      },
    ],
  }
  worker.use(
    handleSiteSegmentsGet({ body: { ...SEGMENT_BODY, condition } }),
    handleSiteSegmentContactsList({ body: { nextCursor: null, items: [] } }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await expect
    .element(
      screen.getByText(
        /Order revenue at least \S*500\S* and Order revenue at most \S*10\S* in the last 30 days/,
      ),
    )
    .toBeVisible()
})

test('says in a line what the segment condition tests', async () => {
  const condition: SiteSegmentResource['condition'] = {
    kind: 'group',
    combinator: 'and',
    entries: [
      { kind: 'tag', name: 'newsletter', operator: 'has' },
      {
        kind: 'group',
        combinator: 'or',
        entries: [
          {
            kind: 'customField',
            key: 'plan',
            test: { kind: 'text', operator: 'eq', value: 'pro' },
          },
          {
            kind: 'attribute',
            attribute: 'city',
            test: { kind: 'presence', operator: 'set' },
          },
        ],
      },
      {
        kind: 'channelState',
        channel: 'email',
        operator: 'is',
        states: ['may_receive'],
      },
      { kind: 'event', action: 'viewed_pricing', operator: 'atLeast', times: 3, withinDays: 30 },
    ],
  }
  worker.use(
    handleSiteSegmentsGet({ body: { ...SEGMENT_BODY, condition } }),
    handleSiteSegmentContactsList({ body: { nextCursor: null, items: [] } }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await expect
    .element(
      screen.getByText(
        'Condition: Has tag "newsletter" and (plan is "pro" or City is set) and Email state is one of Can ' +
          'receive and Did "viewed_pricing" at least 3 times in the last 30 days',
      ),
    )
    .toBeVisible()
})

test('says an empty condition matches every contact', async () => {
  worker.use(SEGMENT, handleSiteSegmentContactsList({ body: { nextCursor: null, items: [] } }))

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await expect.element(screen.getByText('Condition: Every contact')).toBeVisible()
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

test('typing a search reads the first page again with it', async () => {
  const searches: (string | null)[] = []
  // The answer to each search: none asks for every contact.
  const answers = new Map<string | null, () => Response>([
    [null, () => HttpResponse.json({ items: [contact(7, 'vip@example.com')] })],
    ['ada', () => HttpResponse.json({ items: [contact(8, 'ada@example.com')] })],
  ])
  worker.use(
    SEGMENT,
    handleSiteSegmentContactsList(({ request }) => {
      const search = new URL(request.url).searchParams.get('search')
      searches.push(search)
      return answerOf(answers, search)()
    }),
  )
  const { screen, router } = await renderWithRouter(<SegmentDetailPage />, MOUNT)
  await expect.element(screen.getByText('vip@example.com')).toBeVisible()

  await screen.getByPlaceholder('Search by name or email').fill('ada')

  await expect.element(screen.getByText('ada@example.com')).toBeVisible()
  expect(searches).toContain('ada')
  expect(router.state.location.search).toEqual({ search: 'ada' })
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

// The page's menu holds what the Segment's row offers besides View and Edit (docs/standards/ui.md,
// "Page header"): Archive, which acts at once; an archived Segment is read-only, and Restore,
// alone in a menu that shows its label, is the one action of its page.
test('the segment actions menu archives the segment, and its archived page restores it', async () => {
  const live: SiteSegmentResource = {
    archivedAt: null,
    id: testId(1),
    name: 'VIP customers',
    condition: EMPTY_CONDITION,
    authors: [],
    revision: 1,
    ...TIMESTAMPS,
  }
  let current = live
  const calls: string[] = []
  worker.use(
    handleSiteSegmentsGet(() => HttpResponse.json(current)),
    handleSiteSegmentContactsList({ body: { nextCursor: null, items: [] } }),
    handleSiteSegmentsArchive(({ params }) => {
      calls.push(`archive ${params.id}`)
      current = { ...live, archivedAt: TIMESTAMPS.updatedAt }
      return HttpResponse.json(current)
    }),
    handleSiteSegmentsUnarchive(({ params }) => {
      calls.push(`restore ${params.id}`)
      current = live
      return HttpResponse.json(current)
    }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)
  await screen.getByRole('button', { name: 'Segment actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()
  await expect.poll(() => calls).toEqual([`archive ${testId(1)}`])
  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Segment actions' }).click()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()
  await expect.poll(() => calls).toEqual([`archive ${testId(1)}`, `restore ${testId(1)}`])
  await expect.element(screen.getByRole('link', { name: 'Edit' })).toBeInTheDocument()
})

const line = (key: LineKey, value: string) => ({
  kind: 'group' as const,
  combinator: 'and' as const,
  entries: [
    {
      kind: 'property' as const,
      key,
      test: { kind: 'text' as const, operator: 'eq' as const, value },
    },
  ],
})

test('says in a line what the line filter of an order test asks, and calls the revenue that of Orders with', async () => {
  const condition: SiteSegmentResource['condition'] = {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'order',
        test: { measure: 'count', operator: 'atLeast', times: 1, line: line('sku', 'Y') },
      },
      {
        kind: 'order',
        test: {
          measure: 'revenue',
          operator: 'atLeast',
          amount: 20000,
          currency: 'EUR',
          line: line('category', 'C'),
        },
      },
    ],
  }
  worker.use(
    handleSiteSegmentsGet({ body: { ...SEGMENT_BODY, condition } }),
    handleSiteSegmentContactsList({ body: { nextCursor: null, items: [] } }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await expect
    .element(
      screen.getByText(
        /At least 1 Order, with a line where sku is "Y" and Revenue of Orders with category is "C" at least \S*200\S*/,
      ),
    )
    .toBeVisible()
})
