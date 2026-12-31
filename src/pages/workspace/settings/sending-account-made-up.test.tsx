import { http, HttpResponse } from 'msw'
import type { HttpResponseResolver } from 'msw'
import { expect, test } from 'vitest'

import type {
  ConnectionCheck,
  ConnectionOptionsInput,
  SiteIntegrationResource,
  SiteCreateIntegrationInput,
  SiteSaveIntegrationCredentialsInput,
  SiteUpdateIntegrationInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsCheckMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsCheckUrl,
  getSiteConnectionsGetUrl,
  getSiteConnectionsSenderOptionsUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import {
  getSiteIntegrationsListMockHandler,
  getSiteIntegrationsGetMockHandler,
} from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import {
  getSiteIntegrationsTestSendUrl,
  getSiteIntegrationsCreateUrl,
  getSiteIntegrationsSaveCredentialsUrl,
  getSiteIntegrationsUpdateUrl,
} from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSetupChecklistGetMockHandler } from '../../../generated/site-orval/site-setup-checklist/site-setup-checklist.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { standing, testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount } from '../../../test/routeMount.ts'
import {
  connection,
  genericSender,
  madeUpBotProvider,
  madeUpProvider,
  refusedStanding,
} from '../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { NewSenderModal } from './new-sending-account-sender.tsx'
import { SendingAccountPage } from './sending-account.tsx'
import { SenderModal } from './sending-sender.tsx'

// An account of a Provider the frontend has never heard of (ADR 0319): its page, its senders and their
// modals are drawn from its manifest alone.
const provider = madeUpProvider
const account = connection(10, provider.providerId, {
  name: 'Main workspace',
  senderChannels: ['email', 'sms'],
})
const workspace = workspacePayload({ permissions: ['integrations:manage'] })
const workspaceId = workspace.id

const news: SiteIntegrationResource = {
  ...genericSender(
    1,
    { providerId: provider.providerId, connectionId: account.id, address: 'news@example.com' },
    { isDefault: true },
  ),
  editableSettings: {
    config: {
      kind: 'generic',
      providerId: provider.providerId,
      connectionId: account.id,
      channel: 'email',
      values: { from: 'news@example.com' },
    },
  },
}

const available: ConnectionCheck = {
  access: 'available',
  permissions: [],
  features: [],
  warnings: [],
}
const refused: ConnectionCheck = {
  access: 'unavailable',
  issue: 'invalidCredentials',
  permissions: [],
  features: [],
  warnings: [],
}

const ready = {
  id: news.id,
  name: news.name,
  channel: 'email' as const,
  status: 'ready' as const,
  transactionalReady: true,
  routeReady: true,
  routeHold: null,
  needsPostalAddress: false,
  needsConsent: false,
}

function serve(
  senders: SiteIntegrationResource[],
  check: HttpResponseResolver<{ workspaceId: string; connectionId: string }>,
) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteConnectionsListMockHandler([account]),
    getSiteConnectionsGetMockHandler(account),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
      check,
    ),
    getSiteIntegrationsListMockHandler(senders),
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    getSiteSetupChecklistGetMockHandler({
      dismissed: false,
      completedAt: null,
      senders: senders.length > 0 ? [ready] : [],
    }),
  )
}

const params = { workspaceId, providerId: provider.providerId, accountId: account.id }

async function renderAccount() {
  return renderWithRouter(<SendingAccountPage />, {
    ...routeMount(accountRoute, params),
    destinations: [
      { route: newSenderRoute, ui: <NewSenderModal /> },
      { route: senderRoute, ui: <SenderModal /> },
    ],
  })
}

test('draws the account of a made-up Provider: status with its popover, findings, readiness and senders', async () => {
  const sent: string[] = []
  serve([news], () => HttpResponse.json(refused))
  worker.use(
    getSiteConnectionsGetMockHandler({
      ...account,
      status: 'provider_refused',
      standing: refusedStanding,
    }),
    http.post<{ workspaceId: string; integrationId: string }>(
      getSiteIntegrationsTestSendUrl(':workspaceId', ':integrationId'),
      ({ params: { integrationId } }) => {
        sent.push(integrationId)
        return HttpResponse.json({
          from: 'news@example.com',
          sender: 'integration',
          captured: false,
        })
      },
    ),
  )
  const { screen } = await renderAccount()

  await expect
    .element(screen.getByRole('heading', { level: 1, name: 'Main workspace' }))
    .toBeVisible()
  // The status is one word; why is in its popover.
  await screen.getByRole('button', { name: 'Access refused' }).click()
  await expect
    .element(screen.getByText('The Provider refused the saved credentials.'))
    .toBeVisible()

  // What the check found is the rows of the Access section, a problem a line under its value.
  const access = screen.getByRole('region', { name: 'Access' })
  await expect.element(access.getByText('Account access')).toBeVisible()
  await expect.element(access.getByText('Unavailable')).toBeVisible()
  await expect
    .element(
      access.getByText(
        'These credentials were refused. Check them, or create new ones where they were issued, then replace them here.',
      ),
    )
    .toBeVisible()
  await expect.element(access.getByRole('button', { name: 'Edit account name' })).toBeVisible()

  // Readiness has the test send in its header, and its outcome is a toast.
  const readiness = screen.getByRole('region', { name: 'Readiness' })
  await expect.element(readiness.getByText('Ready for marketing email')).toBeVisible()
  await readiness.getByRole('button', { name: 'Send a test email from news@example.com' }).click()
  await expect.element(screen.getByText('Test email sent from news@example.com')).toBeVisible()
  expect(sent).toEqual([news.id])

  const senders = screen.getByRole('region', { name: 'Senders' })
  const row = senders.getByRole('row', { name: /news@example.com/ })
  await expect.element(row.getByText('Default')).toBeVisible()
  await expectAccessible()
})

test('checks again keeping the last report on screen while the button spins, and says the outcome in a toast', async () => {
  // The reports come in turn; the gate holds the second one back.
  const gate = requestGate()
  const nextReport = inTurn<Response | Promise<Response>>(
    () => HttpResponse.json(available),
    async () => {
      await gate.hold()
      return HttpResponse.json(refused)
    },
  )
  serve([news], nextReport)
  const { screen } = await renderAccount()

  const access = screen.getByRole('region', { name: 'Access' })
  await expect.element(access.getByText('Available', { exact: true })).toBeVisible()
  const again = access.getByRole('button', { name: 'Check again' })
  await again.click()
  await expect.element(again).toHaveAttribute('data-loading', 'true')
  await expect.element(access.getByText('Available', { exact: true })).toBeVisible()

  gate.release()
  await expect.element(screen.getByText('The access check finished.')).toBeVisible()
  await expect.element(access.getByText('Unavailable')).toBeVisible()
  await expect.element(again).not.toHaveAttribute('data-loading')
})

test('adds a sender in a modal at its own address and goes back to the account', async () => {
  const created: unknown[] = []
  serve([], () => HttpResponse.json(available))
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateIntegrationInput>(
      getSiteIntegrationsCreateUrl(':workspaceId'),
      recording(created, news, 201),
    ),
  )
  const { screen, router } = await renderWithRouter(<NewSenderModal />, {
    ...routeMount(newSenderRoute, params),
    destinations: [{ route: accountRoute, ui: <SendingAccountPage /> }],
  })
  // The modal's own address opens it over the account's page.
  await expect.element(screen.getByRole('dialog', { name: 'Add sender' })).toBeVisible()
  await screen.getByText('Email', { exact: true }).click()
  await screen.getByRole('textbox', { name: 'From' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => created)
    .toMatchObject([
      {
        config: {
          kind: 'generic',
          providerId: provider.providerId,
          connectionId: account.id,
          channel: 'email',
          values: { from: 'news@example.com' },
        },
      },
    ])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      `/workspaces/${workspaceId}/settings/sending-providers/${provider.providerId}/accounts/${account.id}`,
    )
})

test('Close asks before it drops a half-typed new sender, and asks once', async () => {
  serve([], () => HttpResponse.json(available))
  const { screen, router } = await renderWithRouter(<NewSenderModal />, {
    ...routeMount(newSenderRoute, params),
    destinations: [{ route: accountRoute, ui: <SendingAccountPage /> }],
  })
  await screen.getByText('Email', { exact: true }).click()
  await screen.getByRole('textbox', { name: 'From' }).fill('half@example.com')

  await screen
    .getByRole('dialog', { name: 'Add sender' })
    .getByRole('button', { name: 'Close' })
    .last()
    .click()
  await screen
    .getByRole('dialog', { name: 'Leave without saving?' })
    .getByRole('button', { name: 'Leave' })
    .click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(
    `/workspaces/${workspaceId}/settings/sending-providers/${provider.providerId}/accounts/${account.id}`,
  )
})

test('changes a sender in its modal at its own address, with its status, default and Provider limit', async () => {
  const saved: unknown[] = []
  serve([news], () => HttpResponse.json(available))
  worker.use(
    getSiteIntegrationsGetMockHandler(news),
    http.put<{ workspaceId: string; integrationId: string }, SiteSaveIntegrationCredentialsInput>(
      getSiteIntegrationsSaveCredentialsUrl(':workspaceId', ':integrationId'),
      recording(saved, news),
    ),
  )
  const { screen, router } = await renderWithRouter(<SenderModal />, {
    ...routeMount(senderRoute, { ...params, senderId: news.id }),
    destinations: [{ route: accountRoute, ui: <SendingAccountPage /> }],
  })

  const dialog = screen.getByRole('dialog', { name: news.name })
  await expect.element(dialog).toBeVisible()
  await expect.element(dialog.getByText('Default', { exact: true })).toBeVisible()
  await expect.element(dialog.getByText('Provider limit')).toBeVisible()
  await dialog.getByRole('textbox', { name: 'From' }).fill('hello@example.com')
  await dialog.getByRole('button', { name: 'Save sender' }).click()
  await expect
    .poll(() => saved)
    .toEqual([
      {
        config: {
          kind: 'generic',
          providerId: provider.providerId,
          connectionId: account.id,
          channel: 'email',
          values: { from: 'hello@example.com' },
        },
      },
    ])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      `/workspaces/${workspaceId}/settings/sending-providers/${provider.providerId}/accounts/${account.id}`,
    )
})

const schemaWithTitle = (title: string) =>
  JSON.stringify({
    type: 'object',
    required: ['mailbox'],
    'x-identity': ['mailbox'],
    properties: {
      mailbox: { type: 'string', title, 'x-options': { source: 'directory' } },
    },
  })

test('shows the saved identity and the warning with its Channel field title', async () => {
  const lookups: unknown[] = []
  const config = {
    kind: 'generic' as const,
    providerId: provider.providerId,
    connectionId: account.id,
    channel: 'email' as const,
    values: { mailbox: 'news@example.com' },
    address: 'news@example.com',
  }
  const sender: SiteIntegrationResource = {
    ...news,
    provider: provider.providerId,
    config,
    editableSettings: { config },
    warnings: [{ code: 'settingNotFound', property: 'mailbox' }],
  }
  serve([sender], () => HttpResponse.json(available))
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...provider,
        useSchemas: {
          smsSend: schemaWithTitle('Delivery number'),
          emailSend: schemaWithTitle('Directory mailbox'),
        },
      },
    ]),
    getSiteIntegrationsGetMockHandler(sender),
    http.post<{ workspaceId: string; connectionId: string }, ConnectionOptionsInput>(
      getSiteConnectionsSenderOptionsUrl(':workspaceId', ':connectionId'),
      async ({ request, params: { connectionId } }) => {
        lookups.push({ connectionId, lookup: await request.json() })
        return HttpResponse.json({
          options: [{ value: 'news@example.com', label: 'News' }],
          nextPageToken: '',
        })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <SenderModal />,
    routeMount(senderRoute, { ...params, senderId: sender.id }),
  )
  const dialog = screen.getByRole('dialog', { name: sender.name })
  await expect
    .element(dialog.getByRole('button', { name: 'Directory mailbox not found' }))
    .toBeVisible()
  await expect
    .element(dialog.getByRole('combobox', { name: /^Directory mailbox/ }))
    .toHaveValue('News')
  expect(lookups).toContainEqual({
    connectionId: account.id,
    lookup: { channel: 'email', field: 'mailbox', dependencies: {}, pageToken: '', search: '' },
  })
})

test('a sender row of the table opens its modal, and its menu sets the default', async () => {
  const second = { ...news, id: testId(2), name: 'Second', isDefault: false }
  const defaults: unknown[] = []
  serve([news, second], () => HttpResponse.json(available))
  worker.use(
    getSiteIntegrationsGetMockHandler(second),
    http.put<{ workspaceId: string; integrationId: string }, SiteUpdateIntegrationInput>(
      getSiteIntegrationsUpdateUrl(':workspaceId', ':integrationId'),
      recording(defaults, second),
    ),
  )
  const { screen, router } = await renderAccount()

  const senders = screen.getByRole('region', { name: 'Senders' })
  const row = senders.getByRole('row', { name: /Second/ })
  await row.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Disable sender' })).toBeVisible()
  await screen.getByRole('menuitem', { name: 'Set as default' }).click()
  await expect.poll(() => defaults).toEqual([{ isDefault: true }])

  await row.getByRole('link', { name: 'Second' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      `/workspaces/${workspaceId}/settings/sending-providers/${provider.providerId}/accounts/${account.id}/senders/${second.id}`,
    )
  await expect.element(screen.getByRole('dialog', { name: 'Second' })).toBeVisible()
})

test('the header says the server’s status, and the Access section what the check found', async () => {
  serve([news], () => HttpResponse.json(available))
  worker.use(
    getSiteConnectionsGetMockHandler({
      ...account,
      status: 'needs_attention',
      standing: standing({ warnings: ['providerSilent'] }),
    }),
  )
  const { screen } = await renderAccount()

  await screen.getByRole('button', { name: 'Needs attention' }).click()
  await expect
    .element(screen.getByText('The provider has not answered this account for over an hour.'))
    .toBeVisible()
  await expect.element(screen.getByRole('alert').filter({ hasText: 'Not answering' })).toBeVisible()
  const access = screen.getByRole('region', { name: 'Access' })
  await expect.element(access.getByText('Available')).toBeVisible()
})

test('an account of a Provider that takes one sender offers no second sender once it has one', async () => {
  const bot = connection(11, madeUpBotProvider.providerId, {
    name: 'News bot',
    senderChannels: [],
    senderBlockedBy: 'hasSender',
  })
  const botSender = genericSender(
    2,
    {
      providerId: madeUpBotProvider.providerId,
      connectionId: bot.id,
      address: '@news_bot',
      channel: 'telegram',
    },
    { isDefault: true },
  )
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsCatalogMockHandler([madeUpBotProvider]),
    getSiteConnectionsListMockHandler([bot]),
    getSiteConnectionsGetMockHandler(bot),
    getSiteConnectionsCheckMockHandler(available),
    getSiteIntegrationsListMockHandler([botSender]),
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    getSiteSetupChecklistGetMockHandler({ dismissed: false, completedAt: null, senders: [] }),
  )
  const { screen } = await renderWithRouter(
    <SendingAccountPage />,
    routeMount(accountRoute, {
      workspaceId,
      providerId: madeUpBotProvider.providerId,
      accountId: bot.id,
    }),
  )

  const senders = screen.getByRole('region', { name: 'Senders' })
  await expect.element(senders.getByRole('row', { name: /@news_bot/ })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add sender' })).not.toBeInTheDocument()
})

test('the checked account permissions control which senders can be added after rechecking', async () => {
  const denied: ConnectionCheck = {
    ...available,
    features: [
      { capability: 'emailSend', availability: 'unavailable', issue: 'permissionDenied' },
      { capability: 'smsSend', availability: 'unavailable', issue: 'permissionDenied' },
    ],
  }
  const restored: ConnectionCheck = {
    ...available,
    features: [
      { capability: 'emailSend', availability: 'available' },
      { capability: 'smsSend', availability: 'unknown' },
    ],
  }
  serve(
    [],
    inTurn(
      () => HttpResponse.json(denied),
      () => HttpResponse.json(restored),
    ),
  )
  const { screen } = await renderAccount()
  await expect.element(screen.getByText('Send email')).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add sender' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Check again' }).click()
  await expect.element(screen.getByText('Unverified')).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add sender' })).toBeVisible()
})

test.each([
  { blockedBy: 'paused', words: 'This account is paused. Resume it to add a sender.' },
  {
    blockedBy: 'hasSender',
    words: 'This account already has its one sender, so no other can be added',
  },
  {
    blockedBy: 'providerUnavailable',
    words: 'This provider is not available, so no sender can be added',
  },
] as const)(
  'an account the server takes no sender on ($blockedBy) has no Add sender, and its address says why',
  async ({ blockedBy, words }) => {
    serve([], () => HttpResponse.json(available))
    worker.use(
      getSiteConnectionsGetMockHandler({
        ...account,
        senderChannels: [],
        senderBlockedBy: blockedBy,
      }),
    )
    const { screen } = await renderWithRouter(<NewSenderModal />, {
      ...routeMount(newSenderRoute, params),
      destinations: [{ route: accountRoute, ui: <SendingAccountPage /> }],
    })

    const dialog = screen.getByRole('dialog', { name: 'Add sender' })
    await expect.element(dialog.getByText(words)).toBeVisible()
    await dialog.getByRole('link', { name: 'Close' }).click()
    await expect.element(screen.getByText('This account has no senders yet.')).toBeVisible()
    await expect.element(screen.getByRole('link', { name: 'Add sender' })).not.toBeInTheDocument()
  },
)

test('the dialog closes after saving the sender that fills the account', async () => {
  serve([], () => HttpResponse.json(available))
  const read = inTurn(
    () => HttpResponse.json(account),
    () => HttpResponse.json({ ...account, senderChannels: [], senderBlockedBy: 'hasSender' }),
  )
  worker.use(
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      read,
    ),
    http.post<{ workspaceId: string }, SiteCreateIntegrationInput>(
      getSiteIntegrationsCreateUrl(':workspaceId'),
      recording([], news, 201),
    ),
  )
  const { screen, router } = await renderWithRouter(<NewSenderModal />, {
    ...routeMount(newSenderRoute, params),
    destinations: [{ route: accountRoute, ui: <SendingAccountPage /> }],
  })
  await screen.getByRole('textbox', { name: 'From' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      `/workspaces/${workspaceId}/settings/sending-providers/${provider.providerId}/accounts/${account.id}`,
    )
})

test('an account whose check finds SMS unavailable still offers its other Channels', async () => {
  serve([], () =>
    HttpResponse.json({
      ...available,
      features: [{ capability: 'smsSend', availability: 'unavailable' }],
    } satisfies ConnectionCheck),
  )
  const { screen } = await renderWithRouter(<NewSenderModal />, routeMount(newSenderRoute, params))

  await expect.element(screen.getByRole('textbox', { name: 'From' })).toBeVisible()
  await expect.element(screen.getByText('SMS', { exact: true })).not.toBeInTheDocument()
})

test('the dialog of an account whose check takes every Channel away shows what it found', async () => {
  serve([], () => HttpResponse.json(refused))
  const { screen } = await renderWithRouter(<NewSenderModal />, routeMount(newSenderRoute, params))

  await expect.element(screen.getByText('Account access')).toBeVisible()
  await expect.element(screen.getByText('Unavailable')).toBeVisible()
})

test.each([
  {
    button: 'of the readiness section',
    send: async (screen: Awaited<ReturnType<typeof renderAccount>>['screen']) => {
      const readiness = screen.getByRole('region', { name: 'Readiness' })
      await readiness
        .getByRole('button', { name: 'Send a test email from news@example.com' })
        .click()
    },
  },
  {
    button: "of a sender's row",
    send: async (screen: Awaited<ReturnType<typeof renderAccount>>['screen']) => {
      const senders = screen.getByRole('region', { name: 'Senders' })
      await senders.getByRole('button', { name: 'More actions' }).click()
      await screen.getByRole('menuitem', { name: 'Test sender' }).click()
    },
  },
])('the test send button $button says when the System sender sent it', async ({ send }) => {
  serve([news], () => HttpResponse.json(available))
  worker.use(
    http.post<{ workspaceId: string; integrationId: string }>(
      getSiteIntegrationsTestSendUrl(':workspaceId', ':integrationId'),
      () => HttpResponse.json({ from: 'noreply@example.com', sender: 'system', captured: false }),
    ),
  )
  const { screen } = await renderAccount()

  await send(screen)

  await expect
    .element(screen.getByText(/Test email sent by the System sender from noreply@example\.com/))
    .toBeVisible()
})
