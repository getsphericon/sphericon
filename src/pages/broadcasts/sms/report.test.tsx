import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import {
  handleSiteBroadcastLinksList,
  handleSiteSmsBroadcastsGet,
} from '../../../generated/site/msw.gen.ts'
import { Route as smsReportRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/sms/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { SMS_BROADCAST_FIGURES, smsBroadcast, testId } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SmsBroadcastReportPage } from './report.tsx'

const REPORT_ROUTE = routeMount(smsReportRoute, { workspaceId: '101', broadcastId: testId(7) })

function serve(broadcast: object) {
  worker.use(
    handleSiteSmsBroadcastsGet(() => HttpResponse.json(broadcast)),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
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
      status: 'sent',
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
    const absentMessage = screen.getByText(absent, { exact: true }).elements()
    expect(absentMessage).toEqual([])
  }
  await expectAccessible()
})

test('links its unsubscribe count to its SMS unsubscribes on the Activity page', async () => {
  serve(
    smsBroadcast({
      ...NO_AUDIENCE,
      id: testId(7),
      status: 'sent',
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
    handleSiteSmsBroadcastsGet(() => problem(404, { title: 'Not found' })),
  )

  await renderApp(REPORT_ROUTE.initialPath)

  await expect.element(browserPage.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})
