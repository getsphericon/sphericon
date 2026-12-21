import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteBroadcastsListUrl,
  getSiteBroadcastsArchiveUrl,
  getSiteBroadcastsUnarchiveUrl,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { formatDate, formatLocalTime, formatRelative } from '../../utils/datetime.ts'
import { BroadcastsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(broadcastsRoute, { workspaceId: '101' })
const LIST_REQUEST = 'GET /site/workspaces/101/broadcasts?page=1&pageSize=10'
const ARCHIVED_ROUTE = withSearch(LIST_ROUTE, { archived: 'true' })

// The audience is counted when the send is planned: a draft and a held send have no count yet.
const UNCOUNTED = { recipientsTotal: 0, sentCount: 0, clickRate: 0 }
const STATS = { recipientsTotal: 120, sentCount: 120, clickRate: 0.12 }
const DRAFT = {
  ...TIMESTAMPS,
  id: testId(1),
  name: 'Spring launch',
  channel: 'email',
  sendState: 'draft',
  stats: UNCOUNTED,
}
const HELD = {
  ...TIMESTAMPS,
  id: testId(2),
  name: 'Autumn digest',
  channel: 'email',
  sendState: 'sending',
  holdReason: 'unverified_domain',
  stats: UNCOUNTED,
}

test('lists broadcasts with status and hold badge', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([DRAFT, HELD])),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)

  const draft = screen.getByRole('row', { name: /Spring launch/ })
  const held = screen.getByRole('row', { name: /Autumn digest/ })
  await expect.element(draft).toBeInTheDocument()
  await expectAccessible()
  await expect.element(held).toBeInTheDocument()
  await expect.element(draft.getByText('Draft')).toBeInTheDocument()
  await expect.element(held.getByText('Sending', { exact: true })).toBeInTheDocument()
  await expect.element(held.getByText('On hold')).toBeInTheDocument()
})

// A row says when it is about by its state: a draft when it was last edited, a sent one when it
// went out, a failed one when it failed. Recipients are a count once the audience is counted, and
// progress while it sends; the click rate is a sent one's.
test('each row shows when, recipients and click rate by its state', async () => {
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
    .toEqual([null, 'Spring launch', 'Winter recap', 'Flash sale', 'Outage'])
  // The name, Channel, status, when, recipients and click rate of a row; the actions are left out.
  const cells = (index: number) =>
    [...(rows.elements()[index]?.querySelectorAll('td') ?? [])]
      .slice(0, 6)
      .map((td) => td.textContent.trim())
  expect(cells(1)).toEqual([
    'Spring launch',
    'Email',
    'Draft',
    `Edited ${formatRelative(editedAt, 'en')}`,
    '-',
    '-',
  ])
  expect(cells(2)).toEqual([
    'Winter recap',
    'Email',
    'Sent',
    formatRelative(sentAt, 'en'),
    '120',
    '12%',
  ])
  expect(cells(3)).toEqual(['Flash sale', 'Email', 'Sending', '-', '30 of 120', '-'])
  expect(cells(4)).toEqual(['Outage', 'Email', 'Failed', formatRelative(failedAt, 'en'), '-', '-'])
})

// A scheduled Broadcast's row says when it goes: a local time as the Recipient's own, a moment as
// how soon it comes, the instant on hover (ADR 0157).
test("shows a scheduled local time as the recipient's local time and a moment as the moment", async () => {
  const local = {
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

test('Report and Edit link with the broadcast id; Edit is only enabled for drafts', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([DRAFT, HELD])),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Spring launch')).toBeInTheDocument()

  const heldActions = screen
    .getByRole('row', { name: /Autumn digest/ })
    .getByRole('button', { name: 'More actions' })
  await heldActions.click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('data-disabled')
  await heldActions.click()
  await screen
    .getByRole('row', { name: /Spring launch/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(1)}/report`)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(1)}/edit`)
})

// Each Broadcast links to its Channel's pages (ADR 0210): an SMS one to SMS's routes, an email one
// to email's.
test('an SMS broadcast links to its own pages and an email one to its own', async () => {
  const sms = { ...DRAFT, id: testId(3), name: 'Flash sale', channel: 'sms' }
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([DRAFT, sms])),
    ),
  )

  const { screen, router } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  const menu = async (name: RegExp) =>
    screen.getByRole('row', { name }).getByRole('button', { name: 'More actions' }).click()

  await menu(/Flash sale/)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/sms-broadcasts/${testId(3)}/report`)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/sms-broadcasts/${testId(3)}/edit`)
  await menu(/Flash sale/)
  await menu(/Spring launch/)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(1)}/report`)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(1)}/edit`)
  await menu(/Spring launch/)

  await screen
    .getByRole('row', { name: /Flash sale/ })
    .getByText('Flash sale')
    .click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/sms-broadcasts/${testId(3)}/report`)
})

// A Telegram Broadcast links to its own routes too.
test('a Telegram broadcast links to its own pages', async () => {
  const telegram = { ...DRAFT, id: testId(4), name: 'Course news', channel: 'telegram' }
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([telegram])),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  await screen
    .getByRole('row', { name: /Course news/ })
    .getByRole('button', { name: 'More actions' })
    .click()

  await expect
    .element(screen.getByRole('menuitem', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/telegram-broadcasts/${testId(4)}/report`)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/telegram-broadcasts/${testId(4)}/edit`)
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

  await screen
    .getByRole('row', { name: /Spring launch/ })
    .getByRole('button', { name: 'More actions' })
    .click()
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

test('the page in the URL is the page of the broadcasts requested', async () => {
  const pages: (string | null)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      pages.push(new URL(request.url).searchParams.get('page'))
      return HttpResponse.json(page([DRAFT], 25))
    }),
  )

  await renderWithRouter(<BroadcastsListPage />, withSearch(LIST_ROUTE, { page: '2' }))

  await expect.poll(() => pages).toEqual(['2'])
})

test('choosing a page of the broadcasts puts it in the URL', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([DRAFT], 50)),
    ),
  )

  const { screen, router } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Spring launch')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Next page' }).click()

  await expect.poll(() => router.state.location.search).toEqual({ page: 2 })
})

test('a failed archive shows the error toast and keeps the broadcast', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([DRAFT])),
    ),
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsArchiveUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(500),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.element(screen.getByText('Failed to archive broadcast')).toBeInTheDocument()
  await expect.element(screen.getByText('Spring launch')).toBeInTheDocument()
})

const SENT = {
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

test('archiving a sent broadcast calls archive and refreshes the list', async () => {
  const archived: string[] = []
  const listRequests: string[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([SENT]))
    }),
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsArchiveUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        archived.push(params.broadcastId)
        return HttpResponse.json({ ...SENT, archivedAt: '2026-01-01T00:00:00Z' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.poll(() => archived).toEqual([testId(3)])
  await expect.element(screen.getByText('Broadcast archived')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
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

test('a list opened on Channels asks the API for those Channels only', async () => {
  const channels: string[][] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      channels.push(new URL(request.url).searchParams.getAll('channel'))
      return HttpResponse.json(page([DRAFT]))
    }),
  )

  const { screen } = await renderWithRouter(
    <BroadcastsListPage />,
    withSearch(LIST_ROUTE, { channel: JSON.stringify(['sms']) }),
  )

  await expect.element(screen.getByText('Spring launch')).toBeInTheDocument()
  expect(channels).toEqual([['sms']])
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
