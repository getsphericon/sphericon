import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { SiteUpdateEmailBroadcastInput as zSiteUpdateEmailBroadcastInput } from '../../../generated/site-orval/forms.ts'
import { ConnectionStatus, HostUse } from '../../../generated/site-orval/models.ts'
import type {
  Author,
  SiteBroadcastReview,
  BroadcastSendState,
  SegmentCondition,
  SiteUpdateEmailBroadcastInput,
  SiteSegmentResource,
  RevisionInput,
  ReviewWarning,
  SiteScheduleBroadcastInput,
  SiteSendingWindowForecastInput,
  SiteTestSendEmailBroadcastInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteBroadcastsListMockHandler,
  getSiteBroadcastsReviewMockHandler,
  getSiteSendingWindowForecastsCreateMockHandler,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import {
  getSiteEmailBroadcastsUpdateUrl,
  getSiteBroadcastsSendUrl,
  getSiteEmailBroadcastsGetUrl,
  getSiteBroadcastsScheduleUrl,
  getSiteSendingWindowForecastsCreateUrl,
  getSiteEmailBroadcastsTestSendUrl,
  getSiteBroadcastsReviewUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteConnectionsListMockHandler } from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import {
  getSiteSegmentsPreviewMockHandler,
  getSiteSegmentsListMockHandler,
  getSiteSegmentsGetMockHandler,
} from '../../../generated/site-orval/site-segments/site-segments.msw.ts'
import {
  getSiteSegmentsGetUrl,
  getSiteSegmentsListUrl,
} from '../../../generated/site-orval/site-segments/site-segments.ts'
import { getSiteSendingDomainsListUrl } from '../../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { getSiteTemplatesListMockHandler } from '../../../generated/site-orval/site-templates/site-templates.msw.ts'
import {
  getSiteWorkspacesGetVerifiedAddressRuleMockHandler,
  getSiteWorkspacesListMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesGetVerifiedAddressRuleUrl } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as emailEditRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/edit.tsx'
import { Route as emailReportRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/report.tsx'
import { Route as segmentRoute } from '../../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { answerOf, inTurn } from '../../../test/answers.ts'
import {
  broadcastReads,
  EVERYONE,
  openRow,
  REVIEWED,
  reviewOf,
  scheduleAt,
  scheduleForLocalTime,
} from '../../../test/broadcastEditor.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailBroadcast,
  sendingDomain as domainPayload,
  TIMESTAMPS,
  broadcastSummary,
  agentConnectionAuthor,
  emailIntegration,
  genericEmailConfig,
  inAppAuthor,
  page,
  paragraphBlocks,
  noProviderLimit,
  standing,
  testId,
  workspace as workspacePayload,
  WRITES,
} from '../../../test/payloads.ts'
import { pickBroadcastTime } from '../../../test/pickBroadcastTime.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { linkTarget, routeMount, routePath } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { formatDateTime, formatLocalDateTime } from '../../../utils/datetime.ts'
import { EmailBroadcastEditPage } from './edit.tsx'

const EDIT_ROUTE = routeMount(emailEditRoute, {
  workspaceId: '101',
  broadcastId: testId(7),
})

// Where a sent or scheduled broadcast takes the person: its report, email's own.
const REPORT = routeMount(emailReportRoute, {
  workspaceId: '101',
  broadcastId: testId(7),
}).initialPath

// An email Broadcast as email's endpoint reads it (ADR 0210); content overrides fields of its one
// Variant, and fromEmail its From address.
function broadcast(sendState: string, content: Record<string, unknown> = {}) {
  const { fromEmail = 'ada@example.com', ...variant } = content
  const draft = emailBroadcast()
  return {
    ...draft,
    fromEmail,
    variants: [{ ...draft.variants[0], ...variant }],
    sendState,
    segmentId: EVERYONE.id,
  }
}

// The SMS Integration is disabled, so email is the one Channel a new Broadcast is offered; it is
// still listed, and never an email Broadcast's to send through.
const INTEGRATIONS = [
  emailIntegration(testId(1), 'Primary SMTP', { isDefault: true }),
  emailIntegration(testId(21), 'Postmark'),
  { ...emailIntegration(testId(30), 'SMS gateway'), channel: 'sms' as const, enabled: false },
]

const WORKSPACE = workspacePayload({
  postalAddress: null,
})

const workspaces = getSiteWorkspacesListMockHandler([WORKSPACE])

function sendingDomain(domain: string, verified: boolean) {
  return domainPayload({ domain, dkimSelector: 'sphericon', verified })
}

function domainReads(domains: ReturnType<typeof sendingDomain>[]) {
  return http.get<{ workspaceId: string }>(
    getSiteSendingDomainsListUrl(':workspaceId'),
    ({ request }) => {
      const query = new URL(request.url).searchParams
      const domain = query.get('domain')?.toLowerCase()
      const verified = query.get('verified')
      const pageNumber = Number(query.get('page') ?? 1)
      const pageSize = Number(query.get('pageSize') ?? 100)
      const matching = domains.filter(
        (item) =>
          (!domain || item.domain === domain) &&
          (verified === null || String(item.verified) === verified),
      )
      return HttpResponse.json({
        items: matching.slice((pageNumber - 1) * pageSize, pageNumber * pageSize),
        page: pageNumber,
        pageSize,
        totalItems: matching.length,
        totalPages: Math.max(1, Math.ceil(matching.length / pageSize)),
      })
    },
  )
}

// The edit page's read answering another Broadcast than the one `serve` does.
function readAs(stored: object) {
  return http.get<{ workspaceId: string; broadcastId: string }>(
    getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
    () => HttpResponse.json(stored),
  )
}

// Serves the broadcasts API and records the write bodies. The Workspace has one
// verified Sending domain unless `domains` says otherwise.
function serve(sendState: BroadcastSendState, domains = [sendingDomain('example.com', true)]) {
  const bodies: unknown[] = []
  worker.use(
    workspaces,
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateEmailBroadcastInput>(
      getSiteEmailBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      recording(bodies, broadcast(sendState)),
    ),
    http.post<{ workspaceId: string; broadcastId: string }, RevisionInput>(
      getSiteBroadcastsSendUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcastSummary({ sendState })),
    ),
    getSiteBroadcastsListMockHandler(page([])),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast(sendState)),
    ),
    getSiteTemplatesListMockHandler(page([])),
    domainReads(domains),
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    getSiteConnectionsListMockHandler([]),
    ...broadcastReads(),
  )
  return { bodies }
}

// Send now asks first (ADR 0132): the click, then the confirmation's own button.
async function confirmSendNow(screen: Screen) {
  await screen.getByRole('button', { name: 'Send now…' }).click()
  await screen
    .getByRole('dialog', { name: 'Send this broadcast now?' })
    .getByRole('button', { name: 'Send broadcast' })
    .click()
}

// Another session may have changed the Broadcast's Segment since the editor read it: the number is of
// the Segment the review read, so the link and the name are too.
test("the dialog's link opens the Segment the review counted", async () => {
  serve('draft')
  worker.use(
    getSiteBroadcastsReviewMockHandler(
      reviewOf({ segmentId: testId(9), recipients: 2, leftOutUnverified: 1 }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()

  const link = screen
    .getByRole('dialog')
    .getByRole('link', { name: 'contacts with an unverified address' })
  await expect.element(link).toBeVisible()
  await expectAccessible()
  expect(linkTarget(link.element()).path).toBe(
    routePath(segmentRoute, { workspaceId: '101', segmentId: testId(9) }),
  )
})

test('a rule that cannot be read is said so, not taken for off', async () => {
  serve('draft')
  worker.use(
    http.get(getSiteWorkspacesGetVerifiedAddressRuleUrl(':workspaceId'), () =>
      siteRefusal(500, { fields: {}, form: 'the rule is away' }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'To')

  await expect.element(screen.getByText("Couldn't load the verified address rule")).toBeVisible()
  await expect
    .element(screen.getByText('Unsubscribed contacts are always excluded'))
    .not.toBeInTheDocument()
  await expectAccessible()
  worker.use(
    getSiteWorkspacesGetVerifiedAddressRuleMockHandler({
      requireVerifiedAddress: true,
      heldBackAt: null,
      revision: 1,
    }),
  )
  await screen.getByRole('button', { name: 'Try again' }).click()

  await expect
    .element(screen.getByText('Unsubscribed contacts and unverified addresses are excluded'))
    .toBeVisible()
})

const DOC = paragraphBlocks('Hello there')

// The server renders the body from the document (ADR 0218): the form sends the Broadcast as it holds
// it, the body it was read with beside the document, which the server does not read (ADR 0206).
test('saving a broadcast written in the editor sends its document beside the body it was read with', async () => {
  const { bodies } = serve('draft')
  const written = broadcast('draft', { body: '<p>Hello there</p>', doc: DOC })
  worker.use(readAs(written))

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByText('Hello there')).toBeVisible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([written])
})

// Send now saves an edited draft first; one the editor opened untouched is not saved again.
test('a broadcast written in the editor opens clean: Send now asks without a Save', async () => {
  const written = broadcast('draft', { body: '<p>Hello there</p>', doc: DOC })
  const saves: unknown[] = []
  serve('draft')
  worker.use(
    readAs(written),
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateEmailBroadcastInput>(
      getSiteEmailBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      recording(saves, written),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByText('Hello there')).toBeVisible()
  await screen.getByRole('button', { name: 'Send now…' }).click()

  await expect
    .element(screen.getByRole('dialog', { name: 'Send this broadcast now?' }))
    .toBeVisible()
  expect(saves).toEqual([])
})

test('the From is a local part on a verified Sending domain', async () => {
  const { bodies } = serve('draft', [
    sendingDomain('news.example.com', true),
    sendingDomain('pending.example.com', false),
  ])
  worker.use(readAs(broadcast('draft', { fromName: '', fromEmail: '' })))

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  await screen.getByRole('button', { name: 'Advanced From override' }).click()
  await screen.getByLabelText('From address').fill('news')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toMatchObject([{ fromEmail: 'news@news.example.com' }])
})

test('a verified domain at row 101 is offered without verifying a different From', async () => {
  const { bodies } = serve('draft', [
    sendingDomain('pending.example.com', false),
    ...Array.from({ length: 99 }, (_, index) =>
      sendingDomain(`pending-${index}.example.com`, false),
    ),
    sendingDomain('ready.example.com', true),
  ])
  worker.use(readAs(broadcast('draft', { fromEmail: 'ada@PENDING.example.com' })))

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  await expect
    .element(screen.getByText(/Verify PENDING.example.com to send from this address/i))
    .toBeVisible()
  expect(screen.getByText(/A sending domain must be verified to send/).query()).toBeNull()

  await screen.getByRole('button', { name: 'Advanced From override' }).click()
  const picker = screen.getByRole('combobox', { name: 'Sending domain' })
  await expect.element(picker).toHaveValue('PENDING.example.com (not verified)')
  await picker.click()
  await screen.getByRole('option', { name: 'ready.example.com', exact: true }).click()
  await expect.element(picker).toHaveValue('ready.example.com')
  await expect
    .element(screen.getByText(/Verify .* to send from this address/))
    .not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toMatchObject([{ fromEmail: 'ada@ready.example.com' }])
})

test('a mixed case verified From keeps its address even when it is outside the choices page', async () => {
  const { bodies } = serve('draft', [
    ...Array.from({ length: 100 }, (_, index) => sendingDomain(`ready-${index}.example.com`, true)),
    sendingDomain('second-page.example.com', true),
    sendingDomain('example.com', true),
  ])
  worker.use(readAs(broadcast('draft', { fromEmail: 'ada@Example.COM' })))
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  await screen.getByRole('button', { name: 'Advanced From override' }).click()
  const picker = screen.getByRole('combobox', { name: 'Sending domain' })
  await expect.element(picker).toHaveValue('Example.COM')
  await screen.getByRole('button', { name: 'Load more sending domains' }).click()
  await expect
    .element(screen.getByRole('button', { name: 'Load more sending domains' }))
    .not.toBeInTheDocument()
  await expect.element(picker).toHaveValue('Example.COM')
  await picker.click()
  await expect
    .element(screen.getByRole('option', { name: 'second-page.example.com' }))
    .toBeVisible()
  await userEvent.keyboard('{Escape}')
  expect(screen.getByText(/Verify Example.COM to send/i).query()).toBeNull()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toMatchObject([{ fromEmail: 'ada@Example.COM' }])
})

test('a saved From whose domain lost verification stays visible, marked, and saves as it is', async () => {
  const { bodies } = serve('draft', [sendingDomain('news.example.com', true)])

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'From')
  await screen.getByRole('button', { name: 'Advanced From override' }).click()
  await expect.element(screen.getByLabelText('From address')).toHaveValue('ada')
  await expect
    .element(screen.getByRole('combobox', { name: 'Sending domain' }))
    .toHaveValue('example.com (not verified)')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toMatchObject([{ fromEmail: 'ada@example.com' }])
})

test('identical senders can be distinguished by account, including a paused account', async () => {
  const { bodies } = serve('draft')
  const account = {
    id: testId(71),
    name: 'Newsletters',
    providerId: 'smtp',
    settingsVersion: 1,
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    canSetPause: true,
    canDelete: true,
    canCheck: true,
    senderChannels: [],
    senderBlockedBy: null,
    troubles: [],
    revision: 1,

    ...noProviderLimit(),
    wonDealsCountedSince: null,
    subscribersVouchedSince: null,
    standing: standing(),
    status: ConnectionStatus.working,
  }
  const paused = { ...account, id: testId(72), name: 'Announcements', paused: true }
  const newsletters = emailIntegration(testId(61), 'Acme', {
    config: genericEmailConfig(account.id, 'a@acme.com'),
  })
  const announcements = emailIntegration(testId(62), 'Acme', {
    config: genericEmailConfig(paused.id, 'a@acme.com'),
  })
  worker.use(
    getSiteConnectionsListMockHandler([account, paused]),
    getSiteIntegrationsListMockHandler([...INTEGRATIONS, newsletters, announcements]),
    readAs({ ...broadcast('draft'), integrationId: announcements.id }),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'From')
  const picker = screen.getByRole('combobox', { name: 'Sender' })
  await expect.element(picker).toHaveValue('a@acme.com · Acme · Announcements (unavailable)')
  await picker.click()
  await screen.getByRole('option', { name: 'a@acme.com · Acme · Newsletters' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toMatchObject([{ integrationId: newsletters.id }])
})

test('a removed explicit sender stays selected when reopening and editing the draft', async () => {
  const { bodies } = serve('draft')
  worker.use(readAs({ ...broadcast('draft'), integrationId: testId(99) }))

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  await expect
    .element(screen.getByRole('combobox', { name: 'Sender' }))
    .toHaveValue('Selected sender is unavailable')
  await openRow(screen, 'Name')
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Launch update')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ name: 'Launch update', integrationId: testId(99) }])
})

test('a saved Integration is shown, and switching back to the default clears it', async () => {
  const { bodies } = serve('draft')
  worker.use(readAs({ ...broadcast('draft'), integrationId: testId(21) }))

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  const picker = screen.getByRole('combobox', { name: 'Sender' })
  await expect.element(picker).toHaveValue('a@acme.com · Postmark')
  await picker.click()
  await screen
    .getByRole('option', { name: 'Workspace default · a@acme.com · Primary SMTP' })
    .click()
  await expect.element(picker).toHaveValue('Workspace default · a@acme.com · Primary SMTP')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toMatchObject([{ integrationId: null }])
})

// Only a draft is edited: one past it, or an archived one (ADR 0100), opens its report by its edit
// URL instead of a form whose Save would answer 409.
test.each([
  ['a sent broadcast', broadcast('sent')],
  ['an archived draft', { ...broadcast('draft'), archivedAt: '2026-01-02T00:00:00Z' }],
])('%s opens its report instead of the form', async (_, stored) => {
  serve('draft')
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(stored),
    ),
  )

  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  await expect.element(screen.getByRole('button', { name: 'Save' })).not.toBeInTheDocument()
})

const SEND_FAILED = 'Failed to send broadcast'

// Send now and the test send deliver the saved draft (ADR 0205): both wait while the form holds an
// edit, and Send now waits for the Save that stores it, then delivers what it saved.
test('Send now and the test send wait for an edit to be saved, then Send now delivers it', async () => {
  const gate = requestGate()
  const sent: string[] = []
  serve('draft')
  worker.use(
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateEmailBroadcastInput>(
      getSiteEmailBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      async () => {
        await gate.hold()
        return HttpResponse.json({ ...broadcast('draft'), name: 'Launch, edited' })
      },
    ),
    http.post<{ workspaceId: string; broadcastId: string }, RevisionInput>(
      getSiteBroadcastsSendUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        sent.push(params.broadcastId)
        return HttpResponse.json(broadcastSummary({ sendState: 'sending' }))
      },
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'Name')
  await expect.element(screen.getByRole('button', { name: 'Send test…' })).toBeEnabled()
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Launch, edited')
  await expect.element(screen.getByRole('button', { name: 'Send now…' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Send test…' })).toBeDisabled()
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  await expect.element(screen.getByRole('button', { name: 'Send now…' })).toBeDisabled()
  gate.release()

  await expect.element(screen.getByText('Broadcast updated')).toBeInTheDocument()
  await confirmSendNow(screen)
  await expect.poll(() => sent).toEqual([testId(7)])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// The time is the Workspace's clock (ADR 0206): it is sent as it was picked, and the review's
// revision with it (ADR 0119).
test("scheduling a draft posts the chosen time as the Workspace's clock reads it and opens the report", async () => {
  const bodies: unknown[] = []
  const asked: unknown[] = []
  serve('draft')
  worker.use(
    getSiteSegmentsPreviewMockHandler({
      count: 3,
      contacts: [],
      recipients: 2,
      unknownEngagement: 0,
    }),
    http.post<{ workspaceId: string }, SiteSendingWindowForecastInput>(
      getSiteSendingWindowForecastsCreateUrl(':workspaceId'),
      recording(asked, { held: 0, schedule: null }),
    ),
    http.post<{ workspaceId: string; broadcastId: string }, SiteScheduleBroadcastInput>(
      getSiteBroadcastsScheduleUrl(':workspaceId', ':broadcastId'),
      recording(bodies, broadcastSummary({ sendState: 'scheduled' })),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')
  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  // The confirmation repeats the date, the time and the zone it is read in.
  await expect
    .element(
      dialog.getByText(
        `It is sent ${formatLocalDateTime('2030-05-06T07:08', 'en')} on the workspace's clock: UTC`,
      ),
    )
    .toBeVisible()
  await expect.element(dialog.getByText(`Audience: segment ${EVERYONE.name}`)).toBeVisible()
  expect(bodies).toEqual([])
  await dialog.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(bodies).toEqual([
    { schedule: { kind: 'moment', at: '2030-05-06T07:08' }, revision: REVIEWED },
  ])
  // An email Broadcast meets no Sending window: nothing is asked of one.
  expect(asked).toEqual([])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// The Local-time form (ADR 0157) sends the date and the time of day as picked, and the confirmation
// says when the send starts and ends in the User's zone: 10:00 reaches UTC+14 first and UTC-12 last.
test('scheduling for a local time posts the union and shows the start and end of the span', async () => {
  const bodies: unknown[] = []
  serve('draft')
  worker.use(
    getSiteSegmentsPreviewMockHandler({
      count: 3,
      contacts: [],
      recipients: 2,
      unknownEngagement: 0,
    }),
    getSiteSendingWindowForecastsCreateMockHandler({
      held: 0,
      schedule: {
        kind: 'localTime',
        date: '2030-05-06',
        time: '10:00',
        startsAt: '2030-05-05T20:00:00Z',
        endsAt: '2030-05-06T22:00:00Z',
      },
    }),
    http.post<{ workspaceId: string; broadcastId: string }, SiteScheduleBroadcastInput>(
      getSiteBroadcastsScheduleUrl(':workspaceId', ':broadcastId'),
      recording(bodies, broadcastSummary({ sendState: 'scheduled' })),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleForLocalTime(screen, '2030-05-06', '10:00')

  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect
    .element(
      dialog.getByText(
        `The send starts ${formatDateTime('2030-05-05T20:00:00Z', 'en')} and ends ${formatDateTime('2030-05-06T22:00:00Z', 'en')}, in your time zone`,
      ),
    )
    .toBeVisible()
  expect(bodies).toEqual([])
  await dialog.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(bodies).toEqual([
    { schedule: { kind: 'localTime', date: '2030-05-06', time: '10:00' }, revision: REVIEWED },
  ])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// A Broadcast to a Segment through a chosen Integration is counted by the server, on that
// Integration: the figure Schedule answers too, which the confirmation shows as the review has it.
const VIPS: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'tag', name: 'vip', operator: 'has' }],
}

const VIP_SEGMENT: SiteSegmentResource = {
  archivedAt: null,
  id: testId(9),
  name: 'VIPs',
  condition: VIPS,
  authors: [],
  revision: 3,
  version: 1,
  ...TIMESTAMPS,
}

test('a saved audience outside the first page survives search, paging and an unrelated save', async () => {
  serve('draft')
  let stored: Omit<ReturnType<typeof broadcast>, 'segmentId'> &
    Pick<SiteUpdateEmailBroadcastInput, 'segmentId'> = {
    ...broadcast('draft'),
    segmentId: VIP_SEGMENT.id,
  }
  const saved: unknown[] = []
  const listedSegment = { ...EVERYONE, uses: 0 }
  const birthday = { ...listedSegment, id: testId(110), name: 'Birthday subscribers' }
  const recentBirthday = { ...listedSegment, id: testId(111), name: 'Recent birthday subscribers' }
  const firstPage = Array.from({ length: 25 }, (_, i) => ({
    ...listedSegment,
    id: testId(200 + i),
    name: `Birthday segment ${i + 1}`,
  }))
  const pages = new Map([
    ['|1', page([listedSegment, ...firstPage.slice(1)], 102)],
    ['Birthday|1', page(firstPage, 26)],
    ['Birthday|2', { ...page([recentBirthday], 26), page: 2 }],
    ['Recent|1', page([recentBirthday, birthday])],
  ])
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(stored),
    ),
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateEmailBroadcastInput>(
      getSiteEmailBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      async ({ request }) => {
        const body = zSiteUpdateEmailBroadcastInput.parse(await request.json())
        stored = { ...stored, name: body.name, segmentId: body.segmentId }
        saved.push(body)
        return HttpResponse.json(stored)
      },
    ),
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      ({ params }) =>
        HttpResponse.json(
          answerOf(
            new Map([
              [VIP_SEGMENT.id, VIP_SEGMENT],
              [recentBirthday.id, recentBirthday],
            ]),
            params.segmentId,
          ),
        ),
    ),
    http.get<{ workspaceId: string }>(getSiteSegmentsListUrl(':workspaceId'), ({ request }) => {
      const query = new URL(request.url).searchParams
      return HttpResponse.json(
        answerOf(pages, `${query.get('search') ?? ''}|${query.get('page') ?? '1'}`),
      )
    }),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  const audience = screen.getByRole('combobox', { name: 'Audience' })
  const search = screen.getByRole('searchbox', { name: 'Search segments' })
  const savedRow = screen.getByRole('button', { name: 'To VIPs' })

  await expect.element(savedRow).toBeVisible()
  await openRow(screen, 'Name')
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Spring launch')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => saved)
    .toEqual([expect.objectContaining({ name: 'Spring launch', segmentId: VIP_SEGMENT.id })])

  await savedRow.click()
  await expect.element(audience).toHaveValue('VIPs')
  await expectAccessible()
  await search.fill('Birthday')
  await screen.getByRole('button', { name: 'Load more segments' }).click()
  await expect.element(audience).toHaveValue('VIPs')
  await expect.element(savedRow).toBeVisible()
  await audience.click()
  await expect.element(screen.getByRole('option', { name: recentBirthday.name })).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await search.fill('')
  await audience.click()
  await expect.element(screen.getByRole('option', { name: 'All contacts' })).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await search.fill('Recent')
  await audience.click()
  await screen.getByRole('option', { name: recentBirthday.name }).click()
  await expect.element(audience).toHaveValue(recentBirthday.name)
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => saved)
    .toEqual([
      expect.objectContaining({ name: 'Spring launch', segmentId: VIP_SEGMENT.id }),
      expect.objectContaining({ name: 'Spring launch', segmentId: recentBirthday.id }),
    ])
  await expect.element(screen.getByRole('button', { name: 'Send now…' })).toBeEnabled()

  await screen.unmount()
  const reopened = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await expect
    .element(reopened.screen.getByRole('button', { name: `To ${recentBirthday.name}` }))
    .toBeVisible()
})

test('an inaccessible saved audience never uses a label from the suggestion page', async () => {
  serve('draft')
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () => siteRefusal(403, { fields: {}, form: 'Forbidden' }),
    ),
    getSiteSegmentsListMockHandler(page([{ ...EVERYONE, name: 'Private segment', uses: 0 }])),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByRole('button', { name: 'To Segment unavailable' })).toBeVisible()
  await openRow(screen, 'To')
  const audience = screen.getByRole('combobox', { name: 'Audience' })
  await expect.element(audience).toHaveValue('Segment unavailable')
  await audience.click()
  await expect.element(screen.getByText('Private segment')).not.toBeInTheDocument()
})

test('a temporarily failed selected audience read can be retried', async () => {
  serve('draft')
  const gate = requestGate()
  const answer = inTurn(
    () => siteRefusal(503, { fields: {}, form: 'Temporarily unavailable' }),
    () => HttpResponse.json(EVERYONE),
  )
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      async () => {
        await gate.hold()
        return answer()
      },
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await gate.received
  await expect
    .element(screen.getByRole('button', { name: 'To Loading selected segment' }))
    .toBeVisible()
  gate.release()
  await expect
    .element(screen.getByRole('button', { name: 'To Could not load selected segment' }))
    .toBeVisible()
  await openRow(screen, 'To')
  await screen.getByRole('button', { name: 'Retry loading selected segment' }).click()
  await expect.element(screen.getByRole('button', { name: 'To All contacts' })).toBeVisible()
  await expect
    .element(screen.getByRole('combobox', { name: 'Audience' }))
    .toHaveValue('All contacts')
})

// The test send opens from the action row; its form is in a dropdown.
async function openTestSend(screen: Screen) {
  await screen.getByRole('button', { name: 'Send test…' }).click()
}

test('a test send posts the typed address and confirms without navigating', async () => {
  const bodies: unknown[] = []
  serve('draft')
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, SiteTestSendEmailBroadcastInput>(
      getSiteEmailBroadcastsTestSendUrl(':workspaceId', ':broadcastId'),
      recording(bodies, { from: 'hello@acme.test', captured: false, sender: 'integration' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByLabelText('Send a test to').fill('qa@example.com')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Test email sent')).toBeInTheDocument()
  await expect.element(screen.getByText('Sent from hello@acme.test')).toBeInTheDocument()
  await expect.element(screen.getByText(/platform's own address/)).not.toBeInTheDocument()
  expect(bodies).toEqual([{ email: 'qa@example.com' }])
  expect(router.state.location.pathname).toBe(EDIT_ROUTE.initialPath)
  expect(router.state.location.search).toEqual({})
})

// The lint's warnings of a save (ADR 0040), as the server words them: never a refusal.
const missingAlt = {
  code: 'missing_alt' as const,
  message: 'Image has no alt text',
  element: '<img src="https://cdn.example.com/hero.png">',
}

// The review of what is about to be armed (ADR 0132): every author since the last Schedule or Send,
// who last changed the Segment, and every host the message reaches. Names come as the API sends
// them; the client's name and host are what the client declared.
const personalToken: Author = {
  kind: 'api_token',
  user: { id: testId(3), name: 'Mel Rowe' },
  token: { id: testId(4), name: 'Nightly sync' },
  ...WRITES,
}

const workspaceToken: Author = {
  kind: 'api_token',
  token: { id: testId(8), name: 'Shop integration' },
  ...WRITES,
}

const PER_RECIPIENT_URL = 'https://{{ contact.shop }}/cart?a=1&b=2'

const REVIEW: SiteBroadcastReview = {
  revision: REVIEWED,
  segmentId: EVERYONE.id,
  authors: [
    agentConnectionAuthor('agent.example'),
    inAppAuthor('Ada Lovelace'),
    personalToken,
    workspaceToken,
  ],
  segmentAuthor: inAppAuthor('Grace Hopper'),
  hosts: [
    { host: 'acme.com', new: false, uses: [HostUse.link] },
    { host: 'shopfront.io', new: true, uses: [HostUse.link, HostUse.image] },
    { new: false, uses: [HostUse.link], url: PER_RECIPIENT_URL },
  ],
  recipients: 37,
  refusals: [],
  warnings: [],
}

// A link whose host a merge tag decides shows the URL exactly as it was written.
test('scheduling shows the review and its Content checks beside the count, a new host marked, and still schedules', async () => {
  const bodies: unknown[] = []
  serve('draft')
  worker.use(
    readAs({ ...broadcast('draft'), segmentId: VIP_SEGMENT.id }),
    getSiteSegmentsListMockHandler(page([{ ...VIP_SEGMENT, uses: 0 }])),
    getSiteSegmentsGetMockHandler(VIP_SEGMENT),
    getSiteBroadcastsReviewMockHandler({
      ...REVIEW,
      segmentId: VIP_SEGMENT.id,
      warnings: [
        { code: 'content', message: missingAlt.message, finding: missingAlt, figures: {} },
      ],
    }),
    http.post<{ workspaceId: string; broadcastId: string }, SiteScheduleBroadcastInput>(
      getSiteBroadcastsScheduleUrl(':workspaceId', ':broadcastId'),
      recording(bodies, broadcastSummary({ sendState: 'scheduled' })),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect.element(dialog.getByText(/37 recipients/)).toBeVisible()
  const authors = dialog.getByRole('list', { name: 'Authors' })
  await expect.element(authors.getByText('Agent connection acting for Lena Park')).toBeVisible()
  await expect.element(authors.getByText('Example Agent', { exact: true })).toBeVisible()
  await expect.element(authors.getByText('agent.example', { exact: true })).toBeVisible()
  await expect.element(authors.getByText('Ada Lovelace in the app')).toBeVisible()
  await expect.element(authors.getByText('API token Nightly sync of Mel Rowe')).toBeVisible()
  await expect.element(authors.getByText('API token Shop integration')).toBeVisible()
  await expect
    .element(
      dialog.getByRole('list', { name: 'Segment last changed by' }).getByText(/Grace Hopper/),
    )
    .toBeVisible()
  const hosts = dialog.getByRole('list', { name: 'Hosts' }).getByRole('listitem')
  const acme = hosts.filter({ hasText: 'acme.com' })
  const shopfront = hosts.filter({ hasText: 'shopfront.io' })
  await expect.element(acme.getByText('acme.com', { exact: true })).toBeVisible()
  await expect.element(acme.getByText('New', { exact: true })).not.toBeInTheDocument()
  await expect.element(shopfront.getByText('shopfront.io', { exact: true })).toBeVisible()
  await expect.element(shopfront.getByText('New', { exact: true })).toBeVisible()
  const perRecipient = hosts.filter({ hasText: 'Decided per recipient' })
  await expect.element(perRecipient.getByText(PER_RECIPIENT_URL, { exact: true })).toBeVisible()
  await expect.element(dialog.getByText('Image has no alt text')).toBeVisible()
  await expectAccessible()
  await expect.element(dialog.getByText(missingAlt.element)).toBeVisible()
  expect(bodies).toEqual([])

  await dialog.getByRole('button', { name: 'Schedule broadcast' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([{ schedule: { kind: 'moment', at: '2030-05-06T07:08' }, revision: REVIEWED }])
})

// Each confirmation reads the review afresh (spec story 29): reopened at once, Send now and Schedule
// do not show the review an earlier opening read, which an edit by someone else may have outdated.
test('every Send now and Schedule confirmation reads the review again', async () => {
  const reviewed: string[] = []
  serve('draft')
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastsReviewUrl(':workspaceId', ':broadcastId'),
      ({ params }) => {
        reviewed.push(params.broadcastId)
        return HttpResponse.json(REVIEW)
      },
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()
  const send = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect.element(send.getByRole('list', { name: 'Authors' })).toBeVisible()
  await send.getByRole('button', { name: 'Cancel' }).click()
  await screen.getByRole('button', { name: 'Send now…' }).click()
  await expect.element(send.getByRole('list', { name: 'Authors' })).toBeVisible()
  await send.getByRole('button', { name: 'Cancel' }).click()
  await scheduleAt(screen, '2030-05-07T12:00')
  const schedule = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect.element(schedule.getByRole('list', { name: 'Authors' })).toBeVisible()

  expect(reviewed).toEqual([testId(7), testId(7), testId(7)])
})

// The review is asked about the start the form names (ADR 0272), so another time shows other warnings.
test('the review is read for the time chosen, and another time changes its warning', async () => {
  const overLimit: ReviewWarning = {
    code: 'provider_limit',
    message: 'over the Provider limit',
    figures: {
      recipients: 3,
      perDay: 5,
      finishesAt: '2030-05-07T08:00:00Z',
      connection: { id: testId(9), name: 'Main SMTP' },
    },
  }
  const warningsAt = new Map<string | null, ReviewWarning[]>([
    ['2030-05-06T07:08', [overLimit]],
    ['2030-05-09T07:08', []],
  ])
  serve('draft')
  worker.use(
    getSiteBroadcastsReviewMockHandler(({ request }) =>
      reviewOf({
        recipients: 3,
        warnings: answerOf(warningsAt, new URL(request.url).searchParams.get('at')),
      }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })

  await scheduleAt(screen, '2030-05-06T07:08')
  await expect.element(dialog.getByText(/Main SMTP/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()

  await pickBroadcastTime(screen, '2030-05-09T07:08')
  await screen.getByRole('button', { name: 'Schedule…' }).click()

  await expect.element(dialog.getByText(/3 recipients/)).toBeVisible()
  await expect.element(dialog.getByText(/Main SMTP/)).not.toBeInTheDocument()
})

// The review lists every refusal Schedule would answer (ADR 0272): the confirmation shows them all
// and offers no confirm, and the ones that name a field land on it too, as a refused Save's do. A
// field in a closed row is out of sight (ADR 0205): the row says it in place of what it holds, with
// no toast.
test('a draft the server would refuse lists every refusal, placed on its fields too', async () => {
  const sent: unknown[] = []
  serve('draft')
  worker.use(
    getSiteBroadcastsReviewMockHandler(
      reviewOf({
        refusals: [
          { message: 'Choose who it goes to', field: 'segmentId' },
          {
            message: 'From must be on a verified domain',
            field: 'fromEmail',
          },
          { code: 'postal_address_required', message: 'Set a postal address' },
        ],
      }),
    ),
    http.post<{ workspaceId: string; broadcastId: string }, RevisionInput>(
      getSiteBroadcastsSendUrl(':workspaceId', ':broadcastId'),
      recording(sent, broadcastSummary({ sendState: 'sending' })),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect.element(dialog.getByText('Choose who it goes to')).toBeVisible()
  await expect.element(dialog.getByText('From must be on a verified domain')).toBeVisible()
  await expect.element(dialog.getByText('Set a postal address')).toBeVisible()
  await expect.element(dialog.getByRole('button', { name: 'Send broadcast' })).toBeDisabled()
  await expect.element(dialog.getByText(/recipients? now/)).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect
    .element(screen.getByRole('button', { name: /^To Choose who it goes to/, expanded: false }))
    .toBeInTheDocument()
  await expect
    .element(
      screen.getByRole('button', {
        name: /^From From must be on a verified domain/,
        expanded: false,
      }),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByText(SEND_FAILED)).not.toBeInTheDocument()
  expect(sent).toEqual([])
})

// The time is picked on the Workspace's clock (ADR 0206), which the field names, and the Send row
// shows it as it was picked, whatever zone the browser is in.
test("a time is picked on the Workspace's clock and shown as it was picked", async () => {
  serve('draft')
  worker.use(getSiteWorkspacesListMockHandler([{ ...WORKSPACE, timezone: 'America/New_York' }]))
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'Send')
  await pickBroadcastTime(screen, '2030-05-06T07:08')
  await expect.element(screen.getByText("On the workspace's clock: America/New_York")).toBeVisible()

  await expect
    .element(
      screen.getByRole('button', {
        name: `Send ${formatDateTime('2030-05-06T07:08:00Z', 'en', 'UTC')}`,
      }),
    )
    .toBeInTheDocument()
})
