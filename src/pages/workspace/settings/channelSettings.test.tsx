import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsList,
  handleSiteSendingDomainsList,
  handleSiteSetupChecklistGet,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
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
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SendingProvidersPage } from './sending-providers.tsx'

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
  const mount = withSearch(routeMount(Route, { workspaceId: '101' }), { credentials: testId(8) })

  const { screen, router } = await renderWithRouter(<SendingProvidersPage />, mount)

  const dialog = screen.getByRole('dialog', { name: 'Sender settings for News bot' })
  await expect
    .element(dialog.getByRole('link', { name: 'Connect a Telegram bot' }))
    .toHaveAttribute('href', '/workspaces/101/settings/sending-providers?setup=telegram')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()

  await expect.poll(() => router.state.location.search).toEqual({})
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
})

test('credentials require permission to manage integrations', async () => {
  worker.use(handleSiteWorkspacesList({ body: [{ ...workspace, permissions: [] }] }))
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    withSearch(routeMount(Route, { workspaceId: workspace.id }), { credentials: testId(8) }),
  )
  await expect.element(screen.getByText(/You need permission to manage integrations/)).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('a direct link to a deleted integration shows the missing page', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['integrations:manage'] }] }),
    handleSiteIntegrationsGet(() => problem(404)),
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    withSearch(routeMount(Route, { workspaceId: workspace.id }), { credentials: testId(8) }),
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
  const mount = withSearch(routeMount(Route, { workspaceId: '101' }), { sender: sender.id })

  const { screen } = await renderWithRouter(<SendingProvidersPage />, mount)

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
  const mount = withSearch(routeMount(Route, { workspaceId: '101' }), {
    inbound: customSes.id,
  })

  const { screen, router } = await renderWithRouter(<SendingProvidersPage />, mount)

  const dialog = screen.getByRole('dialog', { name: 'Inbound callbacks: Custom SES' })
  await expect.element(dialog.getByText('https://app.test/hooks/omik_one')).toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.poll(() => router.state.location.search).toEqual({})
})
