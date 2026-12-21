import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage, userEvent } from 'vitest/browser'

import { SiteUpdateEmailBroadcastInput as zSiteUpdateEmailBroadcastInput } from '../../../generated/site-orval/forms.ts'
import { HostUse } from '../../../generated/site-orval/models.ts'
import type {
  Author,
  SiteBroadcastReview,
  BroadcastSendState,
  SegmentCondition,
  SiteUpdateEmailBroadcastInput,
  SiteSegmentResource,
  RevisionInput,
  SiteScheduleBroadcastInput,
  SiteSendingWindowForecastInput,
  SiteTestSendEmailBroadcastInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteBroadcastsReviewMockHandler,
  getSiteSendingWindowForecastsCreateMockHandler,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import {
  getSiteEmailBroadcastsUpdateUrl,
  getSiteBroadcastsSendUrl,
  getSiteBroadcastsListUrl,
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
import { getSiteTemplatesListUrl } from '../../../generated/site-orval/site-templates/site-templates.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as emailEditRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/edit.tsx'
import { Route as emailReportRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/report.tsx'
import { answerOf, inTurn, revisionChanged } from '../../../test/answers.ts'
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
  DEFAULT_STYLE,
  TIMESTAMPS,
  broadcastSummary,
  emailIntegration,
  genericEmailConfig,
  page,
  paragraphBlocks,
  noProviderLimit,
  standing,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { pickBroadcastTime } from '../../../test/pickBroadcastTime.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount } from '../../../test/routeMount.ts'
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

// An email Broadcast as email's endpoint reads it (ADR 0210); content overrides fields of its email
// content.
function broadcast(sendState: string, content: Record<string, unknown> = {}) {
  return {
    id: testId(7),
    name: 'Launch',
    content: {
      channel: 'email',
      subject: 'Hello',
      previewText: '',
      style: DEFAULT_STYLE,
      fromName: 'Ada',
      fromEmail: 'ada@example.com',
      body: '<p></p>',
      doc: null,
      ...content,
    },
    sendState,
    revision: 1,
    segmentId: EVERYONE.id,
    segmentVersion: null,
    topicId: null,
    integrationId: null,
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

function empty() {
  return HttpResponse.json(page([]))
}

function sendingDomain(domain: string, verified: boolean) {
  return { id: domain, domain, dkimSelector: 'sphericon', verified }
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
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), empty),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast(sendState)),
    ),
    http.get<{ workspaceId: string }>(getSiteTemplatesListUrl(':workspaceId'), empty),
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

// A Save sends the Broadcast as the form holds it (ADR 0203, ADR 0206): an emptied text is empty,
// and the rest is written back as it was read.
test('editing a draft; a cleared sender name is sent empty and the rest as it was read', async () => {
  const { bodies } = serve('draft')

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'Name')
  await expect
    .element(screen.getByRole('textbox', { name: 'Name', exact: true }))
    .toHaveValue('Launch')
  await openRow(screen, 'From')
  await screen.getByRole('button', { name: 'Advanced From override' }).click()
  await expect.element(screen.getByLabelText('From name')).toHaveValue('Ada')
  await screen.getByLabelText('From name').fill('')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([broadcast('draft', { fromName: '' })])
  await expect.element(screen.getByText('Broadcast updated')).toBeInTheDocument()
})

test('a draft can be sent now', async () => {
  serve('draft')
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  const send = screen.getByRole('button', { name: 'Send now…' })
  await expect.element(send).toBeEnabled()
  await send.click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Send this broadcast now?' }))
    .toBeVisible()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Send this broadcast now?' })
    .getByRole('button', { name: 'Send broadcast' })
    .click()

  await expect.element(screen.getByText('Broadcast is sending')).toBeInTheDocument()
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// The Send cap's warning is the review's (ADR 0272): the dialog words it from its figures, the
// finish time the server worked out in the Workspace's time zone, and Send now stays open.
test('a draft larger than the Send cap is warned about in the dialog and can still be sent now', async () => {
  serve('draft')
  worker.use(
    getSiteBroadcastsReviewMockHandler(
      reviewOf({
        recipients: 2500,
        warnings: [
          {
            code: 'send_cap',
            message:
              'The Send cap lets out 1000 messages per 24 hours, fewer than the 2500 recipients.',
            figures: { recipients: 2500, perDay: 1000, finishesAt: '2030-05-08T07:08:00Z' },
          },
        ],
      }),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'To')
  await expect.element(screen.getByText(/more than the Send cap/)).not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Send now…' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect
    .element(
      dialog.getByText(
        /lets out 1,000 messages per 24 hours, fewer than the 2,500 recipients, so the broadcast would finish by .*2030/,
      ),
    )
    .toBeVisible()
  await dialog.getByRole('button', { name: 'Send broadcast' }).click()

  await expect.element(screen.getByText('Broadcast is sending')).toBeInTheDocument()
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

const DOC = paragraphBlocks('Hello there')

// The server renders the body from the document (ADR 0218): the form sends the Broadcast as it holds
// it, the body it was read with beside the document, which the server does not read (ADR 0206).
test('saving a broadcast written in the editor sends its document beside the body it was read with', async () => {
  const { bodies } = serve('draft')
  worker.use(
    workspaces,
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast('draft', { body: '<p>Hello there</p>', doc: DOC })),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByText('Hello there')).toBeVisible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([broadcast('draft', { body: '<p>Hello there</p>', doc: DOC })])
})

// Send now saves an edited draft first; one the editor opened untouched is not saved again.
test('a broadcast written in the editor opens clean: Send now asks without a Save', async () => {
  const written = broadcast('draft', { body: '<p>Hello there</p>', doc: DOC })
  const saves: unknown[] = []
  serve('draft')
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(written),
    ),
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

test('a refused save shows the reason the server gave', async () => {
  serve('draft')
  worker.use(
    workspaces,
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast('draft', { doc: DOC })),
    ),
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateEmailBroadcastInput>(
      getSiteEmailBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(400, { fields: {}, form: 'heading level 9 is not allowed' }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('heading level 9 is not allowed')).toBeInTheDocument()
})

test('the From is a local part on a verified Sending domain', async () => {
  const { bodies } = serve('draft', [
    sendingDomain('news.example.com', true),
    sendingDomain('pending.example.com', false),
  ])
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast('draft', { fromName: '', fromEmail: '' })),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  await screen.getByRole('button', { name: 'Advanced From override' }).click()
  await screen.getByLabelText('From address').fill('news')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ content: { channel: 'email', fromEmail: 'news@news.example.com' } }])
})

test('a verified domain at row 101 is offered without verifying a different From', async () => {
  const { bodies } = serve('draft', [
    sendingDomain('pending.example.com', false),
    ...Array.from({ length: 99 }, (_, index) =>
      sendingDomain(`pending-${index}.example.com`, false),
    ),
    sendingDomain('ready.example.com', true),
  ])
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast('draft', { fromEmail: 'ada@PENDING.example.com' })),
    ),
  )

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
  await expect
    .poll(() => bodies)
    .toMatchObject([{ content: { fromEmail: 'ada@ready.example.com' } }])
})

test('a mixed case From stays selected when its exact lookup fails', async () => {
  serve('draft')
  const read = Promise.withResolvers<undefined>()
  const answers = new Map<string | null, () => Response | Promise<Response>>([
    [null, () => HttpResponse.json(page([sendingDomain('other.example.com', true)]))],
    [
      'Example.COM',
      async () => {
        await read.promise
        return new HttpResponse(null, { status: 503 })
      },
    ],
  ])
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast('draft', { fromEmail: 'ada@Example.COM' })),
    ),
    http.get<{ workspaceId: string }>(
      getSiteSendingDomainsListUrl(':workspaceId'),
      async ({ request }) => answerOf(answers, new URL(request.url).searchParams.get('domain'))(),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  await screen.getByRole('button', { name: 'Advanced From override' }).click()
  const picker = screen.getByRole('combobox', { name: 'Sending domain' })
  await expect.element(screen.getByText(/Checking verification for Example.COM/i)).toBeVisible()
  await expect.element(picker).toHaveValue('Example.COM')
  read.resolve(undefined)
  await expect
    .element(screen.getByText(/Could not check verification for Example.COM/i))
    .toBeVisible()
  await expect.element(picker).toHaveValue('Example.COM')
  expect(screen.getByText(/Verify Example.COM to send/i).query()).toBeNull()
})

test('a mixed case verified From keeps its address even when it is outside the choices page', async () => {
  const { bodies } = serve('draft', [
    ...Array.from({ length: 100 }, (_, index) => sendingDomain(`ready-${index}.example.com`, true)),
    sendingDomain('second-page.example.com', true),
    sendingDomain('example.com', true),
  ])
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast('draft', { fromEmail: 'ada@Example.COM' })),
    ),
  )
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
  await expect.poll(() => bodies).toMatchObject([{ content: { fromEmail: 'ada@Example.COM' } }])
})

test('a workspace with no verified Sending domain sees a hint with a link to set one up', async () => {
  serve('draft', [sendingDomain('pending.example.com', false)])
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast('draft', { fromName: '', fromEmail: '' })),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')

  await expect
    .element(screen.getByText(/A sending domain must be verified to send/))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Domains' })).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Advanced From override' }).click()
  await expect.element(screen.getByLabelText('From address')).toBeDisabled()
})

test('a Broadcast sent through the Test inbox needs no verified Sending domain and shows no hint', async () => {
  serve('draft', [])
  const lookups: (string | null)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(
      getSiteSendingDomainsListUrl(':workspaceId'),
      ({ request }) => {
        lookups.push(new URL(request.url).searchParams.get('domain'))
        return HttpResponse.json(page([]))
      },
    ),
    getSiteIntegrationsListMockHandler([
      ...INTEGRATIONS,
      emailIntegration(testId(40), 'Inbox', {
        provider: 'generic',
        builtIn: true,
        config: {
          kind: 'generic',
          providerId: 'inbox',
          channel: 'email',
          values: {},
          address: '',
        },
      }),
    ]),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...broadcast('draft', { fromEmail: 'ada@pending.example.com' }),
          integrationId: testId(40),
        }),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')

  await expect.element(screen.getByRole('combobox', { name: 'Sender' })).toBeInTheDocument()
  await expect.element(screen.getByText(/sending domain must be verified/)).not.toBeInTheDocument()
  await expect
    .element(screen.getByText(/Verify pending.example.com to send/))
    .not.toBeInTheDocument()
  expect(lookups.filter(Boolean)).toEqual([])
})

test('a Broadcast naming no Integration shows no hint when the Channel default is the Test inbox', async () => {
  serve('draft', [])
  worker.use(
    getSiteIntegrationsListMockHandler([
      emailIntegration(testId(40), 'Inbox', {
        provider: 'generic',
        builtIn: true,
        isDefault: true,
        config: {
          kind: 'generic',
          providerId: 'inbox',
          channel: 'email',
          values: {},
          address: '',
        },
      }),
    ]),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast('draft', { fromName: '', fromEmail: '' })),
    ),
  )

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')

  await expect.element(screen.getByRole('combobox', { name: 'Sender' })).toBeInTheDocument()
  await expect.element(screen.getByText(/sending domain must be verified/)).not.toBeInTheDocument()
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

  await expect.poll(() => bodies).toMatchObject([{ content: { fromEmail: 'ada@example.com' } }])
})

test('the Integration a broadcast sends through is chosen among the email ones and saved', async () => {
  const { bodies } = serve('draft')

  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  const picker = screen.getByRole('combobox', { name: 'Sender' })
  await expect.element(picker).toHaveValue('Workspace default · a@acme.com · Primary SMTP')
  await picker.click()
  const smsGatewayOption = screen.getByRole('option', { name: 'SMS gateway' }).elements()
  expect(smsGatewayOption).toEqual([])
  await screen.getByRole('option', { name: 'a@acme.com · Postmark' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toMatchObject([{ integrationId: testId(21) }])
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
    orderSubscriptionState: 'inactive' as const,
    ...noProviderLimit(),
    standing: standing(),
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
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ ...broadcast('draft'), integrationId: announcements.id }),
    ),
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
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ ...broadcast('draft'), integrationId: testId(99) }),
    ),
  )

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
  worker.use(
    workspaces,
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ ...broadcast('draft'), integrationId: testId(21) }),
    ),
  )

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

// The draft the edit page opens.
function serveDraft() {
  serve('draft')
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast('draft')),
    ),
  )
}

// Send now delivers the saved draft (ADR 0205): it waits while the form holds an edit, until a Save
// stores it.
test('Send now waits for an edit to be saved, then asks', async () => {
  const saves: unknown[] = []
  serveDraft()
  worker.use(
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateEmailBroadcastInput>(
      getSiteEmailBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      recording(saves, { ...broadcast('draft'), name: 'Launch, edited', revision: 2 }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'Name')
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Launch, edited')
  await expect.element(screen.getByRole('button', { name: 'Send now…' })).toBeDisabled()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => saves).toMatchObject([{ name: 'Launch, edited' }])
  await screen.getByRole('button', { name: 'Send now…' }).click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Send this broadcast now?' }))
    .toBeVisible()
})

// A Save blocks the form (ADR 0205): Send now waits for it, then delivers what it saved.
test('Send now waits for a pending Save, then delivers what it saved', async () => {
  const gate = requestGate()
  const sent: string[] = []
  serveDraft()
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
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Launch, edited')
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
  serveDraft()
  worker.use(
    getSiteSegmentsPreviewMockHandler({ count: 3, recipients: 2, unknownEngagement: 0 }),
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
  await dialog.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(bodies).toEqual([
    { schedule: { kind: 'moment', at: '2030-05-06T07:08' }, revision: REVIEWED },
  ])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// The Local-time form (ADR 0157) sends the date and the time of day as picked, and the confirmation
// says when the send starts and ends in the User's zone: 10:00 reaches UTC+14 first and UTC-12 last.
test('scheduling for a local time posts the union and shows the start and end of the span', async () => {
  const bodies: unknown[] = []
  serveDraft()
  worker.use(
    getSiteSegmentsPreviewMockHandler({ count: 3, recipients: 2, unknownEngagement: 0 }),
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

// A local time whose start has come is a 409 local_time_passed: its detail names the earliest date.
test('a local time that has passed shows the detail of the 409', async () => {
  serveDraft()
  worker.use(
    getSiteSegmentsPreviewMockHandler({ count: 3, recipients: 2, unknownEngagement: 0 }),
    http.post<{ workspaceId: string; broadcastId: string }, SiteScheduleBroadcastInput>(
      getSiteBroadcastsScheduleUrl(':workspaceId', ':broadcastId'),
      () =>
        siteRefusal(409, {
          fields: {},
          form: 'That time has passed in every zone; the earliest date is 2030-05-07',
          code: 'local_time_passed',
        }),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleForLocalTime(screen, '2030-05-06', '10:00')
  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await dialog.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect
    .element(
      dialog.getByText('That time has passed in every zone; the earliest date is 2030-05-07'),
    )
    .toBeVisible()
  expect(router.state.location.pathname).toBe(EDIT_ROUTE.initialPath)
})

// The form needs its date and time of day before it asks.
test('a local time with no date is refused at its field before anything is asked', async () => {
  serveDraft()
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'Send')
  await screen.getByText('At a time').click()
  await screen.getByLabelText("Local time in each recipient's zone").click()
  await screen.getByRole('button', { name: 'Schedule…' }).click()

  await expect
    .element(screen.getByRole('dialog', { name: 'Schedule this broadcast?' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByLabelText('Date', { exact: true })).toBeInvalid()
})

// The confirmation names the audience the Broadcast is about to be pinned to (ADR 0316), with its
// Condition, so the person confirming sees who it reaches.
test('the schedule confirmation names the audience segment and its condition', async () => {
  serveDraft()
  worker.use(
    getSiteBroadcastsReviewMockHandler(reviewOf({ recipients: 1234 })),
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () => HttpResponse.json(EVERYONE),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect.element(dialog.getByText(`Audience: segment ${EVERYONE.name}`)).toBeVisible()
})

// Schedule first shows the Recipients the saved Broadcast would take now (ADR 0149), on a Workspace
// without a Send cap too: the count its review carries (ADR 0272). Nothing is scheduled until it is
// confirmed.
test('scheduling first shows the recipients counted now, without a Send cap', async () => {
  const bodies: unknown[] = []
  serveDraft()
  worker.use(
    getSiteBroadcastsReviewMockHandler(reviewOf({ recipients: 1234 })),
    http.post<{ workspaceId: string; broadcastId: string }, SiteScheduleBroadcastInput>(
      getSiteBroadcastsScheduleUrl(':workspaceId', ':broadcastId'),
      recording(bodies, broadcastSummary({ sendState: 'scheduled' })),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  await expect.element(screen.getByText(/1,234 recipients/)).toBeVisible()
  expect(bodies).toEqual([])
  await screen.getByRole('button', { name: 'Schedule broadcast' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([{ schedule: { kind: 'moment', at: '2030-05-06T07:08' }, revision: REVIEWED }])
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
  serveDraft()
  let stored: Omit<ReturnType<typeof broadcast>, 'segmentId'> &
    Pick<SiteUpdateEmailBroadcastInput, 'segmentId'> = {
    ...broadcast('draft'),
    segmentId: VIP_SEGMENT.id,
  }
  const saved: unknown[] = []
  const birthday = { ...EVERYONE, id: testId(110), name: 'Birthday subscribers' }
  const recentBirthday = { ...EVERYONE, id: testId(111), name: 'Recent birthday subscribers' }
  const firstPage = Array.from({ length: 25 }, (_, i) => ({
    ...EVERYONE,
    id: testId(200 + i),
    name: `Birthday segment ${i + 1}`,
  }))
  const pages = new Map([
    ['|1', page([EVERYONE, ...firstPage.slice(1)], 102)],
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
  serveDraft()
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () => siteRefusal(403, { fields: {}, form: 'Forbidden' }),
    ),
    getSiteSegmentsListMockHandler(page([{ ...EVERYONE, name: 'Private segment' }])),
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
  serveDraft()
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

test("scheduling a Segment's broadcast shows the recipients its review counted", async () => {
  serve('draft')
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({
          ...broadcast('draft'),
          segmentId: VIP_SEGMENT.id,
          integrationId: testId(21),
        }),
    ),
    getSiteSegmentsListMockHandler(page([VIP_SEGMENT])),
    getSiteSegmentsGetMockHandler(VIP_SEGMENT),
    getSiteBroadcastsReviewMockHandler(reviewOf({ recipients: 37 })),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  await expect.element(screen.getByText(/37 recipients/)).toBeVisible()
})

// An email Broadcast meets no Sending window: nothing is asked or said of one.
test('scheduling an email broadcast says nothing of a Sending window', async () => {
  const asked: unknown[] = []
  serveDraft()
  worker.use(
    getSiteBroadcastsReviewMockHandler(reviewOf({ recipients: 10 })),
    http.post<{ workspaceId: string }, SiteSendingWindowForecastInput>(
      getSiteSendingWindowForecastsCreateUrl(':workspaceId'),
      recording(asked, { held: 0, schedule: null }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T21:00')

  await expect.element(screen.getByText(/10 recipients/)).toBeVisible()
  await expect.element(screen.getByText(/sending window/i)).not.toBeInTheDocument()
  expect(asked).toEqual([])
})

test('a refused Send now shows the error toast and stays on the page', async () => {
  serveDraft()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, RevisionInput>(
      getSiteBroadcastsSendUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(409, { fields: {}, form: 'Already sending' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await confirmSendNow(screen)

  await expect.element(screen.getByText(SEND_FAILED)).toBeInTheDocument()
  await expect.element(screen.getByText('Already sending')).toBeInTheDocument()
  expect(router.state.location.pathname).toBe(EDIT_ROUTE.initialPath)
  expect(router.state.location.search).toEqual({})
})

// The Send is the form's submit (ADR 0228): a refusal of the write itself that names a field lands
// on it as a refused Save's does, after the review passed and the confirmation was answered.
test("a Send now refused at a field shows in the closed To row's place, with no toast", async () => {
  serveDraft()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, RevisionInput>(
      getSiteBroadcastsSendUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(400, { fields: { segmentId: 'Choose who it goes to' } }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await confirmSendNow(screen)

  await expect
    .element(screen.getByRole('button', { name: /^To Choose who it goes to/, expanded: false }))
    .toBeInTheDocument()
  await expect.element(screen.getByText(SEND_FAILED)).not.toBeInTheDocument()
})

// Send now names the revision its review was read on (ADR 0119). A draft changed since (its segment
// set through the API, say) is refused: nothing is sent, the page stays, and the refusal is said.
test('Send now names the revision its review was read on, and a draft changed since is refused and said so', async () => {
  const bodies: unknown[] = []
  serveDraft()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, RevisionInput>(
      getSiteBroadcastsSendUrl(':workspaceId', ':broadcastId'),
      recording(bodies, revisionChanged),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await confirmSendNow(screen)

  await expect.poll(() => bodies).toEqual([{ revision: REVIEWED }])
  await expect.element(screen.getByText(SEND_FAILED)).toBeInTheDocument()
  expect(router.state.location.pathname).toBe(EDIT_ROUTE.initialPath)
  expect(router.state.location.search).toEqual({})
})

// The test send opens from the action row; its form is in a dropdown.
async function openTestSend(screen: Screen) {
  await screen.getByRole('button', { name: 'Send test…' }).click()
}

// A test usually goes to its author: the address starts as the signed-in User's (src/test/worker.ts).
test('a test send goes to the signed-in User unless another address is typed', async () => {
  const bodies: unknown[] = []
  serveDraft()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, SiteTestSendEmailBroadcastInput>(
      getSiteEmailBroadcastsTestSendUrl(':workspaceId', ':broadcastId'),
      recording(bodies, { from: 'noreply@sphericon.test', captured: false, sender: 'system' }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await expect.element(screen.getByLabelText('Send a test to')).toHaveValue('user@example.test')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.poll(() => bodies).toEqual([{ email: 'user@example.test' }])
})

// A test sends the saved Broadcast, so it waits while the editor holds changes, as Send now does.
test('the test send waits while the editor holds unsaved changes', async () => {
  serveDraft()
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByRole('button', { name: 'Send test…' })).toBeEnabled()
  await openRow(screen, 'Name')
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Launch, edited')

  await expect.element(screen.getByRole('button', { name: 'Send test…' })).toBeDisabled()
})

test('a test send posts the typed address and confirms without navigating', async () => {
  const bodies: unknown[] = []
  serveDraft()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, SiteTestSendEmailBroadcastInput>(
      getSiteEmailBroadcastsTestSendUrl(':workspaceId', ':broadcastId'),
      recording(bodies, { from: 'noreply@sphericon.test', captured: false, sender: 'system' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByLabelText('Send a test to').fill('qa@example.com')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Test email sent')).toBeInTheDocument()
  await expect.element(screen.getByText(/Sent from noreply@sphericon\.test/)).toBeInTheDocument()
  expect(bodies).toEqual([{ email: 'qa@example.com' }])
  expect(router.state.location.pathname).toBe(EDIT_ROUTE.initialPath)
  expect(router.state.location.search).toEqual({})
})

test('a test send captured by a Test inbox says it was not sent to the address named', async () => {
  serveDraft()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, SiteTestSendEmailBroadcastInput>(
      getSiteEmailBroadcastsTestSendUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ from: 'hello@acme.test', captured: true, sender: 'integration' }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByLabelText('Send a test to').fill('qa@example.com')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect
    .element(screen.getByText('Captured in your Test inbox, not sent to the address you named'))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/Sent from/)).not.toBeInTheDocument()
})

test("a test send the System sender made explains that its From is not the contacts'", async () => {
  serveDraft()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, SiteTestSendEmailBroadcastInput>(
      getSiteEmailBroadcastsTestSendUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json({ from: 'noreply@sphericon.test', captured: false, sender: 'system' }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect
    .element(
      screen.getByText(/Until a sending domain is verified this is the platform's own address/),
    )
    .toBeInTheDocument()
})

test('a test send through the Workspace Integration shows its From without the System sender hint', async () => {
  serveDraft()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, SiteTestSendEmailBroadcastInput>(
      getSiteEmailBroadcastsTestSendUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ from: 'hello@acme.test', captured: false, sender: 'integration' }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Sent from hello@acme.test')).toBeInTheDocument()
  await expect.element(screen.getByText(/platform's own address/)).not.toBeInTheDocument()
})

test('a rejected test send shows the error toast', async () => {
  serveDraft()
  worker.use(
    http.post<{ workspaceId: string; broadcastId: string }, SiteTestSendEmailBroadcastInput>(
      getSiteEmailBroadcastsTestSendUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(400, { fields: {}, form: 'No integration' }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByLabelText('Send a test to').fill('qa@example.com')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText(SEND_FAILED)).toBeInTheDocument()
})

// The lint's warnings of a save (ADR 0040), as the server words them: never a refusal.
const missingAlt = {
  code: 'missing_alt' as const,
  message: 'Image has no alt text',
  element: '<img src="https://cdn.example.com/hero.png">',
}

test('a save updates the warning count and hovering reveals its findings', async () => {
  serve('draft')
  const warned = () => ({ ...broadcast('draft'), revision: 2, warnings: [missingAlt] })
  let stored = broadcast('draft')
  worker.use(
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateEmailBroadcastInput>(
      getSiteEmailBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      () => {
        stored = warned()
        return HttpResponse.json(warned())
      },
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(stored),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Subject')).toHaveValue('Hello')
  await expect.element(screen.getByText('Image has no alt text')).not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Broadcast updated')).toBeInTheDocument()
  const controls = screen.getByRole('region', { name: 'Message', exact: true })
  await expect.element(controls.getByRole('button', { name: 'Preview', exact: true })).toBeVisible()
  const warnings = controls.getByRole('button', { name: '1 content warning' })
  await expect.element(warnings).toHaveTextContent('1')
  await expect.element(screen.getByText(missingAlt.message)).not.toBeInTheDocument()
  await warnings.hover()
  await expect.element(screen.getByText('Image has no alt text')).toBeVisible()
  await expect.element(screen.getByText(missingAlt.element)).toBeVisible()
})

test('scheduling shows the Content checks of the review and still schedules', async () => {
  const bodies: unknown[] = []
  serve('draft')
  worker.use(
    getSiteBroadcastsReviewMockHandler(
      reviewOf({
        recipients: 2,
        warnings: [
          { code: 'content', message: missingAlt.message, finding: missingAlt, figures: {} },
        ],
      }),
    ),
    http.post<{ workspaceId: string; broadcastId: string }, SiteScheduleBroadcastInput>(
      getSiteBroadcastsScheduleUrl(':workspaceId', ':broadcastId'),
      recording(bodies, broadcastSummary({ sendState: 'scheduled' })),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect.element(dialog.getByText('Image has no alt text')).toBeVisible()
  await expectAccessible()
  await expect.element(dialog.getByText(missingAlt.element)).toBeVisible()
  await dialog.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(bodies).toEqual([
    { schedule: { kind: 'moment', at: '2030-05-06T07:08' }, revision: REVIEWED },
  ])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// The review of what is about to be armed (ADR 0132): every author since the last Schedule or Send,
// who last changed the Segment, and every host the message reaches. Names come as the API sends
// them; the client's name and host are what the client declared.
const WRITES = { firstWriteAt: '2030-01-01T10:00:00Z', lastWriteAt: '2030-01-02T10:00:00Z' }

const inApp = (name: string): Author => ({ kind: 'user', user: { name }, ...WRITES })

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

const agent = (host: string | null): Author => ({
  kind: 'agent_connection',
  user: { id: testId(5), name: 'Lena Park' },
  token: { id: testId(6), name: 'Example Agent' },
  client: { name: 'Example Agent', host },
  ...WRITES,
})

const PER_RECIPIENT_URL = 'https://{{ contact.shop }}/cart?a=1&b=2'

// A review with nothing to read but what a test says: the Recipients and the refusals.
function reviewOf(over: Partial<SiteBroadcastReview>): SiteBroadcastReview {
  return {
    revision: REVIEWED,
    authors: [],
    hosts: [],
    recipients: 0,
    refusals: [],
    warnings: [],
    ...over,
  }
}

const REVIEW: SiteBroadcastReview = {
  revision: REVIEWED,
  authors: [agent('agent.example'), inApp('Ada Lovelace'), personalToken, workspaceToken],
  segmentAuthor: inApp('Grace Hopper'),
  hosts: [
    { host: 'acme.com', new: false, uses: [HostUse.link] },
    { host: 'shopfront.io', new: true, uses: [HostUse.link, HostUse.image] },
    { new: false, uses: [HostUse.link], url: PER_RECIPIENT_URL },
  ],
  recipients: 37,
  refusals: [],
  warnings: [],
}

test('scheduling shows the review beside the count, a new host marked, and still schedules', async () => {
  const bodies: unknown[] = []
  serve('draft')
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ ...broadcast('draft'), segmentId: VIP_SEGMENT.id }),
    ),
    getSiteSegmentsListMockHandler(page([VIP_SEGMENT])),
    getSiteSegmentsGetMockHandler(VIP_SEGMENT),
    getSiteBroadcastsReviewMockHandler(REVIEW),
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
  expect(bodies).toEqual([])

  await dialog.getByRole('button', { name: 'Schedule broadcast' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([{ schedule: { kind: 'moment', at: '2030-05-06T07:08' }, revision: REVIEWED }])
})

// An Agent connection whose client declared no host says so, and a link whose host a merge tag decides
// shows the URL exactly as it was written.
test('the review shows a client with no host and a per-recipient link as written', async () => {
  serveDraft()
  worker.use(
    getSiteBroadcastsReviewMockHandler(
      reviewOf({ authors: [agent(null)], hosts: REVIEW.hosts, recipients: 2 }),
    ),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect
    .element(dialog.getByRole('list', { name: 'Authors' }).getByText('no host'))
    .toBeVisible()
  const perRecipient = dialog
    .getByRole('list', { name: 'Hosts' })
    .getByRole('listitem')
    .filter({ hasText: 'Decided per recipient' })
  await expect.element(perRecipient.getByText('Decided per recipient')).toBeVisible()
  await expect.element(perRecipient.getByText(PER_RECIPIENT_URL, { exact: true })).toBeVisible()
  await expect.element(dialog.getByText('Segment last changed by')).not.toBeInTheDocument()
})

// Send now is not the unreviewed path: it asks first, with the same review, and sends only once
// confirmed. Cancel sends nothing.
test('Send now asks for confirmation with the review and sends only once confirmed', async () => {
  const sent: unknown[] = []
  serveDraft()
  worker.use(
    getSiteBroadcastsReviewMockHandler({ ...REVIEW, recipients: 2 }),
    http.post<{ workspaceId: string; broadcastId: string }, RevisionInput>(
      getSiteBroadcastsSendUrl(':workspaceId', ':broadcastId'),
      recording(sent, broadcastSummary({ sendState: 'sending' })),
    ),
  )
  const { screen, router } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect.element(dialog.getByText(/2 recipients/)).toBeVisible()
  await expect
    .element(dialog.getByRole('list', { name: 'Authors' }).getByText('Ada Lovelace in the app'))
    .toBeVisible()
  await expect
    .element(dialog.getByRole('list', { name: 'Hosts' }).getByText('shopfront.io', { exact: true }))
    .toBeVisible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(sent).toEqual([])

  await screen.getByRole('button', { name: 'Send now…' }).click()
  await screen
    .getByRole('dialog', { name: 'Send this broadcast now?' })
    .getByRole('button', { name: 'Send broadcast' })
    .click()

  await expect.poll(() => sent).toEqual([{ revision: REVIEWED }])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// Each confirmation reads the review afresh (spec story 29): reopened at once, Send now and Schedule
// do not show the review an earlier opening read, which an edit by someone else may have outdated.
test('every Send now and Schedule confirmation reads the review again', async () => {
  const reviewed: string[] = []
  serveDraft()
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

// The review lists every refusal Schedule would answer (ADR 0272): the confirmation shows them all
// and offers no confirm, and the ones that name a field land on it too, as a refused Save's do. A
// field in a closed row is out of sight (ADR 0205): the row says it in place of what it holds, with
// no toast.
test('a draft the server would refuse lists every refusal, placed on its fields too', async () => {
  const sent: unknown[] = []
  serveDraft()
  worker.use(
    getSiteBroadcastsReviewMockHandler({
      revision: REVIEWED,
      authors: [],
      hosts: [],
      warnings: [],
      refusals: [
        { message: 'Choose who it goes to', field: 'segmentId' },
        {
          message: 'From must be on a verified domain',
          field: 'content.fromEmail',
        },
        { code: 'postal_address_required', message: 'Set a postal address' },
      ],
    }),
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

// A review that lists the missing Consent statement (ADR 0268) leads to where it is given.
test('a missing consent statement is listed with a link to the workspace settings', async () => {
  serveDraft()
  worker.use(
    getSiteBroadcastsReviewMockHandler({
      revision: REVIEWED,
      authors: [],
      hosts: [],
      warnings: [],
      refusals: [{ code: 'consent_statement_required', message: 'State that your list agreed' }],
    }),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect
    .element(dialog.getByRole('listitem'))
    .toHaveTextContent('State that your list agreed State it in the workspace settings')
  await expect
    .element(dialog.getByRole('link', { name: 'State it in the workspace settings' }))
    .toHaveAttribute('href', expect.stringContaining('/settings'))
  await expect.element(dialog.getByRole('button', { name: 'Send broadcast' })).toBeDisabled()
})

// The time is picked on the Workspace's clock (ADR 0206), which the field names, and the Send row
// shows it as it was picked, whatever zone the browser is in.
test("a time is picked on the Workspace's clock and shown as it was picked", async () => {
  serveDraft()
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

// Schedule asks for its time first: without one, nothing is reviewed or scheduled.
test('Schedule without a time asks for one and schedules nothing', async () => {
  const reviewed: string[] = []
  serveDraft()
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

  await openRow(screen, 'Send')
  await screen.getByText('At a time').click()
  await screen.getByRole('button', { name: 'Schedule…' }).click()

  await expect
    .element(screen.getByLabelText('Schedule for'))
    .toHaveAttribute('aria-invalid', 'true')
  expect(reviewed).toEqual([])
})

test("the header links to the broadcast's report", async () => {
  serveDraft()
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Report' })).toHaveAttribute('href', REPORT)
})

// Email's endpoint finds no Broadcast of another Channel (ADR 0210): an SMS Broadcast's id at the
// email edit path is the not-found page, as an address no route matches.
test('an SMS broadcast at the email edit path shows the not-found page', async () => {
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(404, { fields: {}, form: 'Not found' }),
    ),
  )

  await renderApp(EDIT_ROUTE.initialPath)

  await expect.element(browserPage.getByRole('heading', { name: 'Page not found' })).toBeVisible()
  await expectAccessible()
})
