import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  ConnectionResource,
  SiteProviderCatalogEntry,
  SiteConnectionDependencies,
  SiteUpdateConnectionInput,
  SetStreamImportInput,
  StreamImport,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsDependenciesMockHandler,
  getSiteConnectionsListMockHandler,
  getSiteConnectionsCheckMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsListBusinessEventDeliveriesMockHandler,
  getSiteStreamImportsCreatePreviewMockHandler,
  getSiteStreamImportsGetMockHandler,
  getSiteStreamImportsListSyncRunsMockHandler,
  getSiteStreamImportsStartMockHandler,
  getSiteStreamImportsUpdateMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsListUrl,
  getSiteConnectionsUpdateUrl,
  getSiteConnectionsPauseUrl,
  getSiteConnectionsDependenciesUrl,
  getSiteConnectionsDeleteUrl,
  getSiteConnectionsCheckUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import { getSiteInstanceGetReleaseMockHandler } from '../../../generated/site-orval/site-instance/site-instance.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  SHOPIFY_SETUP_PROVIDER,
  siteProvider,
  page,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { idle } from '../../../test/queryClients.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { connection as connectionPayload } from '../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { PlatformSourcePage } from './platform-source.tsx'
import { SendingProviderPage } from './sending-provider.tsx'

const vonage: SiteProviderCatalogEntry = siteProvider({
  providerId: 'vonage',
  displayName: 'Vonage',
  description: '',
  documentationUrl: '',
  maturity: 'stable',
  categories: [{ id: 'sms', title: 'SMS' }],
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
    getSiteStreamImportsListSyncRunsMockHandler({
      items: [],
      page: 1,
      pageSize: 10,
      totalItems: 0,
      totalPages: 0,
    }),
    getSiteConnectionsCatalogMockHandler([vonage]),
    getSiteIntegrationsListMockHandler([]),
  )
})

test('keeps blank credentials on edit and requires new credentials on creation', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const account: ConnectionResource = connectionPayload(12, 'vonage', { name: 'Test account' })
  const records = [account]
  const updated: unknown[] = []
  worker.use(
    getSiteInstanceGetReleaseMockHandler({}),
    getSiteConnectionsCatalogMockHandler([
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
    ]),
    http.get<{ workspaceId: string }>(getSiteConnectionsListUrl(':workspaceId'), () =>
      HttpResponse.json(records),
    ),
    http.put<{ workspaceId: string; connectionId: string }, SiteUpdateConnectionInput>(
      getSiteConnectionsUpdateUrl(':workspaceId', ':connectionId'),
      async ({ request }) => {
        updated.push(await request.json())
        const edited = { ...account, name: 'Renamed account' }
        records.splice(0, 1, edited)
        return HttpResponse.json(edited)
      },
    ),
    getSiteWorkspacesListMockHandler([workspace]),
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
  const connection: ConnectionResource = connectionPayload(12, 'vonage', { name: 'Shared account' })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.get<{ workspaceId: string }>(getSiteConnectionsListUrl(':workspaceId'), () =>
      HttpResponse.json([connection]),
    ),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsPauseUrl(':workspaceId', ':connectionId'),
      () => {
        connection.paused = true
        return HttpResponse.json(connection)
      },
    ),
    getSiteConnectionsDependenciesMockHandler({
      topicSubscriptions: false,
      adAudiences: false,
      discardedDeliveries: 0,
      deleteBlockedBy: 'senders',
      senders: [{ id: testId(13), name: 'Main number' }],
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

const reviewedAccount: ConnectionResource = connectionPayload(12, 'vonage', {
  name: 'Shared account',
})

// The connection's uses, opened from its menu.
async function openReviewUses(screen: Screen) {
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  return screen.getByRole('dialog', { name: 'Review uses' })
}

test('says how many deliveries deleting a connection discards', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    getSiteInstanceGetReleaseMockHandler({}),
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([reviewedAccount]),
    getSiteConnectionsDependenciesMockHandler({
      topicSubscriptions: false,
      adAudiences: false,
      discardedDeliveries: 2,
      deleteBlockedBy: null,
      senders: [],
    }),
  )
  const { screen } = await renderApp(
    `/workspaces/${workspace.id}/settings/sending-providers/vonage`,
  )
  const review = await openReviewUses(screen)
  await review.getByRole('button', { name: 'Delete connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Delete connection' })
  await expect
    .element(dialog.getByText('2 unprocessed deliveries will be discarded.', { exact: false }))
    .toBeVisible()
  await expectAccessible()
})

test('refreshes affected uses when deletion is refused after a sender was attached', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const sender = { id: testId(13), name: 'Newly attached sender' }
  let uses: SiteConnectionDependencies = {
    topicSubscriptions: false,
    adAudiences: false,
    discardedDeliveries: 0,
    deleteBlockedBy: null,
    senders: [],
  }
  worker.use(
    getSiteInstanceGetReleaseMockHandler({}),
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([reviewedAccount]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsDependenciesUrl(':workspaceId', ':connectionId'),
      () => HttpResponse.json(uses),
    ),
    http.delete<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsDeleteUrl(':workspaceId', ':connectionId'),
      () => siteRefusal(409),
    ),
  )
  const { screen } = await renderApp(
    `/workspaces/${workspace.id}/settings/sending-providers/vonage`,
  )
  const review = await openReviewUses(screen)
  await review.getByRole('button', { name: 'Delete connection' }).click()
  uses = {
    topicSubscriptions: false,
    adAudiences: false,
    discardedDeliveries: 0,
    deleteBlockedBy: 'senders',
    senders: [sender],
  }
  const dialog = screen.getByRole('dialog', { name: 'Delete connection' })
  await expect.element(dialog.getByText(reviewedAccount.name, { exact: true })).toBeVisible()
  await dialog.getByRole('button', { name: 'Delete', exact: true }).click()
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
    getSiteInstanceGetReleaseMockHandler({}),
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([reviewedAccount]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsDependenciesUrl(':workspaceId', ':connectionId'),
      () => siteRefusal(500),
    ),
  )
  const { screen } = await renderApp(
    `/workspaces/${workspace.id}/settings/sending-providers/vonage`,
  )
  const review = await openReviewUses(screen)
  await expect.element(review.getByText('Failed to load connection uses')).toBeVisible()
  await expect
    .element(review.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('lets a read-only Member review a clear account without offering removal', async () => {
  const workspace = workspacePayload({ permissions: [] })
  worker.use(
    getSiteInstanceGetReleaseMockHandler({}),
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([reviewedAccount]),
    getSiteConnectionsDependenciesMockHandler({
      topicSubscriptions: false,
      adAudiences: false,
      discardedDeliveries: 0,
      deleteBlockedBy: null,
      senders: [],
    }),
  )
  const { screen } = await renderApp(
    `/workspaces/${workspace.id}/settings/sending-providers/vonage`,
  )
  const review = await openReviewUses(screen)
  await expect.element(review.getByText(reviewedAccount.name)).toBeVisible()
  await expect
    .element(review.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('says what an account that needs setup at the provider may lack', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([reviewedAccount]),
    getSiteConnectionsCheckMockHandler({
      access: 'unavailable',
      issue: 'setupRequired',
      warnings: [],
      permissions: [],
      features: [],
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingProviderPage />,
    routeMount(Route, { workspaceId: workspace.id, providerId: 'vonage' }),
  )
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(dialog.getByText(/remove the ones you do not use/)).toBeVisible()
})

test('shows account access separately from a feature that needs setup', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([reviewedAccount]),
    getSiteConnectionsCheckMockHandler({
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

test('Test connection after new credentials asks anew while an earlier check still runs', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const first = requestGate()
  const answer = { warnings: [], permissions: [], features: [] }
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([reviewedAccount]),
    http.post(
      getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
      inTurn(
        async () => {
          await first.hold()
          return HttpResponse.json({ ...answer, access: 'unavailable' })
        },
        async () => {
          await first.received
          return HttpResponse.json({ ...answer, access: 'available' })
        },
      ),
    ),
  )
  const { screen } = await renderWithRouter(
    <SendingProviderPage />,
    routeMount(Route, { workspaceId: workspace.id, providerId: 'vonage' }),
  )
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  await first.received
  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(dialog.getByText('Available', { exact: true })).toBeVisible()
  first.release()
  await idle()
  await expect.element(dialog.getByText('Available', { exact: true })).toBeVisible()
  await expect.element(dialog.getByText('Unavailable')).not.toBeInTheDocument()
})

test('opens credential replacement when account access has been revoked', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connection = connectionPayload(12, 'vonage', { name: 'Shared account', paused: true })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([connection]),
    getSiteConnectionsCheckMockHandler({
      access: 'unavailable',
      issue: 'invalidCredentials',
      permissions: [],
      features: [],
      warnings: [],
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
  const connection: ConnectionResource = connectionPayload(12, 'vonage', {
    name: 'Approved sender account',
    managed: true,
    canChangeAuthorization: false,
    canSetPause: false,
    canDelete: false,
    revision: 1,
  })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([connection]),
    getSiteConnectionsDependenciesMockHandler({
      topicSubscriptions: false,
      adAudiences: false,
      discardedDeliveries: 0,
      deleteBlockedBy: 'managed',
      senders: [],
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

test('configures and runs an import-only Data source using its declared customer stream', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage', 'contacts:import'] })
  const saved: unknown[] = []
  const provider = siteProvider({
    ...SHOPIFY_SETUP_PROVIDER,
    providerId: 'directory',
    displayName: 'Example Directory',
    categories: [],
    setup: 'accountSchema',
    setupKind: 'accountSchema',
    accountSchema: '{"type":"object","properties":{"key":{"type":"string"}}}',
    dataSource: {
      importStreams: [
        {
          id: 'people',
          displayName: 'People',
          reader: 'customers',
          syncModes: ['backfill'],
          parametersSchema:
            '{"type":"object","required":["group"],"properties":{"group":{"type":"string","title":"Group","default":"members"}}}',
        },
      ],
      subscriptionTopics: [],
    },
  })
  const store = connectionPayload(12, provider.providerId, { name: 'Customer store' })
  let current: StreamImport = {
    state: 'idle',
    mode: 'disabled',
    fields: [],
    syncMode: '',
    parameters: {},
    progress: { created: 0, updated: 0, skipped: 0, processed: 0 },
  }
  worker.use(
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteDataSourcesListMockHandler([]),
    getSiteEventSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
    getSiteStreamImportsGetMockHandler(() => current),
    getSiteStreamImportsCreatePreviewMockHandler({
      fields: [
        { key: 'email', example: 'ada@example.com' },
        { key: 'directory.custom.loyalty', example: 'gold' },
      ],
      nextPageToken: '',
    }),
    getSiteStreamImportsUpdateMockHandler(async ({ request }) => {
      const settings: SetStreamImportInput = await request.json()
      saved.push(settings)
      const { syncMode, parameters, mode = 'disabled', fields = [] } = settings
      current = { ...current, syncMode, parameters, mode, fields }
      return current
    }),
    getSiteStreamImportsStartMockHandler(() => {
      current = {
        ...current,
        state: 'complete',
        progress: { created: 1, updated: 0, skipped: 0, processed: 0 },
      }
      return current
    }),
  )
  const { screen } = await renderWithRouter(
    <PlatformSourcePage />,
    withSearch(
      routeMount(platformRoute, { workspaceId: workspace.id, platform: store.providerId }),
      {
        connectionId: JSON.stringify(store.id),
      },
    ),
  )
  await screen.getByRole('button', { name: 'People' }).click()
  const dialog = screen.getByRole('dialog', { name: 'People' })
  await expect.element(dialog.getByRole('textbox', { name: 'Group' })).toHaveValue('members')
  await expect.element(dialog.getByRole('radio', { name: 'backfill' })).toBeChecked()
  await expect.element(screen.getByText('Order import', { exact: true })).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Preview fields' }).click()
  await expect.element(dialog.getByText('gold', { exact: true })).toBeVisible()
  await expectAccessible()
  const run = dialog.getByRole('button', { name: 'Start import' })
  await expect.element(run).toBeDisabled()
  await dialog.getByRole('radio', { name: 'Include selected fields' }).click()
  await dialog.getByRole('checkbox', { name: 'directory.custom.loyalty' }).click()
  await dialog.getByRole('button', { name: 'Save import settings' }).click()
  await expect
    .poll(() => saved)
    .toEqual([
      {
        mode: 'manual',
        fields: ['directory.custom.loyalty'],
        syncMode: 'backfill',
        parameters: { group: 'members' },
      },
    ])
  await run.click()
  await expect.element(screen.getByText('Created 1, updated 0, skipped 0.')).toBeVisible()
})

test('runs a declared historical Event stream without a subscription', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const provider = siteProvider({
    providerId: 'fixture-desk',
    displayName: 'Support desk',
    setup: 'accountSchema',
    dataSource: {
      importStreams: [
        {
          id: 'closures',
          displayName: 'Ticket closures',
          reader: 'events',
          syncModes: ['backfill'],
          parametersSchema: '',
        },
      ],
      subscriptionTopics: [],
    },
  })
  const connection = connectionPayload(12, provider.providerId, { name: 'Support desk' })
  let current: StreamImport = {
    state: 'idle',
    mode: 'all',
    fields: [],
    syncMode: 'backfill',
    parameters: {},
    progress: { created: 0, updated: 0, skipped: 0, processed: 0 },
  }
  worker.use(
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteDataSourcesListMockHandler([]),
    getSiteEventSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([connection]),
    getSiteConnectionsGetMockHandler(connection),
    getSiteStreamImportsGetMockHandler(() => current),
    getSiteStreamImportsStartMockHandler(() => {
      current = {
        ...current,
        state: 'complete',
        progress: { created: 2, updated: 0, skipped: 1, processed: 0 },
      }
      return current
    }),
  )
  const { screen } = await renderWithRouter(
    <PlatformSourcePage />,
    withSearch(
      routeMount(platformRoute, { workspaceId: workspace.id, platform: connection.providerId }),
      {
        connectionId: JSON.stringify(connection.id),
      },
    ),
  )
  await screen.getByRole('button', { name: 'Ticket closures' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Ticket closures' })
  await dialog.getByRole('button', { name: 'Start import' }).click()
  await expect.element(dialog.getByText('Recorded 2, skipped 1.')).toBeVisible()
  await expect.element(dialog.getByText('Import complete')).toBeVisible()
  await expectAccessible()
})
