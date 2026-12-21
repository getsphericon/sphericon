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
  handleSiteConnectionsCreateCustomerImportPreview,
  handleSiteConnectionsRunCustomerImport,
  handleSiteConnectionsUpdateCustomerImport,
  handleSiteConnectionsPause,
  handleSiteConnectionsUpdate,
  handleSiteDataSourcesList,
  handleSiteInstanceGetRelease,
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  SiteProviderCatalogEntry,
  SiteConnectionDependencies,
} from '../../../generated/site/types.gen.ts'
import { Route as storeRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/new.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  SHOPIFY_SETUP_PROVIDER,
  siteProvider,
  noProviderLimit,
  standing,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { ConnectStorePage } from './connect-store.tsx'
import { SendingProviderPage } from './sending-provider.tsx'

const vonage: SiteProviderCatalogEntry = siteProvider({
  providerId: 'vonage',
  displayName: 'Vonage',
  description: '',
  documentationUrl: '',
  maturity: 'stable',
  categories: ['sms'],
  capabilities: ['smsSend'],
  setup: 'accountSchema',
  accountSchema: '',
  useSchemas: {
    smsSend: JSON.stringify({
      type: 'object',
      required: ['from'],
      properties: { from: { type: 'string', title: 'From' } },
    }),
  },
  logoHash: '',
})

beforeEach(() => {
  worker.use(
    handleSiteConnectionsCatalog({ body: [vonage] }),
    handleSiteIntegrationsList({ body: [] }),
  )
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
    ...noProviderLimit(),
    standing: standing(),
    canSetPause: true,
    canDelete: true,
  }
  const records = [account]
  const updated: unknown[] = []
  worker.use(
    handleSiteInstanceGetRelease({ body: {} }),
    handleSiteConnectionsCatalog({
      body: [
        {
          ...vonage,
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
    handleSiteConnectionsUpdate(async ({ request }) => {
      updated.push(await request.json())
      const edited = { ...account, name: 'Renamed account' }
      records.splice(0, 1, edited)
      return HttpResponse.json(edited)
    }),
    handleSiteWorkspacesList({ body: [workspace] }),
  )
  const { screen } = await renderApp(
    `/workspaces/${workspace.id}/settings/sending-providers/vonage`,
  )
  await expect.element(screen.getByText('Test account')).toBeVisible()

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

  await screen.getByRole('link', { name: 'Add account' }).first().click()
  await expect.element(screen.getByRole('heading', { level: 1, name: 'Add account' })).toBeVisible()
  await expect.element(screen.getByLabelText(/^API key/)).toHaveValue('')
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
    ...noProviderLimit(),
    standing: standing(),
    canSetPause: true,
    canDelete: true,
  }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList(() => HttpResponse.json([connection])),
    handleSiteConnectionsPause(() => {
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
    <SendingProviderPage />,
    routeMount(Route, { workspaceId: workspace.id, providerId: 'vonage' }),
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
  ...noProviderLimit(),
  standing: standing(),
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
    handleSiteConnectionsDelete(() => siteRefusal(409)),
  )
  const { screen } = await renderApp(
    `/workspaces/${workspace.id}/settings/sending-providers/vonage`,
  )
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
    handleSiteConnectionsDependencies(() => siteRefusal(500)),
  )
  const { screen } = await renderApp(
    `/workspaces/${workspace.id}/settings/sending-providers/vonage`,
  )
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
  const { screen } = await renderApp(
    `/workspaces/${workspace.id}/settings/sending-providers/vonage`,
  )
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
          ...noProviderLimit(),
          standing: standing(),
          canSetPause: true,
          canDelete: true,
        },
      ],
    }),
    handleSiteConnectionsCheck({
      body: {
        access: 'available',
        warnings: [],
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
    <SendingProviderPage />,
    routeMount(Route, { workspaceId: workspace.id, providerId: 'vonage' }),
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
    ...noProviderLimit(),
    standing: standing(),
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
        warnings: [],
      },
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingProviderPage />,
    routeMount(Route, { workspaceId: workspace.id, providerId: 'vonage' }),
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
    ...noProviderLimit(),
    standing: standing(),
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
    <SendingProviderPage />,
    routeMount(Route, { workspaceId: workspace.id, providerId: 'vonage' }),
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
    ...noProviderLimit(),
    standing: standing(),
    canSetPause: true,
    canDelete: true,
    needsAttention: false,
  }
  worker.use(
    handleSiteConnectionsCatalog({ body: [SHOPIFY_SETUP_PROVIDER] }),
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteDataSourcesList({ body: [] }),
    handleSiteConnectionsList({ body: [store] }),
    handleSiteConnectionsGet({ body: { ...store, waitingOrderEvents: 0 } }),
    handleSiteConnectionsGetOrderImport({
      body: { started: false, complete: false, processed: 0 },
    }),
    handleSiteConnectionsListStoreOrderEvents({ body: { items: [] } }),
    handleSiteConnectionsCreateCustomerImportPreview({
      body: {
        settings: { mode: 'disabled', fields: [] },
        fields: [
          { key: 'email', example: 'ada@example.com' },
          { key: 'shopify.custom.loyalty', example: 'gold' },
        ],
        nextPageToken: '',
      },
    }),
    handleSiteConnectionsUpdateCustomerImport(async ({ request }) => {
      const settings = await request.json()
      saved.push(settings)
      return HttpResponse.json(settings)
    }),
    handleSiteConnectionsRunCustomerImport({
      body: { created: 1, updated: 0, skipped: 0, nextPageToken: '' },
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectStorePage />,
    withSearch(routeMount(storeRoute, { workspaceId: workspace.id }), {
      providerId: store.providerId,
      connectionId: JSON.stringify(store.id),
    }),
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
