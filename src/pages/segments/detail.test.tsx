import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  ElementFilterNode,
  SiteContactResource,
  SiteContactCsvExportInput,
  SitePreviewSegmentInput,
  SiteContactErasure,
  SegmentVersionResource,
  SiteSegmentResource,
  SiteStartSegmentErasureInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteContactCsvExportsCreateUrl,
  getSiteContactErasuresStopUrl,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import {
  getSiteSegmentVersionsListMockHandler,
  getSiteSegmentUsesListMockHandler,
  getSiteSegmentsGetMockHandler,
  getSiteSegmentsPreviewMockHandler,
  getSiteSegmentContactsListMockHandler,
  getSiteSegmentErasurePreviewsGetMockHandler,
} from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import {
  getSiteSegmentContactsListUrl,
  getSiteSegmentVersionsListUrl,
  getSiteSegmentsGetUrl,
  getSiteSegmentsPreviewUrl,
  getSiteSegmentsArchiveUrl,
  getSiteSegmentsUnarchiveUrl,
  getSiteSegmentErasuresCreateUrl,
  getSiteSegmentErasurePreviewsGetUrl,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  and,
  EMPTY_CONDITION,
  propertyIs,
  testId,
  TIMESTAMPS,
  workspace,
  NO_CONTACT_FIELDS,
  page,
} from '../../test/payloads.ts'
import { serveRemoteImage } from '../../test/remoteImage.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { linkTarget, routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SegmentDetailPage } from './detail.tsx'

const MOUNT = routeMount(segmentsDetailRoute, { workspaceId: '101', segmentId: testId(1) })
// The tab of the contacts the Segment matches.
const CONTACTS = withSearch(MOUNT, { tab: 'contacts' })

function version(
  number: number,
  overrides: Partial<SegmentVersionResource> = {},
): SegmentVersionResource {
  return {
    number,
    condition: EMPTY_CONDITION,
    author: null,
    createdAt: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

// The versions a Segment has: its first, the one it was made with.
const FIRST_VERSION = getSiteSegmentVersionsListMockHandler({
  ...page([version(1)]),
  pageSize: 10,
})

// The Workspace as its Owner sees it, who may export the Segment's contacts.
beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:export'] })]),
    FIRST_VERSION,
    getSiteSegmentUsesListMockHandler({ items: [] }),
    getSiteSegmentsPreviewMockHandler({ count: 0, contacts: [], unknownEngagement: 0 }),
  )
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
  version: 1,
  ...TIMESTAMPS,
}

// A Segment that matches no contact. A page's total is the Segment's member count.
const NO_CONTACTS = page([])

const SEGMENT = getSiteSegmentsGetMockHandler(SEGMENT_BODY)

// Four of the workspace's sixteen Contacts match a Condition; all sixteen are counted without one.
function matchOf(condition: SitePreviewSegmentInput['condition']) {
  return condition
    ? { count: 4, contacts: [contact(7, 'vip@example.com')], unknownEngagement: 0 }
    : { count: 16, contacts: [], unknownEngagement: 0 }
}

test('opens on what the segment is: its condition, whom it matches, whom each channel reaches and its uses', async () => {
  const condition = and(
    {
      kind: 'attribute',
      attribute: 'email',
      test: { kind: 'text', operator: 'eq', value: 'a@b.c' },
    },
    {
      kind: 'attribute',
      attribute: 'country',
      test: { kind: 'text', operator: 'eq', value: 'US' },
    },
  ) satisfies SiteSegmentResource['condition']
  const reached = new Map<string, () => number>([
    ['email', () => 3],
    ['sms', () => 1],
    ['telegram', () => 0],
    ['whatsapp', () => 0],
  ])
  worker.use(
    getSiteSegmentsGetMockHandler({ ...SEGMENT_BODY, condition }),
    http.post<{ workspaceId: string }, SitePreviewSegmentInput>(
      getSiteSegmentsPreviewUrl(':workspaceId'),
      async ({ request }) => {
        const asked = await request.json()
        return HttpResponse.json({
          ...matchOf(asked.condition),
          ...(asked.channel && { recipients: answerOf(reached, asked.channel)() }),
        })
      },
    ),
    getSiteSegmentUsesListMockHandler({
      items: [
        {
          kind: 'broadcast',
          id: testId(5),
          name: 'Spring sale',
          channel: 'email',
          segmentVersion: 1,
        },
      ],
    }),
  )

  const { screen, router } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await expect
    .element(screen.getByRole('region', { name: 'Condition' }).getByText(/Country .*"US"/i))
    .toBeVisible()
  const size = screen.getByRole('region', { name: 'Size now' })
  await expect.element(size.getByText('4 matching contacts')).toBeVisible()
  await expect.element(size.getByText('25% of all contacts')).toBeVisible()
  await expect
    .element(size.getByRole('progressbar', { name: 'Email' }))
    .toHaveAttribute('aria-valuenow', '75')
  await expect.element(screen.getByRole('link', { name: 'Spring sale' })).toBeVisible()
  const first = screen.getByRole('region', { name: 'Matching contacts' })
  await expect.element(first.getByRole('link', { name: 'vip@example.com' })).toBeVisible()
  await expectAccessible()

  worker.use(getSiteSegmentContactsListMockHandler(page([contact(8, 'all@example.com')])))
  await first.getByRole('link', { name: 'View all contacts' }).click()
  await expect.element(screen.getByText('all@example.com')).toBeVisible()
  expect(router.state.location.search).toEqual({ tab: 'contacts' })
})

test('a broadcast and a duplicate start from the segment', async () => {
  worker.use(SEGMENT)
  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  const broadcast = screen.getByRole('link', { name: 'Create broadcast' })
  await expect.element(broadcast).toBeVisible()
  expect(linkTarget(broadcast.element())).toEqual({
    path: '/workspaces/101/broadcasts/new',
    search: { segmentId: testId(1) },
  })
  await screen.getByRole('button', { name: 'Segment actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Duplicate' }))
    .toHaveAttribute('href', `${MOUNT.initialPath}/duplicate`)
})

test('names a matching contact as the contacts list does: the name, with the email under it', async () => {
  worker.use(
    SEGMENT,
    getSiteSegmentContactsListMockHandler(
      page([{ ...contact(7, 'ada@example.com'), firstName: 'Ada', lastName: 'Lovelace' }]),
    ),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, CONTACTS)

  await expect.element(screen.getByRole('link', { name: 'Ada Lovelace' })).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByText('ada@example.com')).toBeVisible()
})

const PHOTO = 'https://pixel.test/vip.gif'

test("asks for a member's photo only after its click, which leaves the row closed", async () => {
  const requests = serveRemoteImage(PHOTO)
  worker.use(
    SEGMENT,
    getSiteSegmentContactsListMockHandler(
      page([{ ...contact(7, 'vip@example.com'), avatar: PHOTO }]),
    ),
  )

  const { screen, router } = await renderWithRouter(<SegmentDetailPage />, CONTACTS)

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

test("opens the page of the route's search, of the contract's size, in a numbered table", async () => {
  const asked: (string | null)[][] = []
  worker.use(
    SEGMENT,
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentContactsListUrl(':workspaceId', ':segmentId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        asked.push([query.get('page'), query.get('pageSize')])
        return HttpResponse.json({
          items: [contact(30, 'second@example.com')],
          page: 2,
          pageSize: 25,
          totalItems: 26,
          totalPages: 2,
        })
      },
    ),
  )

  const { screen } = await renderWithRouter(
    <SegmentDetailPage />,
    withSearch(MOUNT, { tab: 'contacts', page: '2' }),
  )

  await expect.element(screen.getByText('second@example.com')).toBeInTheDocument()
  expect(asked).toContainEqual(['2', '25'])
})

// The link of a Broadcast's review opens the Segment's Contacts by their Channel state (ADR 0428).
test("asks for the Contacts in the route's Channel state", async () => {
  const asked: (string | string[] | null)[][] = []
  worker.use(
    SEGMENT,
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentContactsListUrl(':workspaceId', ':segmentId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        asked.push([query.get('channel'), query.getAll('channelState')])
        return HttpResponse.json(page([contact(30, 'typo@example.com')]))
      },
    ),
  )

  const { screen } = await renderWithRouter(
    <SegmentDetailPage />,
    withSearch(MOUNT, {
      tab: 'contacts',
      channel: 'email',
      channelState: '["not_verified"]',
    }),
  )

  await expect.element(screen.getByText('typo@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('Email: Not verified')).toBeInTheDocument()
  expect(asked).toContainEqual(['email', ['not_verified']])
  await expectAccessible()
})

// Holds the answer of the requests the test waits on, and lets the others through.
async function holdOn(gate: ReturnType<typeof requestGate>, held: boolean) {
  if (held) {
    await gate.hold()
  }
}

// The list's answer for the Channel picked is not in yet, so the route still holds the one before: the
// state picked meanwhile is asked on the Channel the chip shows.
test('a Channel picked while the list loads is kept when a state is picked next', async () => {
  const gate = requestGate()
  const asked: (string | string[] | null)[][] = []
  worker.use(
    SEGMENT,
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentContactsListUrl(':workspaceId', ':segmentId'),
      async ({ request }) => {
        const query = new URL(request.url).searchParams
        asked.push([query.get('channel'), query.getAll('channelState')])
        await holdOn(gate, query.get('channel') === 'sms')
        return HttpResponse.json(page([contact(30, 'typo@example.com')]))
      },
    ),
  )
  const { screen, router } = await renderWithRouter(
    <SegmentDetailPage />,
    withSearch(MOUNT, { tab: 'contacts', channel: 'email', channelState: '["not_verified"]' }),
  )
  await screen.getByText('Email: Not verified').click()
  await screen.getByRole('combobox', { name: 'Channel' }).click()
  await screen.getByRole('option', { name: 'SMS' }).click()
  await gate.received
  await screen.getByRole('checkbox', { name: 'Suppressed' }).click()
  gate.release()

  await expect.poll(() => asked.at(-1)).toEqual(['sms', ['not_verified', 'suppressed']])
  await expect
    .poll(() => router.state.location.search)
    .toMatchObject({ channel: 'sms', channelState: ['not_verified', 'suppressed'] })
  await expectAccessible()
})

// A link or the browser's history changes the route's Channel without the chip, which then shows
// that one.
test('the chip shows the Channel of a route changed from outside it', async () => {
  worker.use(
    SEGMENT,
    getSiteSegmentContactsListMockHandler(page([contact(30, 'typo@example.com')])),
  )
  const { screen, router } = await renderWithRouter(
    <SegmentDetailPage />,
    withSearch(MOUNT, { tab: 'contacts', channel: 'email', channelState: '["not_verified"]' }),
  )
  await expect.element(screen.getByText('Email: Not verified')).toBeVisible()

  await router.navigate({
    to: '.',
    search: { tab: 'contacts', channel: 'sms', channelState: ['not_verified'] },
  })

  await expect.element(screen.getByText('SMS: Not verified')).toBeVisible()
  await expectAccessible()
})

test('the export of a list filtered by Channel state takes the same filter', async () => {
  const sent: { query: URLSearchParams; body: SiteContactCsvExportInput }[] = []
  worker.use(
    SEGMENT,
    getSiteSegmentContactsListMockHandler(page([contact(30, 'typo@example.com')])),
    http.post<{ workspaceId: string }, SiteContactCsvExportInput>(
      getSiteContactCsvExportsCreateUrl(':workspaceId'),
      async ({ request }) => {
        sent.push({
          query: new URL(request.url).searchParams,
          body: await request.json(),
        })
        // Refused, so the page does not follow a link: the request is what the test reads.
        return siteRefusal(403, { fields: {}, form: 'not this time' })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <SegmentDetailPage />,
    withSearch(MOUNT, { tab: 'contacts', channel: 'email', channelState: '["not_verified"]' }),
  )
  await expect.element(screen.getByText('typo@example.com')).toBeVisible()

  await screen.getByRole('button', { name: 'Export CSV' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Export contacts as CSV' })
  await expect.element(dialog).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Export', exact: true }).click()

  await expect
    .poll(() =>
      sent.map(({ query, body }) => [
        query.get('channel'),
        query.getAll('channelState'),
        body.segmentId,
      ]),
    )
    .toEqual([['email', ['not_verified'], testId(1)]])
})

test("opens the versions tab and its page from the route's search, apart from the contacts' page", async () => {
  const contactPages: (string | null)[] = []
  const versionPages: (string | null)[] = []
  worker.use(
    SEGMENT,
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentContactsListUrl(':workspaceId', ':segmentId'),
      ({ request }) => {
        contactPages.push(new URL(request.url).searchParams.get('page'))
        return HttpResponse.json(NO_CONTACTS)
      },
    ),
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentVersionsListUrl(':workspaceId', ':segmentId'),
      ({ request }) => {
        versionPages.push(new URL(request.url).searchParams.get('page'))
        return HttpResponse.json({
          items: [version(2)],
          page: 2,
          pageSize: 10,
          totalItems: 11,
          totalPages: 2,
        })
      },
    ),
  )

  const { screen, router } = await renderWithRouter(
    <SegmentDetailPage />,
    withSearch(MOUNT, { tab: 'versions', versionsPage: '2', page: '3' }),
  )

  await expect
    .element(screen.getByRole('tab', { name: 'Versions' }))
    .toHaveAttribute('aria-selected', 'true')
  await expect.poll(() => versionPages).toContain('2')
  expect(contactPages).toEqual([])

  await screen.getByRole('tab', { name: 'Matching contacts' }).click()

  await expect.poll(() => contactPages).toContain('1')
  expect(router.state.location.search).toEqual({ tab: 'contacts' })
})

test('typing a search reads the first page again with it', async () => {
  const searches: (string | null)[] = []
  // The answer to each search: none asks for every contact.
  const answers = new Map<string | null, () => Response>([
    [null, () => HttpResponse.json(page([contact(7, 'vip@example.com')]))],
    ['ada', () => HttpResponse.json(page([contact(8, 'ada@example.com')]))],
  ])
  worker.use(
    SEGMENT,
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentContactsListUrl(':workspaceId', ':segmentId'),
      ({ request }) => {
        const search = new URL(request.url).searchParams.get('search')
        searches.push(search)
        return answerOf(answers, search)()
      },
    ),
  )
  const { screen, router } = await renderWithRouter(<SegmentDetailPage />, CONTACTS)
  await expect.element(screen.getByText('vip@example.com')).toBeVisible()

  await screen.getByPlaceholder('Search by name or email').fill('ada')

  await expect.element(screen.getByText('ada@example.com')).toBeVisible()
  expect(searches).toContain('ada')
  expect(router.state.location.search).toEqual({ tab: 'contacts', search: 'ada' })
})

test('the table refreshes the matching contacts and opens the segment export', async () => {
  let reads = 0
  worker.use(
    SEGMENT,
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentContactsListUrl(':workspaceId', ':segmentId'),
      () => HttpResponse.json(page([contact(7, `vip-${++reads}@example.com`)])),
    ),
  )
  const { screen } = await renderWithRouter(<SegmentDetailPage />, CONTACTS)
  await expect.element(screen.getByText('vip-1@example.com')).toBeVisible()
  // The versions table has a Refresh of its own, above the contacts table's.
  await screen.getByRole('button', { name: 'Refresh' }).last().click()
  await expect.element(screen.getByText('vip-2@example.com')).toBeVisible()
  await screen.getByRole('button', { name: 'Export CSV' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
})

// The page's menu holds what the Segment's row offers besides View and Edit (docs/standards/ui.md,
// "Page header"): Archive, which acts at once; an archived Segment is read-only, and Restore,
// alone in a menu that shows its label, is the one action of its page.
test('the segment actions menu archives the segment, and its archived page restores it', async () => {
  let current = SEGMENT_BODY
  const calls: string[] = []
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () => HttpResponse.json(current),
    ),
    getSiteSegmentContactsListMockHandler(NO_CONTACTS),
    http.post<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsArchiveUrl(':workspaceId', ':segmentId'),
      ({ params }) => {
        calls.push(`archive ${params.segmentId}`)
        current = { ...SEGMENT_BODY, archivedAt: TIMESTAMPS.updatedAt }
        return HttpResponse.json(current)
      },
    ),
    http.post<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsUnarchiveUrl(':workspaceId', ':segmentId'),
      ({ params }) => {
        calls.push(`restore ${params.segmentId}`)
        current = SEGMENT_BODY
        return HttpResponse.json(current)
      },
    ),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)
  await screen.getByRole('button', { name: 'Segment actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()
  await expect.poll(() => calls).toEqual([`archive ${testId(1)}`])
  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Archived', { exact: true })).toBeVisible()

  // The toast lies over the page's header, so it is dismissed before the menu is opened.
  await screen.getByRole('alert').getByRole('button', { name: 'Close' }).click()
  await screen.getByRole('button', { name: 'Segment actions' }).click()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()
  await expect.poll(() => calls).toEqual([`archive ${testId(1)}`, `restore ${testId(1)}`])
  await expect.element(screen.getByRole('link', { name: 'Edit' })).toBeInTheDocument()
  await expect.element(screen.getByText('Archived', { exact: true })).not.toBeInTheDocument()
})

test('shows which tests share a list element in the Segment Condition', async () => {
  const condition: SiteSegmentResource['condition'] = and({
    kind: 'event',
    selection: { kind: 'customer', action: 'purchase' },
    operator: 'atLeast',
    times: 2,
    filter: and(
      {
        kind: 'property',
        key: 'products',
        test: {
          kind: 'list',
          filter: and<ElementFilterNode>(propertyIs('sku', 'Y'), {
            kind: 'group',
            combinator: 'or',
            not: true,
            entries: [
              {
                kind: 'property',
                key: 'quantity',
                test: { kind: 'number', operator: 'lte', value: 1 },
              },
              propertyIs('kind', 'sample'),
            ],
          }),
        },
      },
      {
        kind: 'property',
        key: 'categories',
        test: {
          kind: 'list',
          filter: and({
            kind: 'property',
            test: { kind: 'text', operator: 'eq', value: 'outdoors' },
          }),
        },
      },
    ),
  })
  worker.use(
    getSiteSegmentsGetMockHandler({ ...SEGMENT_BODY, condition }),
    getSiteSegmentContactsListMockHandler(NO_CONTACTS),
    getSiteSegmentVersionsListMockHandler({
      items: [version(1, { condition })],
      page: 1,
      pageSize: 10,
      totalItems: 1,
      totalPages: 1,
    }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)
  await screen.getByRole('tab', { name: 'Versions' }).click()

  await expect
    .element(
      screen.getByText(
        /products .*\(sku .*"Y" and not \(quantity .*1 or kind .*"sample"\)\) and categories .*\(element value .*"outdoors"\)/i,
      ),
    )
    .toBeVisible()
  await expectAccessible()
})

test('confirms the full count while searched and asks again if the count changed', async () => {
  const counts: number[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:erase'] })]),
    SEGMENT,
    getSiteSegmentContactsListMockHandler(page([contact(7, 'vip@example.com')])),
    getSiteSegmentErasurePreviewsGetMockHandler({ active: false, count: 29 }),
    http.post<{ workspaceId: string; segmentId: string }, SiteStartSegmentErasureInput>(
      getSiteSegmentErasuresCreateUrl(':workspaceId', ':segmentId'),
      async ({ request }) => {
        const { confirmedCount } = await request.json()
        counts.push(confirmedCount)
        return HttpResponse.json({ active: false, count: 30 })
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<SegmentDetailPage />, CONTACTS)
  await screen.getByPlaceholder('Search by name or email').fill('vip')
  await expect.poll(() => router.state.location.search).toEqual({ tab: 'contacts', search: 'vip' })
  await screen.getByRole('button', { name: 'Segment actions' }).click()
  await screen.getByRole('menuitem', { name: 'Erase contacts' }).click()

  const dialog = screen.getByRole('dialog')
  const submit = dialog.getByRole('button', { name: 'Start erasure' })
  const count = dialog.getByRole('textbox', { name: 'Contact count' })
  await expect.element(dialog.getByText(/29 contacts/)).toBeVisible()
  await expectAccessible()
  await count.fill('1')
  await expect.element(submit).toBeDisabled()
  await count.fill('29')
  await submit.click()

  await expect.element(dialog.getByText(/30 contacts/)).toBeVisible()
  await expect.element(submit).toBeDisabled()
  expect(counts).toEqual([29])
})

test('stops the active erasure and displays its final counts', async () => {
  const requests: string[] = []
  let job: SiteContactErasure = {
    id: testId(9),
    progressState: 'running',
    total: 30,
    erased: 1,
    kept: 0,
  }
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:erase'] })]),
    SEGMENT,
    getSiteSegmentContactsListMockHandler(NO_CONTACTS),
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentErasurePreviewsGetUrl(':workspaceId', ':segmentId'),
      () =>
        HttpResponse.json({ active: job.progressState !== 'stopped', count: 30 - job.erased, job }),
    ),
    http.post<{ workspaceId: string; erasureId: string }>(
      getSiteContactErasuresStopUrl(':workspaceId', ':erasureId'),
      ({ params }) => {
        requests.push(params.erasureId)
        job = { ...job, progressState: 'stopping' }
        return HttpResponse.json(job)
      },
    ),
  )
  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)

  await screen.getByRole('button', { name: 'Stop erasure' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText('VIP customers', { exact: true })).toBeVisible()
  await expect.element(dialog.getByText(/current batch will finish/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Stop erasure' }).click()

  await expect.element(screen.getByText(/Stopping erasure/)).toBeVisible()
  await screen.getByRole('button', { name: 'Segment actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Erase contacts' })).toBeDisabled()
  expect(requests).toEqual([testId(9)])

  job = { ...job, progressState: 'stopped', erased: 25, kept: 5 }
  await expect
    .element(screen.getByText('Erasure stopped. 25 erased and 5 kept out of 30.'), {
      timeout: 5_000,
    })
    .toBeVisible()
  await expect.element(screen.getByRole('menuitem', { name: 'Erase contacts' })).toBeEnabled()
})

test('lists the versions of the segment newest first, with their conditions, and marks the latest', async () => {
  const first: SiteSegmentResource['condition'] = and({
    kind: 'tag',
    name: 'newsletter',
    operator: 'has',
  })
  const second: SiteSegmentResource['condition'] = and({
    kind: 'tag',
    name: 'vip',
    operator: 'has',
  })
  worker.use(
    getSiteSegmentsGetMockHandler({ ...SEGMENT_BODY, condition: second, version: 2 }),
    getSiteSegmentContactsListMockHandler(NO_CONTACTS),
    getSiteSegmentVersionsListMockHandler({
      items: [
        version(2, {
          condition: second,
          author: {
            kind: 'user',
            user: { id: testId(3), name: 'Ann Lee' },
            firstWriteAt: '2026-02-01T00:00:00Z',
            lastWriteAt: '2026-02-01T00:00:00Z',
          },
        }),
        version(1, { condition: first }),
      ],
      page: 1,
      pageSize: 10,
      totalItems: 2,
      totalPages: 1,
    }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)
  await screen.getByRole('tab', { name: 'Versions' }).click()

  const latest = screen.getByRole('row', { name: /Has tag "vip"/ })
  const earlier = screen.getByRole('row', { name: /Has tag "newsletter"/ })
  await expect.element(latest.getByText('Latest')).toBeVisible()
  await expect.element(latest.getByText('Ann Lee', { exact: false })).toBeVisible()
  await expect.element(earlier.getByText('Latest')).not.toBeInTheDocument()
})

test('lists where the segment is used, each linked and with the version it pinned', async () => {
  worker.use(
    SEGMENT,
    getSiteSegmentContactsListMockHandler(NO_CONTACTS),
    getSiteSegmentUsesListMockHandler({
      items: [
        {
          id: testId(5),
          kind: 'broadcast',
          name: 'Spring sale',
          channel: 'sms',
          segmentVersion: 1,
        },
        {
          id: testId(8),
          kind: 'onsiteForm',
          name: 'Footer form',
          channel: null,
          segmentVersion: 1,
        },
      ],
    }),
  )

  const { screen } = await renderWithRouter(<SegmentDetailPage />, MOUNT)
  await screen.getByRole('tab', { name: 'Used by' }).click()

  await expect
    .element(screen.getByRole('link', { name: 'Spring sale' }))
    .toHaveAttribute('href', `/workspaces/101/sms-broadcasts/${testId(5)}/report`)
  await expect
    .element(screen.getByRole('link', { name: 'Footer form' }))
    .toHaveAttribute('href', `/workspaces/101/onsite-forms/${testId(8)}`)
})
