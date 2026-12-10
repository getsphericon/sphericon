import { HttpResponse } from 'msw'
import type { HttpResponseResolver } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import {
  handleSiteBroadcastsOutsideWindow,
  handleSiteBroadcastsReview,
  handleSiteBroadcastsSchedule,
  handleSiteIntegrationsList,
  handleSiteSegmentsGet,
  handleSiteSegmentsList,
  handleSiteSegmentsPreview,
  handleSiteSmsBroadcastsGet,
  handleSiteSmsBroadcastsTestSend,
  handleSiteSmsBroadcastsUpdate,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { SiteSegmentResource } from '../../../generated/site/types.gen.ts'
import { Route as smsEditRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/sms/$broadcastId/edit.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  broadcastSummary,
  emailIntegration,
  page,
  smsBroadcast,
  testId,
  TIMESTAMPS,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { pickBroadcastTime } from '../../../test/pickBroadcastTime.ts'
import { problem } from '../../../test/problem.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { formatDateTime } from '../../../utils/datetime.ts'
import { SmsBroadcastEditPage } from './edit.tsx'

const EDIT_ROUTE = routeMount(smsEditRoute, { workspaceId: '101', broadcastId: testId(7) })

// The Segment of all contacts: one with no conditions, the draft's audience.
const EVERYONE: SiteSegmentResource = {
  archivedAt: null,
  id: testId(8),
  name: 'All contacts',
  condition: { kind: 'group', combinator: 'and', entries: [] },
  authors: [],
  revision: 1,
  ...TIMESTAMPS,
}

const SMS_INTEGRATION = {
  ...emailIntegration(testId(3), 'Acme Twilio'),
  channel: 'sms' as const,
  provider: 'twilio' as const,
  config: {
    kind: 'twilio' as const,
    credential: 'authToken' as const,
    accountSid: 'AC00000000000000000000000000000001',
    apiKeySid: '',
    secret: '',
    from: '+15017250604',
    fromKind: 'number' as const,
    callbacksSet: true,
  },
}

const WORKSPACE = workspacePayload({ postalAddress: null })

// The revision the review is read on: another than the read Broadcast's, so a test sees which one
// Schedule names.
const REVIEWED = 4

// Serves the SMS draft through SMS's endpoints, its Saves recorded, and what the editor reads
// beside it: nobody counted and nothing held unless a test says so.
function serve(stored = smsBroadcast()) {
  const saved: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [WORKSPACE] }),
    handleSiteSmsBroadcastsGet(() => HttpResponse.json(stored)),
    handleSiteSmsBroadcastsUpdate(recording(saved, stored)),
    handleSiteSegmentsList({ body: page([EVERYONE]) }),
    handleSiteSegmentsGet({ body: EVERYONE }),
    handleSiteIntegrationsList({
      body: [emailIntegration(testId(1), 'Primary SMTP'), SMS_INTEGRATION],
    }),
    handleSiteSegmentsPreview({ body: { count: 0, recipients: 0, unknownEngagement: 0 } }),
    handleSiteBroadcastsOutsideWindow({ body: { held: 0 } }),
    handleSiteBroadcastsReview({ body: { revision: REVIEWED, authors: [], hosts: [] } }),
  )
  return saved
}

// A test send answers nothing but that it went (204): the bodies it was sent are kept.
function noContent(bodies: unknown[]): HttpResponseResolver {
  return async ({ request }) => {
    bodies.push(await request.json())
    return new HttpResponse(null, { status: 204 })
  }
}

// A row of the editor's checklist opens by its control, whose name starts with the row's label; the
// action row's Send test… starts like the Send row's and opens a dropdown too, so it is left out.
async function openRow(screen: Screen, label: string) {
  await screen
    .getByRole('button', { name: new RegExp(`^${label} (?!test…)`), expanded: false })
    .click()
}

// Schedule: the Send row's time, then the button it turns into, which asks first (ADR 0132).
async function scheduleAt(screen: Screen, at: string) {
  await openRow(screen, 'Send')
  await pickBroadcastTime(screen, at)
  await screen.getByRole('button', { name: 'Schedule…' }).click()
}

test('an SMS broadcast is written as a plain text and saved through its own endpoint', async () => {
  const saved = serve(smsBroadcast({ content: { channel: 'sms', text: '', linkTracking: true } }))
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'From')
  await screen.getByRole('combobox', { name: 'Send through' }).click()
  await screen.getByRole('option', { name: 'Acme Twilio' }).click()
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
    handleSiteSmsBroadcastsTestSend(noContent(tests)),
    handleSiteBroadcastsSchedule(
      recording(schedules, broadcastSummary({ channel: 'sms', status: 'scheduled' })),
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send test…' }).click()
  await screen.getByLabelText('Send a test text to').fill('+1 415 555 0100')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Test text sent')).toBeInTheDocument()
  expect(tests).toEqual([{ phone: '+14155550100' }])
  const sendATestToControl = screen.getByLabelText('Send a test to').elements()
  expect(sendATestToControl).toEqual([])

  await scheduleAt(screen, '2030-05-06T07:08')
  await screen.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(schedules).toEqual([{ scheduledAt: '2030-05-06T07:08', revision: REVIEWED }])
})

// A number that is none is refused at the field the server names, as today.
test("a refused test number shows at the Test send's field", async () => {
  serve()
  worker.use(
    handleSiteSmsBroadcastsTestSend(() =>
      problem(400, { errors: { phone: ['Enter a phone number with its country code'] } }),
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
    handleSiteSegmentsPreview({ body: { count: 12, recipients: 10, unknownEngagement: 0 } }),
    handleSiteBroadcastsOutsideWindow(
      recording(asked, { held: 4, reachedAt: '2030-05-07T12:00:00Z' }),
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
    { condition: EVERYONE.condition, channel: 'sms', scheduledAt: '2030-05-06T21:00' },
  ])
})

// On SMS, Send now's confirmation reads the Sending window at the moment it opened.
test('Send now on an SMS broadcast shows the share its Sending window holds now', async () => {
  const asked: unknown[] = []
  serve()
  worker.use(
    handleSiteSegmentsPreview({ body: { count: 12, recipients: 10, unknownEngagement: 0 } }),
    handleSiteBroadcastsOutsideWindow(
      recording(asked, { held: 4, reachedAt: '2030-05-07T12:00:00Z' }),
    ),
  )
  const { screen } = await renderWithRouter(<SmsBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect
    .element(dialog.getByText(/4 of them \(40%\) would wait for their sending window/))
    .toBeVisible()
  expect(asked).toEqual([{ condition: EVERYONE.condition, channel: 'sms' }])
})

// SMS's endpoint finds no Broadcast of another Channel (ADR 0210): an email Broadcast's id at the
// SMS edit path is the not-found page, as an address no route matches.
test('an email broadcast at the SMS edit path shows the not-found page', async () => {
  worker.use(
    ...appShell(),
    handleSiteSmsBroadcastsGet(() => problem(404, { title: 'Not found' })),
  )

  await renderApp(EDIT_ROUTE.initialPath)

  await expect.element(browserPage.getByRole('heading', { name: 'Page not found' })).toBeVisible()
  await expectAccessible()
})
