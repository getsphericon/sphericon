import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteBroadcastLinksList,
  handleSiteBroadcastsCancel,
  handleSiteBroadcastsGet,
  handleSiteSegmentsGet,
} from '../../generated/site/msw.gen.ts'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { MAILBOX_PROVIDER_ROWS, openFigure, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { BroadcastReportPage } from './report.tsx'

const REPORT_ROUTE = routeMount(broadcastsReportRoute, {
  workspaceId: 'TestWs01',
  broadcastId: testId(5),
})

const STATS = {
  recipientsTotal: 200,
  sentCount: 190,
  skippedCount: 4,
  skippedByReason: [],
  waitingByCause: [],
  singleZoneCount: null,
  pendingCount: 0,
  cancelledCount: 0,
  openedCount: openFigure(80),
  machineOpenedCount: openFigure(17),
  eventsRetentionDays: 15,
  clickedCount: 20,
  untrackedCount: 12,
  unsubscribedCount: 3,
  failedCount: 10,
  deliveredCount: 171,
  undeliveredCount: null,
  bouncedCount: 13,
  complainedCount: 6,
  capturedCount: 9,
  deliveryRate: 0.95,
  openRate: openFigure(0.5),
  clickRate: 0.125,
  clickToOpenRate: openFigure(0.25),
  unsubscribeRate: 0.015,
  failureRate: 0.05,
  revenue: { reportingCurrency: 'USD', orders: 11, amount: 4550 },
}

const BROADCAST = {
  id: testId(5),
  name: 'Big news',
  channel: 'email',
  content: { channel: 'email', subject: 'Read this', body: '<p></p>' },
  status: 'sent',
  stats: STATS,
}

test('renders the broadcast header, counters and rates', async () => {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(BROADCAST)),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Low confidence', { exact: true }).first()).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByText('Machine opens', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('17', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Big news')).toBeInTheDocument()
  await expect.element(screen.getByText('Read this')).toBeInTheDocument()
  await expect.element(screen.getByText('Sent', { exact: true }).first()).toBeInTheDocument()
  await expect.element(screen.getByText('200')).toBeInTheDocument()
  await expect.element(screen.getByText('Delivered', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('171')).toBeInTheDocument()
  await expect.element(screen.getByText('Bounced', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('13')).toBeInTheDocument()
  await expect.element(screen.getByText('Complained', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('6', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Captured, not delivered')).toBeInTheDocument()
  await expect.element(screen.getByText('9', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Untracked', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('12', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('95%')).toBeInTheDocument()
  await expect.element(screen.getByText('12.5%')).toBeInTheDocument()
  await expect.element(screen.getByText('Sending is on hold')).not.toBeInTheDocument()
})

test('lists the clicked links with their counts', async () => {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(BROADCAST)),
    handleSiteBroadcastLinksList(() =>
      HttpResponse.json({
        items: [
          { url: 'https://dest.test/a', clicks: 7 },
          { url: 'https://dest.test/b', clicks: 2 },
        ],
      }),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Clicked links')).toBeInTheDocument()
  await expect.element(screen.getByText('https://dest.test/a')).toBeInTheDocument()
  await expect.element(screen.getByText('7', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('https://dest.test/b')).toBeInTheDocument()
})

test('shows the hold alert when the broadcast is on hold', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({ ...BROADCAST, status: 'sending', holdReason: 'no_integration' }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
  await expect.element(screen.getByText(/No email integration can send it/)).toBeInTheDocument()
})

// A bot whose token Telegram refused holds a Telegram broadcast; the report says how to lift it.
test('shows the provider_refused hold of a Telegram broadcast', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...BROADCAST,
        channel: 'telegram',
        content: { channel: 'telegram', text: 'Hi', buttons: [], linkPreview: true },
        status: 'sending',
        holdReason: 'provider_refused',
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
  await expect
    .element(screen.getByText(/refused the integration's credentials.*Save the integration again/))
    .toBeInTheDocument()
})

// Cancel cannot be undone (ADR 0150): the confirmation names how many have not been sent yet and
// that sent mail cannot be recalled, and the toast how many the cancel left unsent.
test('cancels a sending broadcast after a confirmation that names the unsent', async () => {
  const cancelled: unknown[] = []
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({ ...BROADCAST, status: 'sending', stats: { ...STATS, pendingCount: 42 } }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
    handleSiteBroadcastsCancel(({ params }) => {
      cancelled.push(params.id)
      return HttpResponse.json({ ...BROADCAST, status: 'cancelled', unsent: 41 })
    }),
  )
  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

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

// A cancelled broadcast shows how many it left unsent, and no Cancel.
test('a cancelled broadcast shows its cancelled figure', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...BROADCAST,
        status: 'cancelled',
        stats: { ...STATS, cancelledCount: 37 },
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Cancelled', { exact: true }).first()).toBeInTheDocument()
  await expect.element(screen.getByText('37', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Cancel sending' }))
    .not.toBeInTheDocument()
})

test('shows how far a sending broadcast has got', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...BROADCAST,
        status: 'sending',
        progress: { processedCount: 120, remainingCount: 80, limitedBy: null },
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Sent 120 of 200')).toBeInTheDocument()
})

test('shows the orders and the net revenue credited to the broadcast', async () => {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(BROADCAST)),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Orders', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('11', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Revenue', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('$45.50')).toBeInTheDocument()
})

test('shows no orders or revenue until the first order sets the reporting currency', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...BROADCAST,
        stats: { ...STATS, revenue: { reportingCurrency: null, orders: 0, amount: 0 } },
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Big news')).toBeInTheDocument()
  await expect.element(screen.getByText('Orders', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Revenue', { exact: true })).not.toBeInTheDocument()
})

test('names the segment a scheduled broadcast took its audience from, archived since', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({ ...BROADCAST, status: 'scheduled', segmentId: testId(7) }),
    ),
    handleSiteSegmentsGet(() =>
      HttpResponse.json({
        id: testId(7),
        name: 'Renewal audience',
        archivedAt: '2026-10-01T00:00:00Z',
        createdAt: '2026-09-01T00:00:00Z',
        updatedAt: '2026-10-01T00:00:00Z',
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Audience: segment Renewal audience')).toBeInTheDocument()
  await expect.element(screen.getByText('Archived', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByText(/editing the segment since changes nothing/))
    .toBeInTheDocument()
})

test('says a broadcast without a segment goes to all contacts', async () => {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(BROADCAST)),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Audience: all contacts')).toBeInTheDocument()
  await expect.element(screen.getByText(/editing the segment since/)).not.toBeInTheDocument()
})

// Telegram reports no opens and no delivery results: those cards are not shown, not shown as zero.
test('a Telegram broadcast shows its figures without open or delivery ones', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...BROADCAST,
        channel: 'telegram',
        content: { channel: 'telegram', text: 'Hello' },
        stats: {
          ...STATS,
          openedCount: null,
          deliveredCount: null,
          bouncedCount: null,
          complainedCount: null,
          capturedCount: null,
          deliveryRate: null,
          openRate: null,
          clickToOpenRate: null,
        },
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Skipped', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Pending', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Clicked', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Unsubscribed', { exact: true })).toBeInTheDocument()
  for (const absent of [
    'Opened',
    'Delivered',
    'Undelivered',
    'Bounced',
    'Complained',
    'Open rate',
    'Delivery rate',
  ]) {
    const absentMessage = screen.getByText(absent, { exact: true }).elements()
    expect(absentMessage).toEqual([])
  }
})

// SMS reports delivered and undelivered texts, and no opens, bounces or complaints.
test('an SMS broadcast shows its delivered and undelivered figures', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...BROADCAST,
        channel: 'sms',
        content: { channel: 'sms', text: 'Hello' },
        stats: {
          ...STATS,
          openedCount: null,
          deliveredCount: 150,
          undeliveredCount: 17,
          bouncedCount: null,
          complainedCount: null,
          capturedCount: null,
          deliveryRate: null,
          openRate: null,
          clickToOpenRate: null,
        },
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Delivered', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('150', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Undelivered', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('17', { exact: true })).toBeInTheDocument()
  for (const absent of ['Opened', 'Bounced', 'Complained', 'Open rate', 'Delivery rate']) {
    const absentMessage = screen.getByText(absent, { exact: true }).elements()
    expect(absentMessage).toEqual([])
  }
})

test('explains the unavailable machine count past Event retention', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({ ...BROADCAST, stats: { ...STATS, machineOpenedCount: null } }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )
  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)
  await expect.element(screen.getByText(/Unavailable\./)).toBeVisible()
  await expect.element(screen.getByText('Events retained for 15 days.')).toBeVisible()
})

test('splits the messages by mailbox provider, a dash where the provider reports no complaints', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...BROADCAST,
        stats: { ...STATS, mailboxProviders: MAILBOX_PROVIDER_ROWS },
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  // provider, sent, delivered, bounced, clicked (each a rate over its counts), complaints, Complaint rate
  await expect
    .element(screen.getByRole('row', { name: /Gmail and Google Workspace/ }))
    .toHaveTextContent('Gmail and Google Workspace250%1 / 250%1 / 2100%1 / 10–')
  await expect
    .element(screen.getByRole('row', { name: /Yahoo and AOL/ }))
    .toHaveTextContent('Yahoo and AOL1100%1 / 10%0 / 10%0 / 11100%1 / 1')
  await expect.element(screen.getByText(/messages sent in the window/)).not.toBeInTheDocument()
})
