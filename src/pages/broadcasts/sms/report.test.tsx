import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import type { RevisionInput } from '../../../generated/site-orval/models.ts'
import {
  getSiteSmsBroadcastsGetUrl,
  getSiteBroadcastLinksListUrl,
  getSiteBroadcastsContinueUrl,
  getSiteBroadcastsCancelUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { Route as smsReportRoute } from '../../../routes/workspaces/$workspaceId/sms-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  SMS_BROADCAST_FIGURES,
  broadcastSummary,
  smsBroadcast,
  testId,
} from '../../../test/payloads.ts'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { SmsBroadcastReportPage } from './report.tsx'

const REPORT_ROUTE = routeMount(smsReportRoute, { workspaceId: '101', broadcastId: testId(7) })

function serve(broadcast: object) {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteSmsBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )
}

// The audience line reads the Segment; these reports name none.
const NO_AUDIENCE = { segmentId: null }

// SMS reports delivered and undelivered texts and the delivery rate the server gives, and no opens,
// bounces or complaints.
test('an SMS broadcast shows its delivered and undelivered figures and its delivery rate', async () => {
  serve(
    smsBroadcast({
      ...NO_AUDIENCE,
      sendState: 'sent',
      stats: {
        ...SMS_BROADCAST_FIGURES,
        recipientsTotal: 200,
        sentCount: 190,
        clickedCount: 20,
        clickRate: 0.125,
        deliveredCount: 150,
        undeliveredCount: 17,
        // The server's rate, not one the page works out of the counts (78.95%).
        deliveryRate: 0.8,
      },
    }),
  )

  const { screen } = await renderWithRouter(<SmsBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('row', { name: /^Delivered/ }))
    .toHaveTextContent('Delivered15080%of sent')
  await expect
    .element(screen.getByRole('row', { name: /^Undelivered/ }))
    .toHaveTextContent('Undelivered178.95%of sent')
  const card = (name: string) => screen.getByRole('article', { name, exact: true })
  await expect.element(card('Delivery rate').getByText('80%')).toBeVisible()
  await expect.element(card('Delivery rate').getByText('of 190 sent')).toBeVisible()
  await expect.element(card('Sent').getByText('95%')).toBeVisible()
  await expect.element(card('Click rate').getByText('12.5%')).toBeVisible()
  for (const absent of ['Opened', 'Bounced', 'Spam complaints', 'Open rate']) {
    expect(screen.getByText(absent, { exact: true }).query()).toBeNull()
  }
  await expectAccessible()
})

test('links its unsubscribe count to its SMS unsubscribes on the Activity page', async () => {
  serve(
    smsBroadcast({
      ...NO_AUDIENCE,
      id: testId(7),
      sendState: 'sent',
      stats: { ...SMS_BROADCAST_FIGURES, sentCount: 190, unsubscribedCount: 4 },
    }),
  )

  const { screen } = await renderWithRouter(<SmsBroadcastReportPage />, REPORT_ROUTE)

  const link = screen.getByRole('row', { name: /^Unsubscribed/ }).getByRole('link', { name: '4' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toEqual({
    path: '/workspaces/101/activity',
    search: { action: 'sms.unsubscribed', broadcastId: testId(7) },
  })
})

test('an archived draft previews its SMS text instead of offering Edit', async () => {
  serve(
    smsBroadcast({
      ...NO_AUDIENCE,
      archivedAt: '2026-01-02T00:00:00Z',
      content: { channel: 'sms', text: 'Sale today\nReply STOP to opt out', linkTracking: false },
    }),
  )

  const { screen } = await renderWithRouter(<SmsBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Preview' }).click()
  // The text keeps its lines.
  await expect
    .element(screen.getByText(/^Sale today/))
    .toContainHTML('Sale today<br>Reply STOP to opt out')
  await expect.element(screen.getByText(/Merge tags show as written/)).toBeVisible()
})

test('a broadcast of another Channel at the SMS report path shows the not-found page', async () => {
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteSmsBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(404, { fields: {}, form: 'Not found' }),
    ),
  )

  await renderApp(REPORT_ROUTE.initialPath)

  await expect.element(browserPage.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

function serveContentHold() {
  serve(
    smsBroadcast({
      ...NO_AUDIENCE,
      id: testId(7),
      revision: 7,
      sendState: 'sending',
      holdReason: 'content_refused',
      contentHeldAt: '2026-12-15T12:00:00Z',
      stats: {
        ...SMS_BROADCAST_FIGURES,
        recipientsTotal: 253,
        sentCount: 200,
        failedCount: 11,
        pendingCount: 42,
        contentRefusedCount: 10,
      },
    }),
  )
}

test('a content hold shows its figures and can be continued', async () => {
  const continued: unknown[] = []
  serveContentHold()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, RevisionInput>(
      getSiteBroadcastsContinueUrl(':workspaceId', ':broadcastId'),
      async ({ params, request }) => {
        continued.push({ id: params.broadcastId, body: await request.json() })
        return HttpResponse.json(broadcastSummary({ sendState: 'sending' }))
      },
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Held for SMS content refusals')).toBeVisible()
  await expect
    .element(screen.getByText(/10 texts were refused for their content, 200 were sent/))
    .toBeVisible()
  await expect.element(screen.getByText(/Held since/)).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Continue sending' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/42 recipients are left to send to/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Continue sending' }).click()
  await expect.poll(() => continued).toEqual([{ id: testId(7), body: { revision: 7 } }])
})

test('a content hold can be cancelled with the remaining recipient count', async () => {
  const cancelled: string[] = []
  serveContentHold()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsCancelUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        cancelled.push(params.broadcastId)
        return HttpResponse.json(broadcastSummary({ sendState: 'cancelled', unsent: 42 }))
      },
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('button', { name: 'Broadcast actions' }).click()
  await screen.getByRole('menuitem', { name: 'Cancel sending' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/42 recipients have not been sent it yet/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel broadcast' }).click()
  await expect.poll(() => cancelled).toEqual([testId(7)])
})
