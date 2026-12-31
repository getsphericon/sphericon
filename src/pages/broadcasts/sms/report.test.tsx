import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { PickBroadcastWinnerInput } from '../../../generated/site-orval/models.ts'
import {
  getSiteSmsBroadcastsGetUrl,
  getSiteBroadcastLinksListUrl,
  getSiteBroadcastsPickWinnerUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { Route as smsReportRoute } from '../../../routes/workspaces/$workspaceId/sms-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  SMS_BROADCAST_FIGURES,
  SUMMARY_FIGURES,
  broadcastSummary,
  smsBroadcast,
  testId,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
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

// A Variant's figures as the report reads them, of one that sent `sentCount`.
const variantFigures = (variantId: string, sentCount: number) => ({
  ...SUMMARY_FIGURES,
  variantId,
  sentCount,
  results: [],
  openedCount: null,
  openRate: null,
  revenue: SMS_BROADCAST_FIGURES.revenue,
  revenuePerRecipient: SMS_BROADCAST_FIGURES.revenuePerRecipient,
})

// A Split test still sending lists each Variant's figures and takes a Winner by hand, once (ADR
// 0152).
test('picks the Winner of a Split test from its Variants', async () => {
  const picked: unknown[] = []
  serve(
    smsBroadcast({
      ...NO_AUDIENCE,
      sendState: 'sending',
      testShare: 20,
      testEndsAt: '2030-01-01T10:00:00Z',
      winnerPickable: true,
      variants: [
        { id: testId(9), channel: 'sms', text: 'A', linkTracking: true },
        { id: testId(10), channel: 'sms', text: 'B', linkTracking: true },
      ],
      stats: {
        ...SMS_BROADCAST_FIGURES,
        variants: [variantFigures(testId(9), 11), variantFigures(testId(10), 12)],
      },
    }),
  )
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, PickBroadcastWinnerInput>(
      getSiteBroadcastsPickWinnerUrl(':workspaceId', ':broadcastId'),
      async ({ request }) => {
        picked.push(await request.json())
        return HttpResponse.json(broadcastSummary({ sendState: 'sending' }))
      },
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastReportPage />, REPORT_ROUTE)

  await screen.getByRole('tab', { name: 'Variants' }).click()
  await expect.element(screen.getByText(/The test ends/)).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Pick variant B' }).click()
  const confirm = screen.getByRole('dialog').getByRole('button', { name: 'Pick winner' })
  await expect.element(confirm).toBeVisible()
  expect(picked).toEqual([])
  await confirm.click()

  await expect.poll(() => picked).toEqual([{ variantId: testId(10) }])
})
