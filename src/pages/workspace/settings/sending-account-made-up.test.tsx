import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCheck,
  handleSiteConnectionsGet,
  handleSiteConnectionsList,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsList,
  handleSiteIntegrationsSaveCredentials,
  handleSiteIntegrationsTestSend,
  handleSiteIntegrationsUpdate,
  handleSiteSetupChecklistGet,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { ConnectionCheck, SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import {
  connection,
  genericSender,
  madeUpBotProvider,
  madeUpProvider,
} from '../../../test/sendingProviders.ts'
import { worker } from '../../../test/worker.ts'
import { NewSenderModal } from './new-sending-account-sender.tsx'
import { SendingAccountPage } from './sending-account.tsx'
import { SenderModal } from './sending-sender.tsx'

// An account of a Provider the console has never heard of (ADR 0319): its page, its senders and their
// modals are drawn from its manifest alone.
const provider = madeUpProvider
const account = connection(10, provider.providerId, { name: 'Main workspace' })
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
  check: Parameters<typeof handleSiteConnectionsCheck>[0],
) {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsCatalog({ body: [provider] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteConnectionsGet({ body: account }),
    handleSiteConnectionsCheck(check),
    handleSiteIntegrationsList({ body: senders }),
    handleSiteAuditList(() => problem(402)),
    handleSiteSetupChecklistGet({
      body: { dismissed: false, completedAt: null, senders: senders.length > 0 ? [ready] : [] },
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
  serve([news], { body: refused })
  worker.use(
    handleSiteIntegrationsTestSend(({ params: { integrationId } }) => {
      sent.push(integrationId)
      return HttpResponse.json({ from: 'news@example.com', sender: 'integration', captured: false })
    }),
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
        'Generate a new secret in the provider account and enter it here to restore access.',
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
  // The reports come in turn; the gate holds the answers back once it is closed.
  let gate: Promise<unknown> = Promise.resolve()
  const nextReport = inTurn(
    () => HttpResponse.json(available),
    () => HttpResponse.json(refused),
  )
  serve([news], async () => {
    await gate
    return nextReport()
  })
  const { screen } = await renderAccount()

  const access = screen.getByRole('region', { name: 'Access' })
  await expect.element(access.getByText('Available', { exact: true })).toBeVisible()
  const again = access.getByRole('button', { name: 'Check again' })
  const { promise, resolve: release } = Promise.withResolvers<null>()
  gate = promise
  await again.click()
  await expect.element(again).toHaveAttribute('data-loading', 'true')
  await expect.element(access.getByText('Available', { exact: true })).toBeVisible()

  release(null)
  await expect.element(screen.getByText('The access check finished.')).toBeVisible()
  await expect.element(access.getByText('Unavailable')).toBeVisible()
  await expect.element(again).not.toHaveAttribute('data-loading')
})

test('adds a sender in a modal at its own address and goes back to the account', async () => {
  const created: unknown[] = []
  serve([], { body: available })
  worker.use(
    handleSiteIntegrationsCreate(async ({ request }) => {
      created.push(await request.json())
      return HttpResponse.json(news, { status: 201 })
    }),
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

test('changes a sender in its modal at its own address, with its status, default and Provider limit', async () => {
  const saved: unknown[] = []
  const second = { ...news, id: testId(2), name: 'Second', isDefault: false }
  const defaults: unknown[] = []
  serve([news, second], { body: available })
  worker.use(
    handleSiteIntegrationsGet({ body: news }),
    handleSiteIntegrationsSaveCredentials(recording(saved, news)),
    handleSiteIntegrationsUpdate(recording(defaults, second)),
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

test('a sender row of the table opens its modal, and its menu sets the default and the limit', async () => {
  const second = { ...news, id: testId(2), name: 'Second', isDefault: false }
  const defaults: unknown[] = []
  serve([news, second], { body: available })
  worker.use(
    handleSiteIntegrationsGet({ body: second }),
    handleSiteIntegrationsUpdate(recording(defaults, second)),
  )
  const { screen, router } = await renderAccount()

  const senders = screen.getByRole('region', { name: 'Senders' })
  const row = senders.getByRole('row', { name: /Second/ })
  await row.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Provider limit' })).toBeVisible()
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

test('an account the server says needs attention shows it in place of a working access', async () => {
  serve([news], { body: available })
  worker.use(handleSiteConnectionsGet({ body: { ...account, needsAttention: true } }))
  const { screen } = await renderAccount()

  await screen.getByRole('button', { name: 'Needs attention' }).click()
  await expect
    .element(
      screen.getByText(
        'A setup step of this account is not done, or one of its senders needs a look.',
      ),
    )
    .toBeVisible()
  await expect.element(screen.getByText('Access works')).not.toBeInTheDocument()
})

test('an account of a Provider that takes one sender offers no second sender once it has one', async () => {
  const bot = connection(11, madeUpBotProvider.providerId, { name: 'News bot' })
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
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsCatalog({ body: [madeUpBotProvider] }),
    handleSiteConnectionsList({ body: [bot] }),
    handleSiteConnectionsGet({ body: bot }),
    handleSiteConnectionsCheck({ body: available }),
    handleSiteIntegrationsList({ body: [botSender] }),
    handleSiteAuditList(() => problem(402)),
    handleSiteSetupChecklistGet({ body: { dismissed: false, completedAt: null, senders: [] } }),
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
