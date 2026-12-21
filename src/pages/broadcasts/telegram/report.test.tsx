import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import {
  getSiteTelegramBroadcastsGetUrl,
  getSiteBroadcastLinksListUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { Route as telegramReportRoute } from '../../../routes/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { TELEGRAM_BROADCAST_FIGURES, telegramBroadcast, testId } from '../../../test/payloads.ts'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { TelegramBroadcastReportPage } from './report.tsx'

const REPORT_ROUTE = routeMount(telegramReportRoute, { workspaceId: '101', broadcastId: testId(7) })

function serve(broadcast: object) {
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteTelegramBroadcastsGetUrl(':workspaceId', ':broadcastId'),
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

// Telegram reports no opens and no delivery results: those figures have no row and no block, not a
// zero.
test('a Telegram broadcast shows its figures without open or delivery ones', async () => {
  serve(
    telegramBroadcast({
      ...NO_AUDIENCE,
      sendState: 'sent',
      stats: {
        ...TELEGRAM_BROADCAST_FIGURES,
        recipientsTotal: 200,
        sentCount: 190,
        skippedCount: 4,
        clickedCount: 20,
        clickRate: 0.125,
        unsubscribedCount: 3,
      },
    }),
  )

  const { screen } = await renderWithRouter(<TelegramBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Skipped', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Pending', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Clicked', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Unsubscribed', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('article', { name: 'Click rate', exact: true }).getByText('12.5%'))
    .toBeVisible()
  // The share of the sent is over the recipients, a figure every Channel has: no dash.
  await expect
    .element(screen.getByRole('row', { name: /^Sent/ }))
    .toHaveTextContent('Sent19095%of recipients')
  const sent = screen.getByRole('article', { name: 'Sent', exact: true })
  await expect.element(sent.getByText('95%')).toBeVisible()
  await expect.element(sent.getByText('of 200 recipients')).toBeVisible()
  for (const absent of [
    'Opened',
    'Delivered',
    'Undelivered',
    'Bounced',
    'Spam complaints',
    'Click-to-open',
    'Open rate',
    'Delivery rate',
    'Delivery',
  ]) {
    expect(screen.getByText(absent, { exact: true }).query()).toBeNull()
  }
  await expectAccessible()
})

test('links its unsubscribe count to its Telegram unsubscribes on the Activity page', async () => {
  serve(
    telegramBroadcast({
      ...NO_AUDIENCE,
      id: testId(7),
      sendState: 'sent',
      stats: { ...TELEGRAM_BROADCAST_FIGURES, sentCount: 190, unsubscribedCount: 3 },
    }),
  )

  const { screen } = await renderWithRouter(<TelegramBroadcastReportPage />, REPORT_ROUTE)

  const link = screen.getByRole('row', { name: /^Unsubscribed/ }).getByRole('link', { name: '3' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toEqual({
    path: '/workspaces/101/activity',
    search: { action: 'telegram.unsubscribed', broadcastId: testId(7) },
  })
})

// A bot whose token Telegram refused holds a Telegram broadcast; the report says how to lift it.
test('shows the provider_refused hold of a Telegram broadcast', async () => {
  serve(telegramBroadcast({ ...NO_AUDIENCE, sendState: 'sending', holdReason: 'provider_refused' }))

  const { screen } = await renderWithRouter(<TelegramBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
  await expect
    .element(screen.getByText(/refused the connection's credentials.*save the connection again/))
    .toBeInTheDocument()
})

// Past its draft the report shows the message as Telegram would, its merge tags as written: each
// recipient got their own values.
test('a sent Telegram broadcast previews its message and buttons', async () => {
  serve(
    telegramBroadcast({
      ...NO_AUDIENCE,
      sendState: 'sent',
      content: {
        channel: 'telegram',
        text: 'Hello <b>there</b>',
        imageUrl: '',
        buttons: [{ label: 'Open the course', url: 'https://example.com/c' }],
        linkPreview: true,
        unsubscribeButton: '',
      },
    }),
  )

  const { screen } = await renderWithRouter(<TelegramBroadcastReportPage />, REPORT_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Preview' }).click()
  await expect.element(screen.getByText('there', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Open the course')).toBeVisible()
  await expect.element(screen.getByText(/Merge tags show as written/)).toBeVisible()
})

test('an SMS broadcast at the Telegram report path shows the not-found page', async () => {
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteTelegramBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(404, { fields: {}, form: 'Not found' }),
    ),
  )

  await renderApp(REPORT_ROUTE.initialPath)

  await expect.element(browserPage.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})
