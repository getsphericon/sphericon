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
import { getSiteSegmentsGetUrl } from '../../../generated/site-orval/site-segments/site-segments.ts'
import { Route as emailReportRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  broadcastSummary,
  MAILBOX_PROVIDER_ROWS,
  openFigure,
  testId,
  TIMESTAMPS,
} from '../../../test/payloads.ts'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { formatDate, formatDateTime, formatLocalTime } from '../../../utils/datetime.ts'
import { EmailBroadcastReportPage } from './report.tsx'

const REPORT_ROUTE = routeMount(emailReportRoute, {
  workspaceId: '101',
  broadcastId: testId(5),
})

const STATS = {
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
  revenue: { reportingCurrency: 'USD', orders: 11, amount: 4550 },
  revenuePerRecipient: {
    reportingCurrency: 'USD',
    amount: 4550,
    trackedMessages: 4,
    value: 1137.5,
    creditClosesAt: '2026-01-06T00:00:00Z',
  },
  mailboxProviders: [],
}

const BROADCAST = {
  id: testId(5),
  name: 'Big news',
  segmentId: null,
  segmentVersion: null,
  content: { channel: 'email', subject: 'Read this', body: '<p></p>' },
  sendState: 'sent',
  stats: STATS,
}

test('reports delivery and engagement rates against their respective totals', async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(BROADCAST),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Big news')).toBeInTheDocument()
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

// From the unsubscribe count to the people who unsubscribed (ADR 0213): the Activity page shows the
// Broadcast's email unsubscribes.
test('links its unsubscribe count to its email unsubscribes on the Activity page', async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(BROADCAST),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          content: { ...BROADCAST.content, subject: 'Big news: read this' },
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Big news')).toBeInTheDocument()
  await expect.element(screen.getByText(/^Subject:/)).not.toBeInTheDocument()
})

// Why recipients were skipped and what their sends wait for are lines under those figures.
// A draft is edited from its Channel's page (ADR 0210); one past draft, or archived, shows what it sends instead.
test('a draft links to its edit page and offers no preview', async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ ...BROADCAST, sendState: 'draft' }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('link', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(5)}/edit`)
  await expect.element(screen.getByRole('button', { name: 'Preview' })).not.toBeInTheDocument()
})

test('a sent email broadcast previews its sender, subject and body', async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          content: {
            channel: 'email',
            subject: 'Read this',
            fromName: 'Team',
            fromEmail: 'team@example.com',
            body: '<p>Hello</p>',
            doc: null,
          },
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Preview' }).click()
  const dialog = screen.getByRole('dialog', { name: 'What this broadcast sends' })
  await expect.element(dialog.getByText('From: Team <team@example.com>')).toBeVisible()
  await expect.element(dialog.getByText('Subject: Read this')).toBeVisible()
  await expect.element(dialog.getByTitle('The email as sent')).toBeVisible()
  await expectAccessible()
})

test('names why recipients were skipped and what the pending wait for', async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          stats: {
            ...STATS,
            pendingCount: 5,
            skippedByReason: [{ reason: 'suppressed', count: 4 }],
            waitingByCause: [{ cause: 'sending_window', count: 5 }],
          },
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('row', { name: /^Skipped/ }))
    .toHaveTextContent('SkippedSuppressed: 442%of recipients')
  await expect
    .element(screen.getByRole('row', { name: /^Pending/ }))
    .toHaveTextContent('PendingSending window closed: 552.5%of recipients')
})

test('lists the clicked links with their counts', async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(BROADCAST),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          items: [
            { url: 'https://dest.test/a', clicks: 7 },
            { url: 'https://dest.test/b', clicks: 2 },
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

test('shows the hold alert when the broadcast is on hold', async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ ...BROADCAST, sendState: 'sending', holdReason: 'no_integration' }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
  await expect.element(screen.getByText(/No email integration can send it/)).toBeInTheDocument()
})

// Cancel cannot be undone (ADR 0150): the confirmation names how many have not been sent yet and
// that sent mail cannot be recalled, and the toast how many the cancel left unsent.
test('cancels a sending broadcast after a confirmation that names the unsent', async () => {
  const cancelled: unknown[] = []
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          sendState: 'sending',
          stats: { ...STATS, pendingCount: 42 },
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(current),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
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
  const answer = Promise.withResolvers<Response>()
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ ...BROADCAST, sendState: 'scheduled' }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsUnscheduleUrl(':workspaceId', ':broadcastId'),
      async () => answer.promise,
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('button', { name: 'Broadcast actions' }).click()
  await screen.getByRole('menuitem', { name: 'Unschedule' }).click()
  await screen.getByRole('button', { name: 'Broadcast actions' }).click()

  await expect.element(screen.getByRole('menuitem', { name: 'Unschedule' })).toBeDisabled()
  answer.resolve(HttpResponse.json(broadcastSummary({ id: BROADCAST.id, sendState: 'draft' })))
})

// The send can start between the page's read and the click: the refusal says so, and the page reads
// the Broadcast again, so its menu offers Cancel sending.
test('says a broadcast whose sending started meanwhile is no longer scheduled', async () => {
  let current = { ...BROADCAST, sendState: 'scheduled' }
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(current),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          sendState: 'sending',
          holdReason: 'high_bounces',
          revision: 7,
          stats: { ...STATS, sentCount: 200, pendingCount: 42, hardBouncedCount: 12 },
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          sendState: 'cancelled',
          stats: { ...STATS, cancelledCount: 37 },
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          sendState: 'sending',
          schedule: {
            kind: 'localTime',
            date: '2030-05-06',
            time: '10:00',
            startsAt: '2030-05-05T20:00:00Z',
            endsAt: '2030-05-06T22:00:00Z',
          },
          progress: { processedCount: 120, remainingCount: 80, limitedBy: 'localTime' },
          stats: {
            ...STATS,
            firstDueAt: '2030-05-05T20:00:00Z',
            lastDueAt: '2030-05-06T22:00:00Z',
            notYetDueCount: 60,
          },
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(
      screen.getByText(
        `Due from ${formatDateTime('2030-05-05T20:00:00Z', 'en')} to ${formatDateTime('2030-05-06T22:00:00Z', 'en')}`,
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

test("says a scheduled local time is the Recipient's own, and shows no span before it is frozen", async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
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
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(BROADCAST),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          stats: { ...STATS, revenue: { reportingCurrency: null, orders: 0, amount: 0 } },
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Big news')).toBeInTheDocument()
  await expect.element(screen.getByText('Orders', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Revenue', { exact: true })).not.toBeInTheDocument()
})

test('names the segment a scheduled broadcast pinned, archived since, with the pinned condition and the newer version', async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          sendState: 'scheduled',
          segmentId: testId(7),
          segmentVersion: 1,
        }),
    ),
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () =>
        HttpResponse.json({
          id: testId(7),
          name: 'Renewal audience',
          version: 3,
          condition: { kind: 'group', combinator: 'and', entries: [] },
          archivedAt: '2026-10-01T00:00:00Z',
          createdAt: '2026-09-01T00:00:00Z',
          updatedAt: '2026-10-01T00:00:00Z',
        }),
    ),
    http.get<{ workspaceId: string; segmentId: string; number: string }>(
      '/site/workspaces/:workspaceId/segments/:segmentId/versions/:number',
      () =>
        HttpResponse.json({
          number: 1,
          condition: {
            kind: 'group',
            combinator: 'and',
            entries: [{ kind: 'tag', name: 'renewal-due', operator: 'has' }],
          },
          author: null,
          createdAt: '2026-09-01T00:00:00Z',
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          sendState: 'draft',
          segmentId: testId(7),
          segmentVersion: null,
        }),
    ),
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () =>
        HttpResponse.json({
          id: testId(7),
          name: 'Renewal audience',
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
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Conditions: Has tag "latest-tag"')).toBeInTheDocument()
  await expect.element(screen.getByText(/has changed since/)).not.toBeInTheDocument()
})

test('splits the messages by mailbox provider, a dash where the provider reports no complaints', async () => {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...BROADCAST,
          stats: { ...STATS, mailboxProviders: MAILBOX_PROVIDER_ROWS },
        }),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(BROADCAST),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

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
  let current: Record<string, unknown> = { ...BROADCAST, archivedAt: null }
  const calls: string[] = []
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(current),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsArchiveUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        calls.push(`archive ${params.broadcastId}`)
        current = { ...current, archivedAt: TIMESTAMPS.updatedAt }
        return HttpResponse.json(current)
      },
    ),
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsUnarchiveUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        calls.push(`restore ${params.broadcastId}`)
        current = { ...current, archivedAt: null }
        return HttpResponse.json(current)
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
