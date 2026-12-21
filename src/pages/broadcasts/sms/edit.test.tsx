import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import type {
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
  scheduleAt,
  scheduleForLocalTime,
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
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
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

test('an SMS broadcast is written as a plain text and saved through its own endpoint', async () => {
  const saved = serve(smsBroadcast({ content: { channel: 'sms', text: '', linkTracking: true } }))
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'From')
  await screen.getByRole('combobox', { name: 'Sender' }).click()
  await screen.getByRole('option', { name: '+15017250604 · Acme Twilio' }).click()
  await screen.getByRole('textbox', { name: /^Message/ }).fill('Hi {{ first_name }}, 20% off')
  // A brace is a GSM-7 extension character, counted twice.
  await expect.element(screen.getByText('32 characters · GSM-7 · 1 segment')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => saved)
    .toMatchObject([
      {
        segmentId: EVERYONE.id,
        integrationId: testId(3),
        content: { channel: 'sms', text: 'Hi {{ first_name }}, 20% off', linkTracking: true },
      },
    ])
  await expect.element(screen.getByText('Broadcast updated')).toBeInTheDocument()
})

test('an SMS broadcast counts its links as short links and may keep them as written', async () => {
  const saved = serve(smsBroadcast({ content: { channel: 'sms', text: '', linkTracking: true } }))
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)
  const text = `Sale https://shop.example/${'p'.repeat(100)}`

  await screen.getByRole('textbox', { name: /^Message/ }).fill(text)
  await expect
    .element(screen.getByText(`${5 + WORKSPACE.shortLinkLength} characters · GSM-7 · 1 segment`))
    .toBeVisible()
  await screen.getByRole('switch', { name: /^Track links/ }).click()
  await expect.element(screen.getByText('126 characters · GSM-7 · 1 segment')).toBeVisible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => saved)
    .toMatchObject([{ content: { channel: 'sms', text, linkTracking: false } }])
})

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

// A number that is none is refused at the field the server names, as today.
test("a refused test number shows at the Test send's field", async () => {
  serve()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, SiteTestSendSmsBroadcastInput>(
      getSiteSmsBroadcastsTestSendUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(400, { fields: { phone: 'Enter a phone number with its country code' } }),
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send test…' }).click()
  await screen.getByLabelText('Send a test text to').fill('12')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Enter a phone number with its country code')).toBeVisible()
})

// Before Schedule, an SMS Broadcast says how many of its recipients the Sending window would hold
// at the moment chosen and when the last of them is reached (ADR 0134).
test('scheduling an SMS broadcast shows the share its Sending window holds and when the last is reached', async () => {
  const asked: unknown[] = []
  serve()
  worker.use(
    getSiteBroadcastsReviewMockHandler({
      revision: REVIEWED,
      authors: [],
      hosts: [],
      recipients: 10,
      refusals: [],
      warnings: [],
    }),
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

// A local-time schedule asks the share at each Recipient's own due moment (ADR 0157): the date and
// time of day go in place of the Workspace-local moment.
test('scheduling an SMS broadcast for a local time asks the Sending window share by it', async () => {
  const asked: unknown[] = []
  serve()
  worker.use(
    getSiteBroadcastsReviewMockHandler({
      revision: REVIEWED,
      authors: [],
      hosts: [],
      recipients: 10,
      refusals: [],
      warnings: [],
    }),
    http.post<{ workspaceId: string }, SiteSendingWindowForecastInput>(
      getSiteSendingWindowForecastsCreateUrl(':workspaceId'),
      recording(asked, { held: 0, schedule: null }),
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await scheduleForLocalTime(screen, '2030-05-06', '21:00')

  await expect.element(screen.getByText(/10 recipients/)).toBeVisible()
  await expect
    .poll(() => asked)
    .toEqual([
      {
        segmentId: EVERYONE.id,
        channel: 'sms',
        schedule: { kind: 'localTime', date: '2030-05-06', time: '21:00' },
      },
    ])
})

// On SMS, Send now's confirmation reads the Sending window at the moment it opened.
test('Send now on an SMS broadcast shows the share its Sending window holds now', async () => {
  const asked: unknown[] = []
  serve()
  worker.use(
    getSiteBroadcastsReviewMockHandler({
      revision: REVIEWED,
      authors: [],
      hosts: [],
      recipients: 10,
      refusals: [],
      warnings: [],
    }),
    http.post<{ workspaceId: string }, SiteSendingWindowForecastInput>(
      getSiteSendingWindowForecastsCreateUrl(':workspaceId'),
      recording(asked, { held: 4, reachedAt: '2030-05-07T12:00:00Z', schedule: null }),
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect
    .element(dialog.getByText(/4 of them \(40%\) would wait for their sending window/))
    .toBeVisible()
  expect(asked).toEqual([{ segmentId: EVERYONE.id, channel: 'sms' }])
})

// Send now asks the server first, through the review its confirmation shows (ADR 0203, ADR 0272):
// a text it cannot send is listed in the confirmation, which offers no confirm, and shown at the
// text input as well.
test('Send now on an SMS broadcast whose review refuses its text lists it and shows it at the text', async () => {
  const message = 'the text is empty: write what the message says first'
  serve()
  worker.use(
    getSiteBroadcastsReviewMockHandler({
      revision: REVIEWED,
      authors: [],
      hosts: [],
      warnings: [],
      refusals: [{ message, field: 'content.text' }],
    }),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect.element(dialog.getByText(message)).toBeVisible()
  await expect.element(dialog.getByRole('button', { name: 'Send broadcast' })).toBeDisabled()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(screen.getByText(message)).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: /^Message/ }))
    .toHaveAttribute('aria-invalid', 'true')
})

// SMS's endpoint finds no Broadcast of another Channel (ADR 0210): an email Broadcast's id at the
// SMS edit path is the not-found page, as an address no route matches.
test('an email broadcast at the SMS edit path shows the not-found page', async () => {
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteSmsBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(404, { fields: {}, form: 'Not found' }),
    ),
  )

  await renderApp(EDIT_ROUTE.initialPath)

  await expect.element(browserPage.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})
