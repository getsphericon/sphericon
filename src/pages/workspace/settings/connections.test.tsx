import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCheck,
  handleSiteConnectionsDelete,
  handleSiteConnectionsDependencies,
  handleSiteConnectionsList,
  handleSiteConnectionsGet,
  handleSiteConnectionsGetOrderImport,
  handleSiteConnectionsListStoreOrderEvents,
  handleSiteConnectionsPreviewCustomerImport,
  handleSiteConnectionsRunCustomerImport,
  handleSiteConnectionsSetCustomerImport,
  handleSiteConnectionsSetPause,
  handleSiteConnectionsUpdate,
  handleSiteDataSourcesList,
  handleSiteInstanceGetRelease,
  handleSiteIntegrationsList,
  handleSiteSendingSetupCreateAccount,
  handleSiteSendingSetupCreateKnownSender,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  SiteProviderCatalogEntry,
  SiteConnectionDependencies,
} from '../../../generated/site/types.gen.ts'
import { Route as storeRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as connectRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  SHOPIFY_SETUP_PROVIDER,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { docsLink } from '../../../utils/docs.ts'
import { ConnectSendingProviderPage } from './connect-sending-provider.tsx'
import { ConnectStorePage } from './connect-store.tsx'
import { SendingProvidersPage } from './sending-providers.tsx'

const vonage: SiteProviderCatalogEntry = {
  providerId: 'vonage',
  displayName: 'Vonage',
  description: '',
  documentationUrl: '',
  maturity: 'stable',
  categories: ['sms'],
  capabilities: ['smsSend'],
  setup: 'sms',
  senderSetupMode: 'afterAccount',
  accountSchema: '',
  smsSendSchema: '',
  setupKind: 'accountSchema',
  useSchemas: {},
  sendersPerAccount: 'many',
  accountNoun: 'account',
  accountNounPlural: 'accounts',
  builtIn: false,
  inboundAdapters: [],
  logoHash: '',
}

beforeEach(() => {
  worker.use(
    handleSiteConnectionsCatalog({ body: [vonage] }),
    handleSiteIntegrationsList({ body: [] }),
  )
})

test('validates the manifest fields and connects the account, its sender chosen on the next step', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const records: ConnectionResource[] = []
  const authorization = { apiKey: 'fixture-key', apiSecret: 'fixture-secret', region: 'eu' }
  const requested: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList(() => HttpResponse.json(records)),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'vonage',
          displayName: 'Vonage',
          description: 'Send SMS with your Vonage account.',
          documentationUrl: '',
          maturity: 'beta',
          categories: ['messaging', 'sms'],
          capabilities: ['smsSend'],
          setup: 'sms',
          senderSetupMode: 'afterAccount',
          logoHash: '',
          accountSchema: JSON.stringify({
            $schema: 'https://json-schema.org/draft/2020-12/schema',
            type: 'object',
            required: ['apiKey', 'apiSecret', 'region'],
            properties: {
              apiKey: { type: 'string', title: 'API key', writeOnly: true },
              apiSecret: { type: 'string', title: 'API secret', writeOnly: true },
              region: {
                type: 'string',
                title: 'Account region',
                description: 'The region of the account.',
                oneOf: [
                  { const: 'eu', title: 'Europe' },
                  { const: 'us', title: 'US' },
                ],
              },
            },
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
    handleSiteSendingSetupCreateAccount(async ({ request }) => {
      requested.push(await request.json())
      const record = {
        id: testId(12),
        name: 'Test account',
        providerId: 'vonage',
        settingsVersion: 1,
        paused: false,
        managed: false,
        canChangeAuthorization: true,
        orderSubscriptionState: 'inactive' as const,
        canSetPause: true,
        canDelete: true,
      }
      records.push(record)
      return HttpResponse.json({ state: 'saved', connectionId: record.id })
    }),
  )
  const { screen, router } = await renderWithRouter(
    <ConnectSendingProviderPage />,
    routeMount(connectRoute, { workspaceId: workspace.id, providerId: 'vonage' }),
  )
  const dialog = screen
  await expect.element(screen.getByRole('heading', { level: 1, name: 'Vonage' })).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Advanced settings' }).click()
  await dialog.getByLabelText(/^Account name/).fill('Test account')
  const key = dialog.getByLabelText(/^API key/)
  await expect.element(key).toHaveAttribute('type', 'password')
  await key.fill(authorization.apiKey)
  await dialog.getByLabelText(/^API secret/).fill(authorization.apiSecret)
  await dialog.getByRole('button', { name: 'Connect' }).click()
  await expect
    .element(dialog.getByText('Account region is required. Fill it in.'))
    .toBeInTheDocument()
  expect(requested).toEqual([])

  const region = dialog.getByRole('combobox', { name: 'Account region' })
  await expect.element(dialog.getByText('The region of the account.')).toBeVisible()
  await region.click()
  await screen.getByRole('option', { name: 'Europe' }).click()
  await dialog.getByRole('button', { name: 'Connect' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      `/workspaces/${workspace.id}/settings/sending-providers/accounts/${testId(12)}/senders/new`,
    )
  expect(requested).toEqual([
    { submissionId: expect.any(String), name: 'Test account', providerId: 'vonage', authorization },
  ])
})

test('shows a credential the server refused under its field', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [
        {
          ...vonage,
          accountSchema: JSON.stringify({
            $schema: 'https://json-schema.org/draft/2020-12/schema',
            type: 'object',
            required: ['apiKey'],
            properties: { apiKey: { type: 'string', title: 'API key', writeOnly: true } },
          }),
        },
      ],
    }),
    handleSiteSendingSetupCreateAccount(() =>
      HttpResponse.json(
        {
          code: 'invalid_request',
          status: 400,
          title: 'Bad Request',
          detail: 'check the apiKey',
          errors: [
            {
              pointer: '/authorization/apiKey',
              code: 'invalid_value',
              detail: 'apiKey has characters or a form it may not have',
            },
          ],
        },
        { status: 400 },
      ),
    ),
  )
  const { screen } = await renderWithRouter(
    <ConnectSendingProviderPage />,
    routeMount(connectRoute, { workspaceId: workspace.id, providerId: 'vonage' }),
  )
  await screen.getByRole('button', { name: 'Advanced settings' }).click()
  await screen.getByLabelText(/^Account name/).fill('Test account')
  await screen.getByLabelText(/^API key/).fill('not a key')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect
    .element(screen.getByText('apiKey has characters or a form it may not have'))
    .toBeVisible()
})

test('keeps blank credentials on edit and requires new credentials on creation', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const account: ConnectionResource = {
    id: testId(12),
    name: 'Test account',
    providerId: 'vonage',
    settingsVersion: 1,
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    orderSubscriptionState: 'inactive' as const,
    canSetPause: true,
    canDelete: true,
  }
  const records = [account]
  const added = { ...account, id: testId(13), name: 'Vonage' }
  const updated: unknown[] = []
  const created: unknown[] = []
  worker.use(
    handleSiteInstanceGetRelease({ body: {} }),
    handleSiteConnectionsCatalog({
      body: [
        {
          ...vonage,
          senderSetupMode: 'afterAccount',
          accountSchema: JSON.stringify({
            type: 'object',
            required: ['apiKey'],
            properties: {
              apiKey: {
                type: 'string',
                title: 'API key',
                writeOnly: true,
                default: 'manifest-default',
              },
            },
          }),
        },
      ],
    }),
    handleSiteConnectionsList(() => HttpResponse.json(records)),
    handleSiteConnectionsGet({ body: added }),
    handleSiteConnectionsUpdate(async ({ request }) => {
      updated.push(await request.json())
      const edited = { ...account, name: 'Renamed account' }
      records.splice(0, 1, edited)
      return HttpResponse.json(edited)
    }),
    handleSiteSendingSetupCreateAccount(async ({ request }) => {
      created.push(await request.json())
      records.push(added)
      return HttpResponse.json({ state: 'saved', connectionId: added.id })
    }),
    handleSiteWorkspacesList({ body: [workspace] }),
  )
  const { screen } = await renderApp(`/workspaces/${workspace.id}/settings/sending-providers`)
  await expect.element(screen.getByText('Test account')).toBeVisible()
  await expect.element(screen.getByText('Vonage', { exact: true })).toBeVisible()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit connection' }).click()
  const edit = screen.getByRole('dialog', { name: 'Edit connection' })
  await expect.element(edit.getByText(/Leave blank to keep/)).toBeVisible()
  await expect.element(edit.getByLabelText(/^API key/)).toHaveValue('')
  await expect
    .element(edit.getByText(/To use a different account, create a new connection/))
    .toBeVisible()
  await edit.getByLabelText(/^Name/).fill('Renamed account')
  await edit.getByRole('button', { name: 'Save changes' }).click()
  await expect.poll(() => updated).toEqual([{ name: 'Renamed account', authorization: {} }])
  await expect.element(screen.getByText('Renamed account')).toBeVisible()

  await screen.getByRole('button', { name: 'Add integration' }).click()
  await screen.getByRole('tab', { name: 'SMS' }).click()
  await screen.getByRole('link', { name: 'Vonage' }).click()
  await screen.getByRole('button', { name: 'Connect a new account' }).click()
  await expect.element(screen.getByLabelText(/^API key/)).toHaveValue('')
  await screen.getByRole('button', { name: 'Connect', exact: true }).click()
  await expect.element(screen.getByText('API key is required. Fill it in.')).toBeVisible()
  expect(created).toEqual([])

  await screen.getByLabelText(/^API key/).fill('new-key')
  await screen.getByRole('button', { name: 'Connect', exact: true }).click()
  await expect
    .poll(() => created)
    .toEqual([
      {
        name: 'Vonage',
        providerId: 'vonage',
        authorization: { apiKey: 'new-key' },
        submissionId: expect.any(String),
      },
    ])
  await expect.element(screen.getByRole('heading', { name: 'Add sender to Vonage' })).toBeVisible()
})

test('offers known values by name, takes another one and links to the setup guide', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const requested: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'ses',
          displayName: 'Amazon SES',
          description: 'Send email through Amazon SES.',
          documentationUrl: '',
          maturity: 'stable',
          categories: ['messaging', 'email'],
          capabilities: ['emailSend'],
          setup: 'ses',
          logoHash: '',
          accountSchema: JSON.stringify({
            type: 'object',
            required: ['region', 'port'],
            properties: {
              region: {
                type: 'string',
                title: 'Region',
                examples: ['eu-central-1', 'us-east-1'],
              },
              port: {
                type: 'string',
                title: 'Port',
                default: '587',
                oneOf: [
                  { const: '587', title: '587 (STARTTLS)' },
                  { const: '465', title: '465 (TLS from the start)' },
                ],
              },
            },
          }),
          smsSendSchema: '',
          setupKind: 'accountSchema',
          useSchemas: {},
          sendersPerAccount: 'many',
          accountNoun: 'account',
          accountNounPlural: 'accounts',
          builtIn: false,
          inboundAdapters: [],
          senderSetupMode: 'known',
        },
      ],
    }),
    handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
      requested.push(await request.json())
      return HttpResponse.json({
        state: 'connected',
        connectionId: testId(12),
        senderId: testId(1),
      })
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectSendingProviderPage />,
    routeMount(connectRoute, { workspaceId: workspace.id, providerId: 'ses' }),
  )
  const dialog = screen
  await expect
    .element(dialog.getByRole('link', { name: 'How to connect Amazon SES' }))
    .toHaveAttribute('href', docsLink('integration-ses'))
  await screen.getByRole('button', { name: 'Advanced settings' }).click()
  await dialog.getByLabelText(/^Account name/).fill('Newsletters')
  await expect.element(dialog.getByRole('combobox', { name: 'Port' })).toHaveValue('587 (STARTTLS)')

  await dialog.getByRole('combobox', { name: 'Port' }).click()
  await screen.getByRole('option', { name: '465 (TLS from the start)' }).click()
  const region = dialog.getByRole('combobox', { name: 'Region' })
  await expectAccessible()
  await dialog.getByRole('textbox', { name: 'From address' }).fill('hi@example.com')
  await region.fill('custom-region-9')
  await dialog.getByRole('button', { name: 'Connect' }).click()
  await expect
    .poll(() => requested)
    .toEqual([
      {
        name: 'Newsletters',
        providerId: 'ses',
        authorization: { region: 'custom-region-9', port: '465' },
        submissionId: expect.any(String),
        sender: {
          name: '',
          isDefault: false,
          maxPerSecond: null,
          maxPerDay: null,
          config: {
            kind: 'connectedSes',
            from: 'hi@example.com',
            fromName: '',
            configurationSet: '',
          },
        },
      },
    ])
})

test('pauses an account and shows senders that block deletion', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connection: ConnectionResource = {
    id: testId(12),
    name: 'Shared account',
    providerId: 'vonage',
    settingsVersion: 1,
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    orderSubscriptionState: 'inactive' as const,
    canSetPause: true,
    canDelete: true,
  }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList(() => HttpResponse.json([connection])),
    handleSiteConnectionsSetPause(async ({ request }) => {
      expect(await request.json()).toEqual({ paused: true })
      connection.paused = true
      return HttpResponse.json(connection)
    }),
    handleSiteConnectionsDependencies({
      body: {
        orderSubscription: false,
        deleteBlockedBy: 'senders',
        senders: [{ id: testId(13), name: 'Main number' }],
      },
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const actions = screen.getByRole('button', { name: 'More actions' })
  await actions.click()
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  const impact = screen.getByRole('dialog', { name: 'Pause all uses' })
  await expect.element(impact.getByText('Main number')).toBeVisible()
  await impact.getByRole('button', { name: 'Pause all uses' }).click()
  await expect.element(screen.getByText('Paused', { exact: true })).toBeVisible()

  await actions.click()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const review = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(review.getByText('Main number')).toBeVisible()
  await expect
    .element(review.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

const reviewedAccount: ConnectionResource = {
  id: testId(12),
  name: 'Shared account',
  providerId: 'vonage',
  settingsVersion: 1,
  paused: false,
  managed: false,
  canChangeAuthorization: true,
  orderSubscriptionState: 'inactive',
  canSetPause: true,
  canDelete: true,
}

test('refreshes affected uses when deletion is refused after a sender was attached', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const sender = { id: testId(13), name: 'Newly attached sender' }
  let uses: SiteConnectionDependencies = {
    orderSubscription: false,
    deleteBlockedBy: null,
    senders: [],
  }
  worker.use(
    handleSiteInstanceGetRelease({ body: {} }),
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [reviewedAccount] }),
    handleSiteConnectionsDependencies(() => HttpResponse.json(uses)),
    handleSiteConnectionsDelete(() => problem(409)),
  )
  const { screen } = await renderApp(`/workspaces/${workspace.id}/settings/sending-providers`)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const review = screen.getByRole('dialog', { name: 'Review uses' })
  await review.getByRole('button', { name: 'Delete connection' }).click()
  uses = { orderSubscription: false, deleteBlockedBy: 'senders', senders: [sender] }
  await screen
    .getByRole('dialog', { name: 'Are you sure?' })
    .getByRole('button', { name: 'Delete', exact: true })
    .click()
  await expect.element(review.getByText(sender.name)).toBeVisible()
  await expect
    .element(review.getByText('Move or remove dependent senders before deleting this connection.'))
    .toBeVisible()
  await expect
    .element(review.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('shows a failed dependency read without offering removal', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteInstanceGetRelease({ body: {} }),
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [reviewedAccount] }),
    handleSiteConnectionsDependencies(() => problem(500)),
  )
  const { screen } = await renderApp(`/workspaces/${workspace.id}/settings/sending-providers`)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const review = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(review.getByText('Failed to load connection uses')).toBeVisible()
  await expect
    .element(review.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('lets a read-only Member review a clear account without offering removal', async () => {
  const workspace = workspacePayload({ permissions: [] })
  worker.use(
    handleSiteInstanceGetRelease({ body: {} }),
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [reviewedAccount] }),
    handleSiteConnectionsDependencies({
      body: { orderSubscription: false, deleteBlockedBy: null, senders: [] },
    }),
  )
  const { screen } = await renderApp(`/workspaces/${workspace.id}/settings/sending-providers`)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const review = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(review.getByText(reviewedAccount.name)).toBeVisible()
  await expect
    .element(review.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('shows account access separately from a feature that needs setup', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({
      body: [
        {
          id: testId(12),
          name: 'Shared account',
          providerId: 'vonage',
          settingsVersion: 1,
          paused: false,
          managed: false,
          canChangeAuthorization: true,
          orderSubscriptionState: 'inactive' as const,
          canSetPause: true,
          canDelete: true,
        },
      ],
    }),
    handleSiteConnectionsCheck({
      body: {
        access: 'available',
        permissions: [{ permission: 'accountBalanceRead', availability: 'available' }],
        features: [
          {
            capability: 'deliveryCallbacks',
            availability: 'unavailable',
            issue: 'setupRequired',
            hookState: 'setupRequired',
          },
        ],
        accountBalance: { currency: 'EUR', amount: 12.34 },
      },
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(dialog.getByText('Account access')).toBeVisible()
  await expect.element(dialog.getByText('Delivery reports', { exact: true })).toBeVisible()
  await expect.element(dialog.getByText('€12.34')).toBeVisible()
  await expect
    .element(dialog.getByText('Finish setting up signed delivery callbacks.'))
    .toBeVisible()
})

test('opens credential replacement when account access has been revoked', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connection = {
    id: testId(12),
    name: 'Shared account',
    providerId: 'vonage',
    settingsVersion: 1,
    paused: true,
    managed: false,
    canChangeAuthorization: true,
    orderSubscriptionState: 'inactive' as const,
    canSetPause: true,
    canDelete: true,
  }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [connection] }),
    handleSiteConnectionsCatalog({ body: [vonage] }),
    handleSiteConnectionsCheck({
      body: {
        access: 'unavailable',
        issue: 'invalidCredentials',
        permissions: [],
        features: [],
      },
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const check = screen.getByRole('dialog', { name: 'Test connection' })
  await check.getByRole('button', { name: 'Replace credentials' }).click()
  await expect.element(check).not.toBeInTheDocument()
  const edit = screen.getByRole('dialog', { name: 'Edit connection' })
  await expect.element(edit.getByLabelText(/^Name/)).toHaveValue(connection.name)
})

test('shows operator management and only permits the controls granted to the workspace', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connection: ConnectionResource = {
    id: testId(12),
    name: 'Approved sender account',
    providerId: 'vonage',
    settingsVersion: 1,
    paused: false,
    managed: true,
    canChangeAuthorization: false,
    orderSubscriptionState: 'inactive' as const,
    canSetPause: false,
    canDelete: false,
  }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [connection] }),
    handleSiteConnectionsCatalog({ body: [vonage] }),
    handleSiteConnectionsDependencies({
      body: { orderSubscription: false, deleteBlockedBy: 'managed', senders: [] },
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )

  await expect.element(screen.getByText('Operator-managed')).toBeVisible()
  const actions = screen.getByRole('button', { name: 'More actions' })
  await actions.click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Pause all uses' }))
    .not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const review = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(review.getByText('Approved sender account')).toBeVisible()
  await expect
    .element(review.getByText('An operator manages whether this connection can be deleted.'))
    .toBeVisible()
  await expect
    .element(review.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('previews a store field selection before activating and running the customer import', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage', 'contacts:import'] })
  const saved: unknown[] = []
  const store = {
    id: testId(12),
    name: 'Customer store',
    providerId: 'shopify',
    settingsVersion: 1,
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    orderSubscriptionState: 'inactive' as const,
    canSetPause: true,
    canDelete: true,
  }
  worker.use(
    handleSiteConnectionsCatalog({ body: [SHOPIFY_SETUP_PROVIDER] }),
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteDataSourcesList({ body: [] }),
    handleSiteConnectionsList({ body: [store] }),
    handleSiteConnectionsGet({ body: store }),
    handleSiteConnectionsGetOrderImport({
      body: { started: false, complete: false, processed: 0 },
    }),
    handleSiteConnectionsListStoreOrderEvents({ body: { items: [] } }),
    handleSiteConnectionsPreviewCustomerImport({
      body: {
        settings: { mode: 'disabled', fields: [] },
        fields: [
          { key: 'email', example: 'ada@example.com' },
          { key: 'shopify.custom.loyalty', example: 'gold' },
        ],
        nextPageToken: '',
      },
    }),
    handleSiteConnectionsSetCustomerImport(async ({ request }) => {
      saved.push(await request.json())
      return new HttpResponse(null, { status: 204 })
    }),
    handleSiteConnectionsRunCustomerImport({
      body: { created: 1, updated: 0, skipped: 0, nextPageToken: '' },
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectStorePage />,
    withSearch(
      routeMount(storeRoute, { workspaceId: workspace.id, providerId: store.providerId }),
      {
        connectionId: JSON.stringify(store.id),
      },
    ),
  )
  await screen.getByRole('button', { name: 'Customer import' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Customer import' })
  await dialog.getByRole('button', { name: 'Preview store fields' }).click()
  await expect.element(dialog.getByText('gold', { exact: true })).toBeVisible()
  await expectAccessible()
  const run = dialog.getByRole('button', { name: 'Run customer import' })
  await expect.element(run).toBeDisabled()
  await dialog.getByRole('radio', { name: 'Include selected fields' }).click()
  await dialog.getByRole('checkbox', { name: 'shopify.custom.loyalty' }).click()
  await dialog.getByRole('button', { name: 'Save import settings' }).click()
  await expect.poll(() => saved).toEqual([{ mode: 'manual', fields: ['shopify.custom.loyalty'] }])
  await run.click()
  await expect.element(screen.getByText('Created 1, updated 0, skipped 0.')).toBeVisible()
})
