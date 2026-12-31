import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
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
  getSiteSegmentsPreviewUrl,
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
  testId,
  TIMESTAMPS,
  workspace,
  NO_CONTACT_FIELDS,
  page,
} from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SegmentDetailPage } from './detail.tsx'

const MOUNT = routeMount(segmentsDetailRoute, { workspaceId: '101', segmentId: testId(1) })
// The tab of the contacts the Segment matches.
const CONTACTS = withSearch(MOUNT, { tab: 'contacts' })

function version(number: number): SegmentVersionResource {
  return {
    number,
    condition: EMPTY_CONDITION,
    author: null,
    createdAt: '2026-01-01T00:00:00Z',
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
