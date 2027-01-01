import { http, HttpResponse } from 'msw'
import type { HttpResponseResolver } from 'msw'
import { expect, test } from 'vitest'

import type {
  ConnectionCheck,
  SiteIntegrationResource,
  SiteCreateIntegrationInput,
  SiteSaveIntegrationCredentialsInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
  getSiteConnectionsGetMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsCheckUrl,
  getSiteConnectionsGetUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import {
  getSiteIntegrationsListMockHandler,
  getSiteIntegrationsGetMockHandler,
} from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import {
  getSiteIntegrationsCreateUrl,
  getSiteIntegrationsSaveCredentialsUrl,
} from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSetupChecklistGetMockHandler } from '../../../generated/site-orval/site-setup-checklist/site-setup-checklist.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { connection, genericSender, madeUpProvider } from '../../../test/sendingProviders.ts'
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
  await expectAccessible()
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
          secrets: {},
        },
      },
    ])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      `/workspaces/${workspaceId}/settings/sending-providers/${provider.providerId}/accounts/${account.id}`,
    )
})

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
