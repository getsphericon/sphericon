import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import type { RevisionInput } from '../../../generated/site-orval/models.ts'
import {
  getSiteEmailBroadcastsGetUrl,
  getSiteBroadcastLinksListUrl,
  getSiteBroadcastsCancelUrl,
  getSiteBroadcastsUnscheduleUrl,
  getSiteBroadcastsContinueUrl,
  getSiteBroadcastsArchiveUrl,
  getSiteBroadcastsUnarchiveUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteSegmentVersionsGetMockHandler } from '../../../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteSegmentsGetUrl } from '../../../generated/site-orval/site-segments/site-segments.ts'
import { getSiteUserGetMeQueryKey } from '../../../generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as emailReportRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailBroadcast,
  EMAIL_BROADCAST_FIGURES,
  broadcastSummary,
  MAILBOX_PROVIDER_ROWS,
  openFigure,
  siteUser,
  testId,
  TIMESTAMPS,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import {
  browserTimeZone,
  formatDate,
  formatDateTime,
  formatLocalTime,
} from '../../../utils/datetime.ts'
import { EmailBroadcastReportPage } from './report.tsx'

const REPORT_ROUTE = routeMount(emailReportRoute, {
  workspaceId: '101',
  broadcastId: testId(5),
})

const STATS = {
  ...EMAIL_BROADCAST_FIGURES,
  recipientsTotal: 200,
  sentCount: 190,
  skippedCount: 4,
  skippedByReason: [],
  waitingByCause: [],
  pendingCount: 0,
  cancelledCount: 0,
  openedCount: openFigure(80),
  machineOpenedCount: openFigure(17),
  clickedCount: 20,
  untrackedCount: 12,
  unsubscribedCount: 3,
  failedCount: 10,
  deliveredCount: 171,
  bouncedCount: 13,
  hardBouncedCount: 11,
  complainedCount: 6,
  capturedCount: 9,
  deliveryRate: 0.95,
  openRate: openFigure(0.5),
  clickRate: 0.125,
  clickToOpenRate: openFigure(0.25),
  unsubscribeRate: 0.015,
  failureRate: 0.05,
  revenue: { reportingCurrency: 'USD', orders: 11, amount: '45.50' },
  revenuePerRecipient: {
    reportingCurrency: 'USD',
    amount: '45.50',
    trackedMessages: 4,
    value: 11.375,
    creditClosesAt: '2026-01-06T00:00:00Z',
  },
  mailboxProviders: [],
  results: [],
  variants: [],
}

const BROADCAST = {
  ...emailBroadcast(),
  id: testId(5),
  name: 'Big news',
  segmentId: null,
  segmentVersion: null,
  fromEmail: '',
  testEndsAt: null,
  winnerVariantId: null,
  variants: [{ ...emailBroadcast().variants[0], subject: 'Read this' }],
  sendState: 'sent',
  stats: STATS,
}

// The report's two reads: the Broadcast, a getter for one the test changes, and no clicked links.
function serve(broadcast: object | (() => object) = BROADCAST) {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(typeof broadcast === 'function' ? broadcast() : broadcast),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )
}

test('reports delivery and engagement rates against their respective totals', async () => {
  serve()

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Big news' })).toBeInTheDocument()
  await expect.element(screen.getByRole('definition').getByText('Read this')).toBeInTheDocument()
  await expect.element(screen.getByText('of 200 recipients')).toBeVisible()
  // A headline card is named by its label: the table's Sent row repeats the Sent card's rate, and
  // the open and click cards share their base.
  const card = (name: string) => screen.getByRole('article', { name, exact: true })
  await expect.element(card('Sent').getByText('95%')).toBeVisible()
  await expect.element(card('Open rate').getByText('of 178 tracked sent')).toBeVisible()
  await expect.element(card('Click rate').getByText('of 178 tracked sent')).toBeVisible()
  await expect.element(screen.getByText('of 190 sent')).toBeVisible()
  await expectAccessible()

  const row = (name: string) => screen.getByRole('row', { name: new RegExp(`^${name}`) })
  await expect.element(row('Recipients')).toHaveTextContent('Recipients200')
  await expect.element(row('Sent')).toHaveTextContent('Sent19095%of recipients')
  await expect.element(row('Delivered')).toHaveTextContent('Delivered17190%of sent')
  await expect.element(row('Bounced')).toHaveTextContent('Bounced136.84%of sent')
  await expect
    .element(row('Spam complaints'))
    .toHaveTextContent('Spam complaints63.51%of delivered')
  await expect
    .element(row('Captured, not delivered'))
    .toHaveTextContent('Captured, not delivered94.74%of sent')
  await expect.element(row('Untracked')).toHaveTextContent('Untracked126.32%of sent')
  await expect.element(row('Clicked')).toHaveTextContent('Clicked2012.5%of tracked sent')
  // An open figure carries its low confidence in the count and in the share; the machine opens
  // are a line under the opened count.
  await expect
    .element(row('Click-to-open'))
    .toHaveTextContent('Click-to-open-25% Low confidenceof opened')
  await expect
    .element(row('Opened'))
    .toHaveTextContent(
      'OpenedMachine opens 17 Low confidence' +
        '80 Low confidence50% Low confidenceof tracked sent',
    )
  await expect.element(screen.getByText('Machine opens', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Sending is on hold')).not.toBeInTheDocument()
})

// Every Result of the list, its count and its share of the tracked messages (ADR 0404).
test('reports every Result after a click with its count and rate', async () => {
  serve({
    ...BROADCAST,
    stats: {
      ...STATS,
      results: [
        { resultId: testId(61), name: 'Trial started', count: 21, rate: 0.1, counting: null },
        { resultId: testId(62), name: 'Call booked', count: 0, rate: 0, counting: null },
      ],
    },
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Results after a click')).toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /^Trial started/ }))
    .toHaveTextContent('Trial started2110%of tracked sent')
  await expect
    .element(screen.getByRole('row', { name: /^Call booked/ }))
    .toHaveTextContent('Call booked00%of tracked sent')
  await expect.element(screen.getByRole('link', { name: 'Add Result' })).not.toBeInTheDocument()
})

test('a Result still being counted over the past says how far it is', async () => {
  serve({
    ...BROADCAST,
    stats: {
      ...STATS,
      results: [{ resultId: testId(61), name: 'Trial started', count: 3, rate: 0, counting: 0.5 }],
    },
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(
      screen.getByRole('row', { name: /^Trial started/ }).getByText('Still being counted, 50%'),
    )
    .toBeVisible()
})

test('with an empty Results list invites who may change it to add one', async () => {
  serve()
  worker.use(
    getSiteWorkspacesListMockHandler([workspacePayload({ permissions: ['results:manage'] })]),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('link', { name: 'Add Result' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/results/new')
  await expect.element(screen.getByText('Results after a click')).not.toBeInTheDocument()
})

// From the unsubscribe count to the people who unsubscribed (ADR 0213): the Activity page shows the
// Broadcast's email unsubscribes.
test('links its unsubscribe count to its email unsubscribes on the Activity page', async () => {
  serve()

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  const link = screen.getByRole('row', { name: /^Unsubscribed/ }).getByRole('link', { name: '3' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toEqual({
    path: '/workspaces/101/activity',
    search: { action: 'email.unsubscribed', broadcastId: testId(5) },
  })
})

// The subject is left out where it only repeats the name above it.
test('leaves out a subject that starts with the name', async () => {
  serve({
    ...BROADCAST,
    variants: [{ ...BROADCAST.variants[0], subject: 'Big news: read this' }],
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Big news' })).toBeInTheDocument()
  await expect.element(screen.getByText(/^Subject:/)).not.toBeInTheDocument()
})

// A draft is edited from its Channel's page (ADR 0210); one past draft, or archived, shows what it sends instead.
test('a draft links to its edit page and offers no preview', async () => {
  serve({ ...BROADCAST, sendState: 'draft' })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('link', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(5)}/edit`)
  await expect.element(screen.getByRole('button', { name: 'Preview' })).not.toBeInTheDocument()
})

test('a sent email broadcast previews its sender, subject and body', async () => {
  serve({
    ...BROADCAST,
    fromEmail: 'team@example.com',
    variants: [
      {
        ...BROADCAST.variants[0],
        fromName: 'Team',
        body: '<p>Hello</p>',
        doc: null,
      },
    ],
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('button', { name: 'Preview' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Preview' }).click()
  const dialog = screen.getByRole('dialog', { name: 'What this broadcast sends' })
  await expect.element(dialog.getByText('From: Team <team@example.com>')).toBeVisible()
  await expect.element(dialog.getByText('Subject: Read this')).toBeVisible()
  await expect.element(dialog.getByTitle('The email as sent')).toBeVisible()
  await expectAccessible()
})

// Why recipients were skipped and what their sends wait for are lines under those figures.
test('names why recipients were skipped and what the pending wait for', async () => {
  serve({
    ...BROADCAST,
    stats: {
      ...STATS,
      pendingCount: 5,
      skippedByReason: [{ reason: 'suppressed', count: 4 }],
      waitingByCause: [{ cause: 'sending_window', count: 5 }],
    },
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('row', { name: /^Skipped/ }))
    .toHaveTextContent('SkippedSuppressed: 442%of recipients')
  await expect
    .element(screen.getByRole('row', { name: /^Pending/ }))
    .toHaveTextContent('PendingSending window closed: 552.5%of recipients')
})

test('lists the clicked links with their counts', async () => {
  serve()
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          items: [
            { url: 'https://dest.test/a', clicks: 7, results: [] },
            { url: 'https://dest.test/b', clicks: 2, results: [] },
          ],
        }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('tab', { name: 'Clicked links' }).click()
  await expect.element(screen.getByText('https://dest.test/a')).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByText('7', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('https://dest.test/b')).toBeInTheDocument()
})

test('gives each Result a column of the links table, which scrolls with the link in view', async () => {
  const results = Array.from({ length: 20 }, (_, index) => ({
    resultId: testId(100 + index),
    name: `Result ${index + 1}`,
    count: index,
    rate: 0,
    counting: null,
  }))
  serve({ ...BROADCAST, stats: { ...STATS, results } })
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          items: [
            {
              url: 'https://dest.test/a',
              clicks: 7,
              results: [{ resultId: testId(119), count: 31 }],
            },
          ],
        }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('tab', { name: 'Clicked links' }).click()
  // A header cell of the grid has no scope, which Vitest's locators read as a cell.
  const last = screen.getByRole('cell', { name: 'Result 20', exact: true })
  await expect.element(last).toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: '31', exact: true })).toBeInTheDocument()
  // The first Result has nothing after a click of this link.
  await expect
    .element(screen.getByRole('cell', { name: '0', exact: true }).first())
    .toBeInTheDocument()
  await expectAccessible()

  const link = screen.getByRole('cell', { name: 'https://dest.test/a' })
  const before = link.element().getBoundingClientRect().left
  last.element().scrollIntoView({ inline: 'end', block: 'nearest' })
  // The table scrolled sideways to its last column, and the link's cell did not move with it.
  await expect.poll(() => scrolledBy(link.element())).toBeGreaterThan(0)
  expect(link.element().getBoundingClientRect().left).toBeCloseTo(before, 0)
})

test('says what a share of a Result is of, and marks a count still being made', async () => {
  const results = [{ resultId: testId(1), name: 'Demo', count: 2, rate: 0.01, counting: 0.4 }]
  serve({ ...BROADCAST, stats: { ...STATS, results } })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByText(/The share is of messages with at least one Result\./))
    .toBeVisible()
  await screen.getByRole('tab', { name: 'Clicked links' }).click()
  await expect
    .element(screen.getByRole('cell', { name: /^Demo ?Still being counted, 40%$/ }))
    .toBeVisible()
  await expectAccessible()
})

// scrolledBy is how far the nearest ancestor that scrolls sideways has been scrolled.
function scrolledBy(element: Element): number {
  for (let node = element.parentElement; node; node = node.parentElement) {
    if (node.scrollLeft > 0) {
      return node.scrollLeft
    }
  }
  return 0
}

test('shows the hold alert when the broadcast is on hold', async () => {
  serve({ ...BROADCAST, sendState: 'sending', holdReason: 'no_integration' })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
  await expect.element(screen.getByText(/No email sender can send it/)).toBeInTheDocument()
})

// Cancel cannot be undone (ADR 0150): the confirmation names how many have not been sent yet and
// that sent mail cannot be recalled, and the toast how many the cancel left unsent.
test('cancels a sending broadcast after a confirmation that names the unsent', async () => {
  const cancelled: unknown[] = []
  serve({
    ...BROADCAST,
    sendState: 'sending',
    stats: { ...STATS, pendingCount: 42 },
  })
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsCancelUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        cancelled.push(params.broadcastId)
        return HttpResponse.json(
          broadcastSummary({ id: BROADCAST.id, sendState: 'cancelled', unsent: 41 }),
        )
      },
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('button', { name: 'Broadcast actions' }).click()
  await screen.getByRole('menuitem', { name: 'Cancel sending' }).click()
  const dialog = screen.getByRole('dialog')
  await expect
    .element(dialog.getByText(/42 recipients have not been sent it yet.*cannot be recalled/))
    .toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel broadcast' }).click()

  await expect.poll(() => cancelled).toEqual([testId(5)])
  await expect
    .element(screen.getByText('Broadcast cancelled: 41 recipients left unsent'))
    .toBeInTheDocument()
})

test('unschedules a scheduled broadcast from the actions menu', async () => {
  let current = { ...BROADCAST, sendState: 'scheduled' }
  serve(() => current)
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsUnscheduleUrl(':workspaceId', ':broadcastId'),
      () => {
        current = { ...current, sendState: 'draft' }
        return HttpResponse.json(broadcastSummary({ id: BROADCAST.id, sendState: 'draft' }))
      },
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('button', { name: 'Broadcast actions' }).click()
  await screen.getByRole('menuitem', { name: 'Unschedule' }).click()

  await expect
    .element(
      screen.getByText('The broadcast is a draft again and will not be sent at its scheduled time'),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Edit' })).toBeInTheDocument()
})

// A second Unschedule while the first is in flight would be refused as if the send had started.
test('offers no second Unschedule while the first is in flight', async () => {
  const gate = requestGate()
  serve({ ...BROADCAST, sendState: 'scheduled' })
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsUnscheduleUrl(':workspaceId', ':broadcastId'),
      async () => {
        await gate.hold()
        return HttpResponse.json(broadcastSummary({ id: BROADCAST.id, sendState: 'draft' }))
      },
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('button', { name: 'Broadcast actions' }).click()
  await screen.getByRole('menuitem', { name: 'Unschedule' }).click()
  await screen.getByRole('button', { name: 'Broadcast actions' }).click()

  await expect.element(screen.getByRole('menuitem', { name: 'Unschedule' })).toBeDisabled()
  gate.release()
})

// The send can start between the page's read and the click: the refusal says so, and the page reads
// the Broadcast again, so its menu offers Cancel sending.
test('says a broadcast whose sending started meanwhile is no longer scheduled', async () => {
  let current = { ...BROADCAST, sendState: 'scheduled' }
  serve(() => current)
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsUnscheduleUrl(':workspaceId', ':broadcastId'),
      () => {
        current = { ...current, sendState: 'sending' }
        return HttpResponse.json(
          { fields: {}, form: 'only scheduled broadcasts can be unscheduled' },
          { status: 409 },
        )
      },
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('button', { name: 'Broadcast actions' }).click()
  await screen.getByRole('menuitem', { name: 'Unschedule' }).click()

  await expect
    .element(screen.getByText('The broadcast is no longer scheduled: its sending may have started'))
    .toBeInTheDocument()
  // The toast lies over the page's header, so it is dismissed before the menu is opened.
  await screen.getByRole('alert').getByRole('button', { name: 'Close' }).click()
  await screen.getByRole('button', { name: 'Broadcast actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Cancel sending' })).toBeInTheDocument()
})

// A Broadcast held for its bounces (ADR 0269) says how many bounced, out of how many sent, and how
// many are left, and a member continues it after a confirmation that names what follows.
test('continues a broadcast held for its bounces after a confirmation', async () => {
  const continued: unknown[] = []
  serve({
    ...BROADCAST,
    sendState: 'sending',
    holdReason: 'high_bounces',
    revision: 7,
    stats: { ...STATS, sentCount: 200, pendingCount: 42, hardBouncedCount: 12 },
  })
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, RevisionInput>(
      getSiteBroadcastsContinueUrl(':workspaceId', ':broadcastId'),
      async ({ params, request }) => {
        continued.push([params.broadcastId, await request.json()])
        return HttpResponse.json(broadcastSummary({ id: BROADCAST.id, sendState: 'sending' }))
      },
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Held for its bounces')).toBeVisible()
  await expect
    .element(
      screen.getByText(/12 of the 200 messages sent bounced hard, and 42 recipients are left/),
    )
    .toBeVisible()
  await screen.getByRole('button', { name: 'Continue sending' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/will not be held for its bounces again/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Continue sending' }).click()

  await expect.poll(() => continued).toEqual([[testId(5), { revision: 7 }]])
  await expect
    .element(screen.getByText('Broadcast continued: the remaining recipients are being sent'))
    .toBeInTheDocument()
})

// A cancelled broadcast shows how many it left unsent, and no Cancel.
test('a cancelled broadcast shows its cancelled figure', async () => {
  serve({
    ...BROADCAST,
    sendState: 'cancelled',
    stats: { ...STATS, cancelledCount: 37 },
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('row', { name: /^Cancelled/ }))
    .toHaveTextContent('Cancelled3718.5%of recipients')
  await expect
    .element(screen.getByRole('button', { name: 'Cancel sending' }))
    .not.toBeInTheDocument()
})

// A Local-time schedule (ADR 0157) reads as the time in each Recipient's zone; once its Recipients
// are frozen, the report says when the first and the last are due, and while it sends, how many are
// not yet due.
test('shows a local-time schedule, the span of its due moments and the Recipients not yet due', async () => {
  serve({
    ...BROADCAST,
    sendState: 'sending',
    schedule: {
      kind: 'localTime',
      date: '2030-05-06',
      time: '10:00',
      startsAt: '2030-05-05T20:00:00Z',
      endsAt: '2030-05-06T22:00:00Z',
    },
    progress: {
      processedCount: 120,
      remainingCount: 80,
      estimatedCompletionAt: null,
      resumesAt: null,
      limitedBy: 'localTime',
    },
    stats: {
      ...STATS,
      firstDueAt: '2030-05-05T20:00:00Z',
      lastDueAt: '2030-05-06T22:00:00Z',
      notYetDueCount: 60,
    },
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(
      screen.getByText(
        `Due from ${formatDateTime('2030-05-05T20:00:00Z', 'en')} ${browserTimeZone()} to ${formatDateTime('2030-05-06T22:00:00Z', 'en')} ${browserTimeZone()}`,
      ),
    )
    .toBeInTheDocument()
  await expect
    .element(screen.getByText('60 not yet due: their local time has not come'))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText("Sent at the local time in each recipient's time zone"))
    .toBeInTheDocument()
})

// The report shows a moment in the User's zone and names it (docs/standards/ui.md, "Timestamps"):
// the Broadcast was scheduled on the Workspace's clock, which may be another.
test("names the User's zone beside the span of the due moments and the sent time", async () => {
  serve({
    ...BROADCAST,
    sentAt: '2030-05-07T00:00:00Z',
    stats: { ...STATS, firstDueAt: '2030-05-05T20:00:00Z', lastDueAt: '2030-05-06T22:00:00Z' },
  })

  const { screen, queryClient } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)
  queryClient.setQueryData(getSiteUserGetMeQueryKey(), siteUser({ timezone: 'Asia/Kathmandu' }))

  await expect
    .element(
      screen.getByText(
        'Due from 05/06/2030 1:45:00 AM Asia/Kathmandu to 05/07/2030 3:45:00 AM Asia/Kathmandu',
      ),
    )
    .toBeVisible()
  await expect.element(screen.getByText('Sent 05/07/2030 5:45:00 AM Asia/Kathmandu')).toBeVisible()
})

test("says a scheduled local time is the Recipient's own, and shows no span before it is frozen", async () => {
  serve({
    ...BROADCAST,
    sendState: 'scheduled',
    schedule: {
      kind: 'localTime',
      date: '2030-05-06',
      time: '10:00',
      startsAt: '2030-05-05T20:00:00Z',
      endsAt: '2030-05-06T22:00:00Z',
    },
    stats: { ...STATS, firstDueAt: null, lastDueAt: null, notYetDueCount: 0 },
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(
      screen.getByText(
        `Scheduled for ${formatDate('2030-05-06', 'en')}, ${formatLocalTime('10:00', 'en')} recipient's local time`,
      ),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByText(/Due from/)).not.toBeInTheDocument()
})

test('shows the orders, the net revenue and the revenue per recipient credited to the broadcast', async () => {
  serve()

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('row', { name: /^Orders/ })).toHaveTextContent('Orders11')
  await expect
    .element(screen.getByRole('row', { name: /^Revenue\s*\$/ }))
    .toHaveTextContent('Revenue$45.50')
  await expect
    .element(screen.getByRole('row', { name: /^Revenue per recipient/ }))
    .toHaveTextContent('Revenue per recipient$11.38')
})

test('shows no orders or revenue until the first order sets the reporting currency', async () => {
  serve({
    ...BROADCAST,
    stats: { ...STATS, revenue: { reportingCurrency: null, orders: 0, amount: '0.00' } },
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Big news' })).toBeInTheDocument()
  await expect.element(screen.getByText('Orders', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Revenue', { exact: true })).not.toBeInTheDocument()
})

test('names the segment a scheduled broadcast pinned, archived since, with the pinned condition and the newer version', async () => {
  serve({
    ...BROADCAST,
    sendState: 'scheduled',
    segmentId: testId(7),
    segmentVersion: 1,
  })
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () =>
        HttpResponse.json({
          id: testId(7),
          name: 'Renewal audience',
          authors: [],
          revision: 3,
          version: 3,
          condition: { kind: 'group', combinator: 'and', entries: [] },
          archivedAt: '2026-10-01T00:00:00Z',
          createdAt: '2026-09-01T00:00:00Z',
          updatedAt: '2026-10-01T00:00:00Z',
        }),
    ),
    getSiteSegmentVersionsGetMockHandler({
      number: 1,
      condition: {
        kind: 'group',
        combinator: 'and',
        entries: [{ kind: 'tag', name: 'renewal-due', operator: 'has' }],
      },
      author: null,
      createdAt: '2026-09-01T00:00:00Z',
    }),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Renewal audience' })).toBeInTheDocument()
  await expect.element(screen.getByText('Archived', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Conditions: Has tag "renewal-due"')).toBeInTheDocument()
  await expect
    .element(screen.getByText('The segment has changed since (version 3)'))
    .toBeInTheDocument()
})

test('shows the latest condition of the segment of a draft, with no newer-version mark', async () => {
  serve({
    ...BROADCAST,
    sendState: 'draft',
    segmentId: testId(7),
    segmentVersion: null,
  })
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () =>
        HttpResponse.json({
          id: testId(7),
          name: 'Renewal audience',
          authors: [],
          revision: 3,
          version: 3,
          condition: {
            kind: 'group',
            combinator: 'and',
            entries: [{ kind: 'tag', name: 'latest-tag', operator: 'has' }],
          },
          archivedAt: null,
          createdAt: '2026-09-01T00:00:00Z',
          updatedAt: '2026-10-01T00:00:00Z',
        }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Conditions: Has tag "latest-tag"')).toBeInTheDocument()
  await expect.element(screen.getByText(/has changed since/)).not.toBeInTheDocument()
})

test('splits the messages by mailbox provider, a dash where the provider reports no complaints', async () => {
  serve({
    ...BROADCAST,
    stats: { ...STATS, mailboxProviders: MAILBOX_PROVIDER_ROWS },
  })

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('tab', { name: 'By mailbox provider' }).click()
  await expectAccessible()
  // provider, sent, unconfirmed, delivered, bounced, clicked (each a rate over its counts), complaints, Complaint rate
  await expect
    .element(screen.getByRole('row', { name: /Gmail and Google Workspace/ }))
    .toHaveTextContent('Gmail and Google Workspace2450%1 / 250%1 / 2100%1 / 10-')
  await expect
    .element(screen.getByRole('row', { name: /Yahoo and AOL/ }))
    .toHaveTextContent('Yahoo and AOL10100%1 / 10%0 / 10%0 / 11100%1 / 1')
  await expect.element(screen.getByText(/messages sent in the window/)).not.toBeInTheDocument()
})

test('has no tab by mailbox provider while no message is split by one', async () => {
  serve()

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('tab', { name: 'All figures' })).toBeVisible()
  await expect
    .element(screen.getByRole('tab', { name: 'By mailbox provider' }))
    .not.toBeInTheDocument()
})

test('a broadcast of another Channel at the email report path shows the not-found page', async () => {
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(404, { fields: {}, form: 'Not found' }),
    ),
  )

  await renderApp(REPORT_ROUTE.initialPath)

  await expect.element(browserPage.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

// The page's menu holds what the Broadcast's row offers besides Report and Edit (docs/standards/ui.md,
// "Page header"): Archive of a sent one, which acts at once, and Restore of an archived one.
test('the broadcast actions menu archives a sent broadcast and restores it', async () => {
  const summary = broadcastSummary({ id: BROADCAST.id, name: BROADCAST.name, sendState: 'sent' })
  let current: Record<string, unknown> = { ...BROADCAST, archivedAt: null }
  const calls: string[] = []
  serve(() => current)
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsArchiveUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        calls.push(`archive ${params.broadcastId}`)
        current = { ...current, archivedAt: TIMESTAMPS.updatedAt }
        return HttpResponse.json({ ...summary, archivedAt: TIMESTAMPS.updatedAt })
      },
    ),
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsUnarchiveUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        calls.push(`restore ${params.broadcastId}`)
        current = { ...current, archivedAt: null }
        return HttpResponse.json(summary)
      },
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)
  await screen.getByRole('button', { name: 'Broadcast actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()
  await expect.poll(() => calls).toEqual([`archive ${testId(5)}`])

  // The toast lies over the page's header, so it is dismissed before the menu is opened.
  await screen.getByRole('alert').getByRole('button', { name: 'Close' }).click()
  await screen.getByRole('button', { name: 'Broadcast actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Archive' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()
  await expect.poll(() => calls).toEqual([`archive ${testId(5)}`, `restore ${testId(5)}`])
})
