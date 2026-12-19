import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteConnectionsGet,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsList,
  handleSiteSendingDomainsList,
  handleSiteSetupChecklistGet,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId.tsx'
import { Route as credentialsRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/credentials.tsx'
import { Route as noticesRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/delivery-notifications.tsx'
import { answerOf } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  page,
  testId,
  TIMESTAMPS,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { DeliveryNotificationsPage } from './delivery-notifications.tsx'
import { RepairSenderCredentialsPage } from './sender-credentials.tsx'
import { SendingProvidersPage } from './sending-providers.tsx'
import { SendingSenderPage } from './sending-sender.tsx'

beforeEach(() => {
  worker.use(
    handleSiteConnectionsCatalog({ body: [] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsList({ body: [] }),
  )
})

const workspace = workspacePayload({
  postalAddress: null,
})

const telegramBot: SiteIntegrationResource = {
  discardedAt: null,
  id: testId(8),
  name: 'News bot',
  channel: 'telegram',
  provider: 'telegram',
  enabled: true,
  isDefault: true,
  maxPerSecond: null,
  maxPerDay: null,
  providerLimit: {
    perSecond: { limit: 30, source: 'provider' },
    perDay: { limit: null, source: null },
    sentLast24h: 0,
    warnings: [],
  },
  attachmentSettings: { kind: 'connectedTelegram' },
  config: { kind: 'telegram', token: '', botId: 7000000001, username: 'acme_news_bot' },
  inbound: { adapter: 'telegram' },
  lastDeliveryNoticeAt: null,
  inboundAdapters: [],
  revision: 1,
  hookUrl: 'https://app.test/hooks/omik_bot',
  ...TIMESTAMPS,
}

test('a link to an Integration offers to connect a Telegram bot when none is available', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['integrations:manage'] }] }),
    handleSiteIntegrationsList({ body: [telegramBot] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsGet({ body: telegramBot }),
    handleSiteSendingDomainsList({
      body: page([]),
    }),
    handleSiteAuditList(() => problem(402)),
  )
  const mount = routeMount(credentialsRoute, {
    workspaceId: workspace.id,
    senderId: telegramBot.id,
  })

  const { screen, router } = await renderWithRouter(<RepairSenderCredentialsPage />, {
    ...mount,
    destinations: [{ route: senderRoute, ui: <SendingSenderPage /> }],
  })

  await expect
    .element(screen.getByRole('heading', { name: 'Sender settings for News bot' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Connect a Telegram bot' }))
    .toHaveAttribute('href', '/workspaces/101/settings/sending-providers?setup=telegram')
  await expectAccessible()
  await screen.getByRole('link', { name: 'Close' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/${workspace.id}/settings/sending-providers/senders/${telegramBot.id}`)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
})

test('credentials require permission to manage integrations', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: [] }] }),
    handleSiteIntegrationsGet({ body: telegramBot }),
  )
  const { screen } = await renderWithRouter(
    <RepairSenderCredentialsPage />,
    routeMount(credentialsRoute, { workspaceId: workspace.id, senderId: telegramBot.id }),
  )
  await expect.element(screen.getByText(/You need permission to manage integrations/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Save sender' })).not.toBeInTheDocument()
})

test('a direct link to a deleted integration shows the missing page', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['integrations:manage'] }] }),
    handleSiteIntegrationsGet(() => problem(404)),
  )
  const { screen } = await renderWithRouter(
    <RepairSenderCredentialsPage />,
    routeMount(credentialsRoute, { workspaceId: workspace.id, senderId: telegramBot.id }),
  )
  await expect.element(screen.getByText('404', { exact: true })).toBeVisible()
})

test('a repair link focuses the sender that needs attention', async () => {
  const sender = emailIntegration(testId(1), 'Custom SES')
  const other = emailIntegration(testId(2), 'Other relay')
  const senders = new Map([
    [sender.id, sender],
    [other.id, other],
  ])
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteIntegrationsGet(({ params }) => HttpResponse.json(answerOf(senders, params.id))),
    handleSiteSetupChecklistGet({ body: { dismissed: false, completedAt: null, senders: [] } }),
    handleSiteSendingDomainsList({ body: page([]) }),
  )
  const mount = routeMount(senderRoute, { workspaceId: workspace.id, senderId: sender.id })

  const { screen } = await renderWithRouter(<SendingSenderPage />, mount)

  await expect.element(screen.getByRole('heading', { name: sender.name })).toBeVisible()
  await expect.element(screen.getByText(other.name)).not.toBeInTheDocument()
})

test('a link to an Integration opens its inbound settings, where its inbound adapter is set', async () => {
  const customSes = emailIntegration(testId(1), 'Custom SES', {
    hookUrl: 'https://app.test/hooks/omik_one',
  })
  const other = emailIntegration(testId(2), 'Other relay')
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['integrations:manage'] }] }),
    handleSiteIntegrationsList({ body: [other, customSes] }),
    handleSiteIntegrationsGet({ body: customSes }),
    handleSiteSendingDomainsList({ body: page([]) }),
    handleSiteAuditList(() => problem(402)),
  )
  const { screen, router } = await renderWithRouter(<DeliveryNotificationsPage />, {
    ...routeMount(noticesRoute, { workspaceId: workspace.id, senderId: customSes.id }),
    destinations: [{ route: Route, ui: <SendingProvidersPage /> }],
  })

  await expect
    .element(screen.getByRole('heading', { name: 'Inbound callbacks: Custom SES' }))
    .toBeVisible()
  await expect.element(screen.getByText('https://app.test/hooks/omik_one')).toBeVisible()
  await screen.getByRole('link', { name: 'Close' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/${workspace.id}/settings/sending-providers`)
  expect(router.history.canGoBack()).toBe(false)
})

test('repair uses the owning Connection and updates the destination when the sender changes', async () => {
  const first = {
    ...telegramBot,
    id: testId(51),
    name: 'First sender',
    config: {
      kind: 'connectedTelegram' as const,
      connectionId: testId(61),
      botId: 61,
      username: 'first',
    },
  }
  const second = {
    ...telegramBot,
    id: testId(52),
    name: 'Second sender',
    config: {
      kind: 'connectedTelegram' as const,
      connectionId: testId(62),
      botId: 62,
      username: 'second',
    },
  }
  const reads: string[] = []
  const senders = new Map([
    [first.id, first],
    [second.id, second],
  ])
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['integrations:manage'] }] }),
    handleSiteIntegrationsGet(({ params }) => HttpResponse.json(answerOf(senders, params.id))),
    handleSiteConnectionsGet(({ params }) => {
      reads.push(params.id)
      return HttpResponse.json({
        id: params.id,
        name: `Account ${params.id}`,
        providerId: 'telegram',
        settingsVersion: 1,
        managed: params.id === testId(62),
        paused: false,
        canChangeAuthorization: params.id === testId(61),
        canSetPause: true,
        canDelete: true,
        orderSubscriptionState: 'inactive',
      })
    }),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'telegram',
          displayName: 'Telegram',
          description: '',
          documentationUrl: '',
          maturity: 'stable',
          categories: ['chat'],
          capabilities: ['telegramBot'],
          setup: 'telegram',
          logoHash: '',
          accountSchema: JSON.stringify({
            type: 'object',
            required: ['token'],
            properties: { token: { type: 'string', title: 'Bot token', writeOnly: true } },
          }),
          smsSendSchema: '',
          setupKind: 'accountSchema',
          useSchemas: {},
          sendersPerAccount: 'many',
          accountNoun: 'account',
          accountNounPlural: 'accounts',
          builtIn: false,
          inboundAdapters: [],
        },
      ],
    }),
  )
  const { router, screen } = await renderWithRouter(
    <RepairSenderCredentialsPage />,
    routeMount(credentialsRoute, { workspaceId: workspace.id, senderId: first.id }),
  )
  await expect.element(screen.getByLabelText(/^Bot token/)).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: `Account ${testId(61)}` }))
    .toHaveAttribute(
      'href',
      `/workspaces/${workspace.id}/settings/sending-providers/accounts/${testId(61)}`,
    )

  await router.navigate({
    to: credentialsRoute.to,
    params: { workspaceId: workspace.id, senderId: second.id },
  })
  await expect.element(screen.getByRole('link', { name: `Account ${testId(62)}` })).toBeVisible()
  await expect.element(screen.getByLabelText(/^Bot token/)).not.toBeInTheDocument()
  expect(reads).toEqual([testId(61), testId(62)])
})
