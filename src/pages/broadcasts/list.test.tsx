import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteBroadcastsListUrl,
  getSiteBroadcastsArchiveUrl,
  getSiteBroadcastsUnarchiveUrl,
  getSiteBroadcastsUnscheduleUrl,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { broadcastSummary, SUMMARY_FIGURES, page, testId } from '../../test/payloads.ts'
import { requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { formatDate, formatLocalTime, formatRelative } from '../../utils/datetime.ts'
import { BroadcastsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(broadcastsRoute, { workspaceId: '101' })
const LIST_REQUEST = 'GET /ui/workspaces/101/broadcasts?page=1&pageSize=10'
const ARCHIVED_ROUTE = withSearch(LIST_ROUTE, { archived: 'true' })

// The audience is counted when the send is planned: a draft and a held send have no count yet.
const UNCOUNTED = SUMMARY_FIGURES
const STATS = { ...SUMMARY_FIGURES, recipientsTotal: 120, sentCount: 120, clickRate: 0.12 }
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

// A row says when it is about by its state: a draft when it was last edited, a sent one when it
// went out, a failed one when it failed. Recipients are a count once the audience is counted, and
// progress while it sends; the click rate is a sent one's. Under its name is whom it goes to.
test('each row shows its audience, when, recipients and click rate by its state', async () => {
  const editedAt = '2026-03-01T10:00:00Z'
  const sentAt = '2026-03-02T10:00:00Z'
  const failedAt = '2026-03-03T10:00:00Z'
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(
        page([
          { ...DRAFT, updatedAt: editedAt },
          {
            ...DRAFT,
            id: testId(2),
            name: 'Winter recap',
            segment: SEGMENT,
            sendState: 'sent',
            sentAt,
            stats: STATS,
          },
          {
            ...DRAFT,
            id: testId(3),
            name: 'Flash sale',
            sendState: 'sending',
            stats: { ...STATS, sentCount: 30 },
          },
          { ...DRAFT, id: testId(4), name: 'Outage', sendState: 'failed', failedAt },
        ]),
      ),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)

  const rows = screen.getByRole('row')
  // The header row, then the Broadcasts.
  await expect
    .poll(() => rows.elements().map((tr) => tr.querySelector('td')?.textContent.trim() ?? null))
    .toEqual([
      null,
      'Spring launchNo audience yet',
      'Winter recapAudience: Active learners',
      'Flash saleNo audience yet',
      'OutageNo audience yet',
    ])
  // The name, Channel, status, when, recipients and click rate of a row; the actions are left out.
  const cells = (index: number) =>
    [...(rows.elements()[index]?.querySelectorAll('td') ?? [])]
      .slice(0, 6)
      .map((td) => td.textContent.trim())
  expect(cells(1)).toEqual([
    'Spring launchNo audience yet',
    'Email',
    'Draft',
    `Edited ${formatRelative(editedAt, 'en')}`,
    '-',
    '-',
  ])
  expect(cells(2)).toEqual([
    'Winter recapAudience: Active learners',
    'Email',
    'Sent',
    formatRelative(sentAt, 'en'),
    '120',
    '12%',
  ])
  expect(cells(3)).toEqual(['Flash saleNo audience yet', 'Email', 'Sending', '-', '30 of 120', '-'])
  expect(cells(4)).toEqual([
    'OutageNo audience yet',
    'Email',
    'Failed',
    formatRelative(failedAt, 'en'),
    '-',
    '-',
  ])
})

// A scheduled Broadcast's row says when it goes: a local time as the Recipient's own, a moment as
// how soon it comes, the instant on hover (ADR 0157).
test("shows a scheduled local time as the recipient's local time and a moment as the moment", async () => {
  const local = {
    ...DRAFT,
    id: testId(3),
    name: 'Local launch',
    channel: 'email',
    sendState: 'scheduled',
    stats: STATS,
    schedule: {
      kind: 'localTime',
      date: '2030-05-06',
      time: '10:00',
      startsAt: '2030-05-05T20:00:00Z',
      endsAt: '2030-05-06T22:00:00Z',
    },
  }
  const moment = {
    ...local,
    id: testId(4),
    name: 'Moment launch',
    schedule: { kind: 'moment', at: '2030-05-06T07:08:00Z' },
  }
  const sending = { ...local, id: testId(5), name: 'Sending launch', sendState: 'sending' }
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([local, moment, sending])),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)

  await expect
    .element(
      screen
        .getByRole('row', { name: /Local launch/ })
        .getByText(
          `${formatDate('2030-05-06', 'en')}, ${formatLocalTime('10:00', 'en')} recipient's local time`,
        ),
    )
    .toBeInTheDocument()
  // Its Recipients are sent at their own times while it sends, so the label stays.
  await expect
    .element(
      screen
        .getByRole('row', { name: /Sending launch/ })
        .getByText(
          `${formatDate('2030-05-06', 'en')}, ${formatLocalTime('10:00', 'en')} recipient's local time`,
        ),
    )
    .toBeInTheDocument()
  await expect
    .element(
      screen
        .getByRole('row', { name: /Moment launch/ })
        .getByText(formatRelative('2030-05-06T07:08:00Z', 'en')),
    )
    .toBeInTheDocument()
})

test('a held broadcast says so, Report and Edit link with the broadcast id, and Edit is only enabled for drafts', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([DRAFT, HELD])),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  await expect
    .element(screen.getByRole('row', { name: /Autumn digest/ }).getByText('On hold'))
    .toBeInTheDocument()
  await expectAccessible()

  const heldActions = rowActions(screen, /Autumn digest/)
  await heldActions.click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('data-disabled')
  await heldActions.click()
  await rowActions(screen, /Spring launch/).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(1)}/report`)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(1)}/edit`)
})

// Each Broadcast links to its Channel's pages (ADR 0210).
test('each broadcast links to the pages of its own Channel', async () => {
  const sms = { ...DRAFT, id: testId(3), name: 'Flash sale', channel: 'sms' }
  const telegram = { ...DRAFT, id: testId(4), name: 'Course news', channel: 'telegram' }
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([DRAFT, sms, telegram])),
    ),
  )

  const { screen, router } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)

  await rowActions(screen, /Flash sale/).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/sms-broadcasts/${testId(3)}/report`)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/sms-broadcasts/${testId(3)}/edit`)
  await rowActions(screen, /Flash sale/).click()
  await rowActions(screen, /Spring launch/).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(1)}/report`)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(1)}/edit`)
  await rowActions(screen, /Spring launch/).click()
  await rowActions(screen, /Course news/).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/telegram-broadcasts/${testId(4)}/report`)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/telegram-broadcasts/${testId(4)}/edit`)
  await rowActions(screen, /Course news/).click()

  await screen
    .getByRole('row', { name: /Flash sale/ })
    .getByText('Flash sale')
    .click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/sms-broadcasts/${testId(3)}/report`)
})

test('a draft has no Delete: archiving it calls archive and refreshes the list', async () => {
  const archived: string[] = []
  const listRequests: string[] = []
  let listed = [DRAFT, HELD]
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page(listed, 2))
    }),
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsArchiveUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        archived.push(params.broadcastId)
        listed = [HELD]
        return HttpResponse.json({ ...DRAFT, archivedAt: '2026-01-01T00:00:00Z' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Spring launch')).toBeInTheDocument()

  await rowActions(screen, /Spring launch/).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Delete' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.poll(() => archived).toEqual([testId(1)])
  await expect.element(screen.getByText('Broadcast archived')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.element(screen.getByText('Spring launch')).not.toBeInTheDocument()
})

test('a sending broadcast is work in flight and offers no Archive', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([HELD])),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()

  await expect.element(screen.getByRole('menuitem', { name: 'Report' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Archive' })).not.toBeInTheDocument()
})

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

const SENT = {
  ...DRAFT,
  id: testId(3),
  name: 'Winter recap',
  channel: 'email',
  sendState: 'sent',
  stats: STATS,
}

test('the archived filter lists archived broadcasts and restores one', async () => {
  const flags: (string | null)[] = []
  const restored: string[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      flags.push(new URL(request.url).searchParams.get('archived'))
      return HttpResponse.json(page([{ ...SENT, archivedAt: '2026-01-01T00:00:00Z' }]))
    }),
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsUnarchiveUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        restored.push(params.broadcastId)
        return HttpResponse.json(SENT)
      },
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, ARCHIVED_ROUTE)
  await expect.poll(() => flags).toEqual(['true'])

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()

  await expect.poll(() => restored).toEqual([testId(3)])
  await expect.element(screen.getByText('Broadcast restored')).toBeInTheDocument()
})

test('each broadcast shows its Channel, and the list filters by Channels through the URL', async () => {
  const channels: string[][] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      channels.push(new URL(request.url).searchParams.getAll('channel'))
      return HttpResponse.json(page([DRAFT]))
    }),
  )

  const { screen, router } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  await expect.element(screen.getByRole('cell', { name: 'Email' })).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Channel', exact: true }).click()
  await screen.getByRole('checkbox', { name: 'Email' }).click()

  // The Channel replaces the entry it was picked on, and the list is asked for it anew.
  await expect.poll(() => router.state.location.search).toEqual({ channel: ['email'] })
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  await expect.poll(() => channels).toEqual([[], ['email']])
})

// The name search goes to the URL a moment after the last keystroke, trimmed, and the list asks the
// API for it.
test('typing a name puts it in the URL and asks the API for it', async () => {
  const names: (string | null)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      names.push(new URL(request.url).searchParams.get('search'))
      return HttpResponse.json(page([DRAFT]))
    }),
  )

  const { screen, router } = await renderWithRouter(
    <BroadcastsListPage />,
    withSearch(LIST_ROUTE, { page: '2' }),
  )
  await screen.getByRole('textbox', { name: 'Search by name' }).fill(' spring ')

  await expect.poll(() => router.state.location.search).toEqual({ search: 'spring' })
  await expect.poll(() => names.at(-1)).toBe('spring')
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

// A cancelled broadcast says in the list how many it left unsent (ADR 0150).
test('a cancelled broadcast shows how many it left unsent', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(
        page([
          {
            ...HELD,
            sendState: 'cancelled',
            holdReason: null,
            stats: { ...STATS, cancelledCount: 12 },
          },
        ]),
      ),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)

  const table = screen.getByRole('table')
  await expect.element(table.getByText('Cancelled', { exact: true })).toBeInTheDocument()
  await expect.element(table.getByText('12 not sent')).toBeInTheDocument()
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
