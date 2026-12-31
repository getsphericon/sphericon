import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { RevisionInput } from '../../../generated/site-orval/models.ts'
import {
  getSiteEmailBroadcastsGetUrl,
  getSiteBroadcastLinksListUrl,
  getSiteBroadcastsCancelUrl,
  getSiteBroadcastsUnscheduleUrl,
  getSiteBroadcastsContinueUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteSegmentVersionsGetMockHandler } from '../../../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteSegmentsGetUrl } from '../../../generated/site-orval/site-segments/site-segments.ts'
import { Route as emailReportRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailBroadcast,
  EMAIL_BROADCAST_FIGURES,
  broadcastSummary,
  openFigure,
  testId,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { formatDate, formatLocalTime } from '../../../utils/datetime.ts'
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
  expect(cancelled).toEqual([])
  await dialog.getByRole('button', { name: 'Cancel broadcast' }).click()

  await expect.poll(() => cancelled).toEqual([testId(5)])
  await expect
    .element(screen.getByText('Broadcast cancelled: 41 recipients left unsent'))
    .toBeInTheDocument()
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
  expect(continued).toEqual([])
  await dialog.getByRole('button', { name: 'Continue sending' }).click()

  await expect.poll(() => continued).toEqual([[testId(5), { revision: 7 }]])
  await expect
    .element(screen.getByText('Broadcast continued: the remaining recipients are being sent'))
    .toBeInTheDocument()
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
