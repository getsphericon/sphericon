import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteBroadcastReview,
  SiteUpdateSmsBroadcastInput,
  SiteTestSendSmsBroadcastInput,
  SiteScheduleBroadcastInput,
  SiteSendingWindowForecastInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteBroadcastsReviewMockHandler } from '../../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import {
  getSiteSmsBroadcastsGetUrl,
  getSiteSmsBroadcastsUpdateUrl,
  getSiteSmsBroadcastsTestSendUrl,
  getSiteBroadcastsScheduleUrl,
  getSiteSendingWindowForecastsCreateUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteConnectionsListMockHandler } from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as smsEditRoute } from '../../../routes/workspaces/$workspaceId/sms-broadcasts/$broadcastId/edit.tsx'
import {
  broadcastReads,
  EVERYONE,
  openRow,
  REVIEWED,
  reviewOf,
  scheduleAt,
} from '../../../test/broadcastEditor.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  broadcastSummary,
  emailIntegration,
  smsBroadcast,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { formatDateTime } from '../../../utils/datetime.ts'
import { SmsBroadcastEditPage } from './edit.tsx'

const EDIT_ROUTE = routeMount(smsEditRoute, { workspaceId: '101', broadcastId: testId(7) })

const SMS_INTEGRATION = {
  ...emailIntegration(testId(3), 'Acme Twilio'),
  channel: 'sms' as const,
  provider: 'twilio' as const,
  config: {
    kind: 'generic' as const,
    providerId: 'twilio',
    connectionId: testId(5),
    channel: 'sms' as const,
    values: { from: '+15017250604' },
    address: '+15017250604',
    callbackSetup: 'registered' as const,
  },
}

const WORKSPACE = workspacePayload({ postalAddress: null })

// Serves the SMS draft through SMS's endpoints, its Saves recorded, and what the editor reads
// beside it: nobody counted and nothing held unless a test says so.
function serve(stored = smsBroadcast()) {
  const saved: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([WORKSPACE]),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteSmsBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(stored),
    ),
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateSmsBroadcastInput>(
      getSiteSmsBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      recording(saved, stored),
    ),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([
      emailIntegration(testId(1), 'Primary SMTP'),
      SMS_INTEGRATION,
    ]),
    ...broadcastReads(),
  )
  return saved
}

// What the review before a send answers: nothing to report but what the test names.
function review(overrides: Partial<SiteBroadcastReview>) {
  return getSiteBroadcastsReviewMockHandler(reviewOf(overrides))
}

// An SMS Broadcast is tested on a phone number the author types (ADR 0080), through SMS's Test
// send, then scheduled.
test('an SMS broadcast is test-sent to the typed number, then scheduled', async () => {
  const tests: unknown[] = []
  const schedules: unknown[] = []
  serve()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, SiteTestSendSmsBroadcastInput>(
      getSiteSmsBroadcastsTestSendUrl(':workspaceId', ':broadcastId'),
      recording(tests),
    ),
    http.post<{ workspaceId: string; broadcastId: string }, SiteScheduleBroadcastInput>(
      getSiteBroadcastsScheduleUrl(':workspaceId', ':broadcastId'),
      recording(schedules, broadcastSummary({ channel: 'sms', sendState: 'scheduled' })),
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send test…' }).click()
  await screen.getByLabelText('Send a test text to').fill('+1 415 555 0100')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Test text sent')).toBeInTheDocument()
  expect(tests).toEqual([{ phone: '+14155550100' }])
  expect(screen.getByLabelText('Send a test to').query()).toBeNull()

  await scheduleAt(screen, '2030-05-06T07:08')
  await screen.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(schedules).toEqual([
    { schedule: { kind: 'moment', at: '2030-05-06T07:08' }, revision: REVIEWED },
  ])
})

// Before Schedule, an SMS Broadcast says how many of its recipients the Sending window would hold
// at the moment chosen and when the last of them is reached (ADR 0134).
test('scheduling an SMS broadcast shows the share its Sending window holds and when the last is reached', async () => {
  const asked: unknown[] = []
  serve()
  worker.use(
    review({ recipients: 10 }),
    http.post<{ workspaceId: string }, SiteSendingWindowForecastInput>(
      getSiteSendingWindowForecastsCreateUrl(':workspaceId'),
      recording(asked, { held: 4, reachedAt: '2030-05-07T12:00:00Z', schedule: null }),
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T21:00')

  await expect.element(screen.getByText(/10 recipients/)).toBeVisible()
  await expect
    .element(screen.getByText(/4 of them \(40%\) would wait for their sending window/))
    .toBeVisible()
  await expect
    .element(
      screen.getByText(new RegExp(`reached on ${formatDateTime('2030-05-07T12:00:00Z', 'en')}`)),
    )
    .toBeVisible()
  expect(asked).toEqual([
    {
      segmentId: EVERYONE.id,
      channel: 'sms',
      schedule: { kind: 'moment', at: '2030-05-06T21:00' },
    },
  ])
})

// A second Variant makes a Split test with its settings (ADR 0152): the Save sends both Variants,
// and a local time cannot be scheduled.
test('a second Variant makes a Split test whose settings and Variants are saved', async () => {
  const saved = serve()
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Add variant' }).click()
  await screen.getByRole('textbox', { name: /^Message/ }).fill('Hello again')
  await screen.getByRole('textbox', { name: /^Test share/ }).fill('40')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => saved)
    .toMatchObject([
      {
        testShare: 40,
        winnerMetric: null,
        testDuration: null,
        variants: [
          { id: testId(9), channel: 'sms', text: 'Hello' },
          { channel: 'sms', text: 'Hello again', linkTracking: true },
        ],
      },
    ])
})

test('a Split test cannot be scheduled by local time', async () => {
  serve(
    smsBroadcast({
      variants: [
        { id: testId(9), channel: 'sms', text: 'A', linkTracking: true },
        { id: testId(10), channel: 'sms', text: 'B', linkTracking: true },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'Send')
  await screen.getByText('At a time', { exact: true }).click()

  const localTime = screen.getByRole('radio', { name: /local time/i })
  await expect.element(localTime).toBeDisabled()
})

test('removing down to one Variant moves the focus to Add', async () => {
  serve(
    smsBroadcast({
      variants: [
        { id: testId(9), channel: 'sms', text: 'A', linkTracking: true },
        { id: testId(10), channel: 'sms', text: 'B', linkTracking: true },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: /^Remove variant/ }).click()

  await expect.element(screen.getByRole('button', { name: 'Add variant' })).toHaveFocus()
})
