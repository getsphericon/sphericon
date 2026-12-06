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
  workspaceId: '101',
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
  revenuePerRecipient: {
    reportingCurrency: 'USD',
    amount: 4550,
    trackedMessages: 4,
    value: 1137.5,
    creditClosesAt: '2026-01-06T00:00:00Z',
  },
}

const BROADCAST = {
  id: testId(5),
  name: 'Big news',
  channel: 'email',
  content: { channel: 'email', subject: 'Read this', body: '<p></p>' },
  status: 'sent',
  stats: STATS,
}

test('renders the key figures above a table of every figure', async () => {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(BROADCAST)),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Big news')).toBeInTheDocument()
  await expect.element(screen.getByText('Subject: Read this')).toBeInTheDocument()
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
    .toHaveTextContent('Click-to-open–25% Low confidenceof opened')
  await expect
    .element(row('Opened'))
    .toHaveTextContent(
      'OpenedMachine opens 17 Low confidence Events retained for 15 days.' +
        '80 Low confidence50% Low confidenceof tracked sent',
    )
  await expect.element(screen.getByText('Machine opens', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Sending is on hold')).not.toBeInTheDocument()
})

// The subject is left out where it only repeats the name above it.
test('leaves out a subject that starts with the name', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...BROADCAST,
        content: { ...BROADCAST.content, subject: 'Big news: read this' },
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Big news')).toBeInTheDocument()
  await expect.element(screen.getByText(/^Subject:/)).not.toBeInTheDocument()
})

// Why recipients were skipped and what their sends wait for are lines under those figures.
// A draft is edited from its page; one past draft, or archived, shows what it sends instead.
test('a draft links to its edit page and offers no preview', async () => {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json({ ...BROADCAST, status: 'draft' })),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('link', { name: 'Edit' }))
    .toHaveAttribute('href', `/workspaces/101/broadcasts/${testId(5)}/edit`)
  await expect.element(screen.getByRole('button', { name: 'Preview' })).not.toBeInTheDocument()
})

test('a sent email broadcast previews its sender, subject and body', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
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
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Preview' }).click()
  const dialog = screen.getByRole('dialog', { name: 'What this broadcast sends' })
  await expect.element(dialog.getByText('From: Team <team@example.com>')).toBeVisible()
  await expect.element(dialog.getByText('Subject: Read this')).toBeVisible()
  await expect.element(dialog.getByTitle('The email as sent')).toBeVisible()
  await expectAccessible()
})

test('an archived draft previews its SMS text instead of offering Edit', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...BROADCAST,
        status: 'draft',
        archivedAt: '2026-01-02T00:00:00Z',
        channel: 'sms',
        content: { channel: 'sms', text: 'Sale today\nReply STOP to opt out', linkTracking: false },
      }),
    ),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Preview' }).click()
  // The text keeps its lines.
  await expect
    .element(screen.getByText(/^Sale today/))
    .toContainHTML('Sale today<br>Reply STOP to opt out')
  await expect.element(screen.getByText(/Merge tags show as written/)).toBeVisible()
})

test('names why recipients were skipped and what the pending wait for', async () => {
  worker.use(
    handleSiteBroadcastsGet(() =>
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
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('row', { name: /^Skipped/ }))
    .toHaveTextContent('SkippedSuppressed: 442%of recipients')
  await expect
    .element(screen.getByRole('row', { name: /^Pending/ }))
    .toHaveTextContent('PendingSending window closed: 552.5%of recipients')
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

  await screen.getByRole('tab', { name: 'Clicked links' }).click()
  await expect.element(screen.getByText('https://dest.test/a')).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByText('7', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('https://dest.test/b')).toBeInTheDocument()
})

test('says no click is recorded while none is', async () => {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(BROADCAST)),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('tab', { name: 'Clicked links' }).click()
  await expect.element(screen.getByText('No click is recorded yet')).toBeVisible()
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

  await expect
    .element(screen.getByRole('row', { name: /^Cancelled/ }))
    .toHaveTextContent('Cancelled3718.5%of recipients')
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

test('shows the orders, the net revenue and the revenue per recipient credited to the broadcast', async () => {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(BROADCAST)),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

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

// Telegram reports no opens and no delivery results: those figures have no row and no block, not a
// zero.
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
  await expect.element(screen.getByText('Click rate', { exact: true })).toBeVisible()
  // The share of the sent is the delivery rate, which a Channel that reports no delivery has not.
  await expect
    .element(screen.getByRole('row', { name: /^Sent/ }))
    .toHaveTextContent('Sent190–of recipients')
  for (const absent of [
    'Opened',
    'Delivered',
    'Undelivered',
    'Bounced',
    'Spam complaints',
    'Click-to-open',
    'Open rate',
    'of 200 recipients',
    'Delivery',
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

  await expect
    .element(screen.getByRole('row', { name: /^Delivered/ }))
    .toHaveTextContent('Delivered15078.95%of sent')
  await expect
    .element(screen.getByRole('row', { name: /^Undelivered/ }))
    .toHaveTextContent('Undelivered178.95%of sent')
  for (const absent of ['Opened', 'Bounced', 'Spam complaints', 'Open rate']) {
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

  await screen.getByRole('tab', { name: 'By mailbox provider' }).click()
  await expectAccessible()
  // provider, sent, delivered, bounced, clicked (each a rate over its counts), complaints, Complaint rate
  await expect
    .element(screen.getByRole('row', { name: /Gmail and Google Workspace/ }))
    .toHaveTextContent('Gmail and Google Workspace250%1 / 250%1 / 2100%1 / 10–')
  await expect
    .element(screen.getByRole('row', { name: /Yahoo and AOL/ }))
    .toHaveTextContent('Yahoo and AOL1100%1 / 10%0 / 10%0 / 11100%1 / 1')
  await expect.element(screen.getByText(/messages sent in the window/)).not.toBeInTheDocument()
})

test('has no tab by mailbox provider while no message is split by one', async () => {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(BROADCAST)),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )

  const { screen } = await renderWithRouter(<BroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('tab', { name: 'All figures' })).toBeVisible()
  await expect
    .element(screen.getByRole('tab', { name: 'By mailbox provider' }))
    .not.toBeInTheDocument()
})
