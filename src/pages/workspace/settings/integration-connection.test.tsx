import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  ConnectionDetails,
  Permission,
  SiteDataSourceSummary,
  SiteProviderCatalogEntry,
  SiteReception,
  SiteTopicSubscription,
} from '../../../generated/site-orval/models.ts'
import { getSiteAdAudiencesListOfConnectionMockHandler } from '../../../generated/site-orval/site-ad-audiences/site-ad-audiences.msw.ts'
import {
  getSiteAdSpendReadingsGetMockHandler,
  getSiteAdSpendReadingsListSyncRunsMockHandler,
} from '../../../generated/site-orval/site-ad-spend/site-ad-spend.msw.ts'
import { getSiteAdSpendReadingsGetUrl } from '../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsGetReceptionMockHandler,
  getSiteConnectionsUpdateMockHandler,
  getSiteConnectionsPutReceptionMockHandler,
  getSiteConnectionsListConsentFormsMockHandler,
  getSiteConnectionsListTopicSubscriptionsMockHandler,
  getSiteConnectionsPutTopicSubscriptionMockHandler,
  getSiteConnectionsListBusinessEventDeliveriesMockHandler,
  getSiteConnectionsDeleteMockHandler,
  getSiteConnectionsDependenciesMockHandler,
  getSiteStreamImportsListSyncRunsMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsCheckUrl,
  getSiteConnectionsPauseUrl,
  getSiteConnectionsDiscardBusinessEventDeliveryUrl,
  getSiteConnectionsRetryBusinessEventDeliveryUrl,
  getSiteConnectionsAcknowledgeBusinessEventDeliveryUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWarehouseFeedsGetMockHandler } from '../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId.tsx'
import { inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  SHOPIFY_DATA_SOURCE,
  SHOPIFY_SETUP_PROVIDER,
  noProviderLimit,
  page,
  siteProvider,
  standing,
  testId,
  workspace,
} from '../../../test/payloads.ts'
import { idle } from '../../../test/queryClients.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount } from '../../../test/routeMount.ts'
import { refusedStanding } from '../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { IntegrationConnectionPage } from './integration-connection.tsx'

const store: ConnectionDetails = {
  id: testId(45),
  name: 'Test store',
  providerId: 'shopify',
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
  standing: standing(),
  waitingDeliveries: 0,
  wonDealsCountedSince: null,
  subscribersVouchedSince: null,
  subscribersUnread: false,
  status: 'working',
  oauthMetadata: {
    account: 'example-store.myshopify.com',
    hasAuthorization: true,
    grantedScopes: ['read_orders'],
  },
}

const activeOrderTopic: SiteTopicSubscription = {
  id: 'orders',
  displayName: 'Orders',
  parametersSchema: '',
  parameters: {},
  state: 'active',
  active: true,
  desiredActive: true,
  canActivate: true,
  canRemove: true,
  offered: true,
}

const inactiveOrderTopic: SiteTopicSubscription = {
  ...activeOrderTopic,
  state: 'inactive',
  active: false,
  desiredActive: false,
  canRemove: false,
  offered: true,
}

beforeEach(() => {
  worker.use(getSiteAdAudiencesListOfConnectionMockHandler([]))
  worker.use(
    getSiteStreamImportsListSyncRunsMockHandler({
      items: [],
      page: 1,
      pageSize: 10,
      totalItems: 0,
      totalPages: 0,
    }),
  )
  worker.use(
    getSiteConnectionsGetReceptionMockHandler({
      address: null,
      configured: false,
      values: {},
      consentQuestions: {},
    }),
  )
})

async function openStore(providerId = store.providerId) {
  return renderWithRouter(
    <IntegrationConnectionPage />,
    routeMount(connectionRoute, { workspaceId: '101', providerId, connectionId: store.id }),
  )
}

async function openStoreActions(screen: Awaited<ReturnType<typeof openStore>>['screen']) {
  await screen.getByRole('button', { name: 'Account actions' }).click()
}

// A service that supplies leads and takes audiences: one account, one page (ADR 0422).
const leadAds: SiteProviderCatalogEntry = {
  ...SHOPIFY_SETUP_PROVIDER,
  providerId: 'example-lead-ads',
  displayName: 'Example Lead Ads',
  adAudiences: { minimumMembers: 100 },
  dataSource: {
    receiveEvents: { mode: 'direct', accountConsentForms: false, settingsSchema: '' },
    subscriptionTopics: [{ id: 'orders', displayName: 'Leads', parametersSchema: '' }],
    importStreams: SHOPIFY_DATA_SOURCE.importStreams,
  },
}

const leadAccount: ConnectionDetails = {
  ...store,
  name: 'Brand account',
  providerId: leadAds.providerId,
}

function serveLeadAds(permissions: Permission[], account: Partial<ConnectionDetails> = {}) {
  worker.use(
    getSiteConnectionsCatalogMockHandler([leadAds]),
    getSiteWorkspacesListMockHandler([workspace({ permissions })]),
    getSiteConnectionsGetMockHandler({ ...leadAccount, ...account }),
    getSiteConnectionsListTopicSubscriptionsMockHandler([
      { ...inactiveOrderTopic, displayName: 'Leads' },
    ]),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )
}

test('a Member who cannot manage integrations sees the state and none of the actions', async () => {
  serveLeadAds([], { status: 'provider_refused', standing: refusedStanding })

  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByText('Access refused')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).not.toBeInTheDocument()
  await openStoreActions(screen)
  await expect.element(screen.getByRole('menuitem', { name: 'Review uses' })).toBeVisible()
  const items = screen.getByRole('menuitem').elements()
  expect(items.map((item) => item.textContent)).toEqual(['Review uses'])
  await expectAccessible()
})

// An account of a CRM that reports won deals and keeps its setting. It returns the bodies the account was
// updated with.
function serveCRM(permissions: Permission[], account: Partial<ConnectionDetails> = {}): unknown[] {
  let stored: ConnectionDetails = {
    ...leadAccount,
    wonDeals: { arriving: true, withoutOrder: 0, otherOrders: false },
    ...account,
  }
  const updates: unknown[] = []
  serveLeadAds(permissions)
  worker.use(
    getSiteConnectionsGetMockHandler(() => stored),
    getSiteConnectionsUpdateMockHandler(async ({ request }) => {
      const input = await request.json()
      updates.push(input)
      stored = {
        ...stored,
        wonDealsCountedSince: input.countWonDeals ? '2026-03-01T10:00:00Z' : null,
      }
      return stored
    }),
  )
  return updates
}

test('says how many won deals made no Order, and asks before it stops counting', async () => {
  const updates = serveCRM(['integrations:manage'], {
    wonDealsCountedSince: '2026-03-01T10:00:00Z',
    wonDeals: { arriving: true, withoutOrder: 3, otherOrders: false },
  })
  const { screen } = await openStore(leadAds.providerId)

  const setting = screen.getByRole('switch', { name: 'Count won deals as Orders' })
  await setting.click()
  const dialog = screen.getByRole('dialog', { name: 'Stop counting won deals?' })
  await dialog.getByRole('button', { name: 'Stop counting' }).click()
  await expect.poll(() => updates).toEqual([{ name: leadAccount.name, countWonDeals: false }])
  await expect.element(setting).not.toBeChecked()
})

// An account that brings subscribers and keeps the word of who vouches for them. It returns the bodies the
// account was updated with and the addresses it was read at.
function serveNewsletter(permissions: Permission[], account: Partial<ConnectionDetails> = {}) {
  let stored: ConnectionDetails = {
    ...leadAccount,
    subscribers: { unverified: 3, applying: false },
    ...account,
  }
  const updates: unknown[] = []
  const reads: string[] = []
  serveLeadAds(permissions)
  worker.use(
    getSiteConnectionsGetMockHandler(({ request }) => {
      reads.push(request.url)
      return stored
    }),
    getSiteConnectionsUpdateMockHandler(async ({ request }) => {
      const input = await request.json()
      updates.push(input)
      stored = {
        ...stored,
        subscribers: { unverified: 3, applying: true },
        subscribersVouchedSince: input.vouchForSubscribers ? '2026-03-01T10:00:00Z' : null,
      }
      return stored
    }),
  )
  // The job of the setting ends: whoever is left is one the word cannot cover.
  const settle = (unverified: number) => {
    stored = { ...stored, subscribers: { unverified, applying: false } }
  }
  return { updates, settle, reads }
}

const VOUCH = "Treat the addresses of this service's subscribers as verified"

test('an Owner vouches for the subscribers of an account, whose unverified addresses it counts', async () => {
  const { updates, settle, reads } = serveNewsletter(['integrations:manage'])
  const { screen } = await openStore(leadAds.providerId)

  await expect
    .element(screen.getByText('3 subscribers have an address that is not verified'))
    .toBeVisible()
  const setting = screen.getByRole('switch', { name: VOUCH })
  await expect.element(setting).not.toBeChecked()
  await expectAccessible()
  // Not before: the accessibility check waits on a timer itself.
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'] })
  try {
    setting.element().focus()
    await userEvent.keyboard(' ')
    await expect
      .poll(() => updates)
      .toEqual([{ name: leadAccount.name, vouchForSubscribers: true }])
    await expect.element(setting).toBeChecked()
    await expect.element(screen.getByText(/^Vouched for since /)).toBeVisible()
    settle(1)
    await vi.advanceTimersByTimeAsync(2000)
    await expect
      .element(screen.getByText('1 subscriber has an address that is not verified'))
      .toBeVisible()
    // The one left does not keep the page asking.
    const settled = [...reads]
    await vi.advanceTimersByTimeAsync(10_000)
    expect(reads).toEqual(settled)
  } finally {
    vi.useRealTimers()
  }
})

test('says what stops being verified before it takes the word back', async () => {
  const { updates } = serveNewsletter(['integrations:manage'], {
    subscribersVouchedSince: '2026-03-01T10:00:00Z',
  })
  const { screen } = await openStore(leadAds.providerId)

  const setting = screen.getByRole('switch', { name: VOUCH })
  await setting.click()
  const dialog = screen.getByRole('dialog', {
    name: "Stop treating these subscribers' addresses as verified?",
  })
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Turn off' }).click()
  await expect.poll(() => updates).toEqual([{ name: leadAccount.name, vouchForSubscribers: false }])
  await expect.element(setting).not.toBeChecked()
})

// The account of a service this Instance no longer runs, with `services` what the Workspace still has
// connected once the account is deleted.
function serveRetired(services: SiteDataSourceSummary[] = []) {
  worker.use(
    getSiteConnectionsCatalogMockHandler([]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteIntegrationsListMockHandler([]),
    getSiteDataSourcesListMockHandler(services),
    getSiteConnectionsGetMockHandler({ ...leadAccount, providerId: 'retired-service' }),
    getSiteConnectionsDependenciesMockHandler({
      senders: [],
      topicSubscriptions: false,
      adAudiences: false,
      discardedDeliveries: 0,
      deleteBlockedBy: null,
    }),
    getSiteConnectionsDeleteMockHandler(),
    getSiteAdSpendReadingsGetMockHandler({ reading: null }),
  )
}

const retiredService: SiteDataSourceSummary = {
  providerId: 'retired-service',
  uses: [],
  connectionCount: 1,
  enabledCount: 1,
  attentionCount: 0,
  needsSetupCount: 0,
  disabled: false,
  lastActivityAt: null,
  canViewLiveEvents: false,
  connectionActivity: [{ connectionId: testId(46), lastActivityAt: null }],
}

test.each([
  {
    name: 'the last account leaves for the integrations',
    services: [],
    path: '/workspaces/101/settings/integrations',
  },
  {
    name: 'one of two accounts leaves for the service',
    services: [retiredService],
    path: '/workspaces/101/settings/integrations/retired-service',
  },
])(
  'an account whose Provider is no longer listed can be deleted: $name',
  async ({ services, path }) => {
    serveRetired(services)

    const { screen, router } = await openStore('retired-service')

    await expect.element(screen.getByRole('heading', { name: 'Brand account' })).toBeVisible()
    await expectAccessible()
    await openStoreActions(screen)
    await screen.getByRole('menuitem', { name: 'Review uses' }).click()
    await screen
      .getByRole('dialog', { name: 'Review uses' })
      .getByRole('button', { name: /^Delete/ })
      .click()
    await screen
      .getByRole('dialog', { name: 'Delete connection' })
      .getByRole('button', { name: 'Delete', exact: true })
      .click()

    await expect.poll(() => router.state.location.pathname).toBe(path)
  },
)

test('an account whose Provider is no longer listed keeps its reading of ad spend in reach', async () => {
  serveRetired([retiredService])
  worker.use(
    getSiteAdSpendReadingsGetMockHandler({
      reading: { state: 'paused', lastReadAt: null, nextReadAt: null, error: null, overlap: [] },
    }),
    getSiteAdSpendReadingsListSyncRunsMockHandler(page([])),
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['integrations:manage', 'ad_spend:manage'] }),
    ]),
  )

  const { screen } = await openStore('retired-service')

  await expect.element(screen.getByRole('heading', { name: 'Ad spend', exact: true })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Turn off' })).toBeVisible()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const uses = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(uses.getByRole('listitem')).toHaveTextContent('Ad spend')
})

test('an account is not called unused, nor deleted, while its reading of ad spend is unknown', async () => {
  serveRetired([retiredService])
  worker.use(
    http.get(getSiteAdSpendReadingsGetUrl(':workspaceId', ':connectionId'), () => siteRefusal(500)),
  )

  const { screen } = await openStore('retired-service')
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()

  const uses = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(uses.getByRole('alert')).toBeVisible()
  await expect.element(uses.getByRole('button', { name: /^Delete/ })).not.toBeInTheDocument()
})

test('the head of an open page follows the Warehouse feed that stops', async () => {
  const reports = siteProvider({
    providerId: 'example-warehouse',
    capabilities: ['warehouseFeed'],
    sends: false,
    takesConnections: true,
  })
  let current: ConnectionDetails = { ...store, providerId: reports.providerId }
  worker.use(
    getSiteConnectionsCatalogMockHandler([reports]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler(() => [current]),
    getSiteConnectionsGetMockHandler(() => current),
    getSiteWarehouseFeedsGetMockHandler({
      feed: { state: 'running', loading: false, interval: '6h', tables: [] },
    }),
  )
  vi.useFakeTimers({
    toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout', 'Date'],
  })
  try {
    const { screen } = await openStore(reports.providerId)
    await expect.element(screen.getByText('OK', { exact: true })).toBeVisible()

    current = { ...current, status: 'needs_attention', troubles: ['warehouseFeed'] }
    await vi.advanceTimersByTimeAsync(10_000)
    await screen.getByRole('button', { name: 'Needs attention' }).click()
    await expect
      .element(screen.getByText('The Warehouse feed has stopped or keeps failing.'))
      .toBeVisible()
  } finally {
    vi.useRealTimers()
  }
})

test('reviews all affected store and sending uses before pausing the account', async () => {
  let record = store
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler(() => [record]),
    getSiteConnectionsGetMockHandler(() => record),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
    getSiteConnectionsDependenciesMockHandler({
      topicSubscriptions: true,
      adAudiences: false,
      discardedDeliveries: 0,
      deleteBlockedBy: 'topicSubscriptions',
      senders: [
        { id: testId(58), name: 'Primary sender' },
        { id: testId(59), name: 'Secondary sender' },
      ],
    }),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsPauseUrl(':workspaceId', ':connectionId'),
      () => {
        record = { ...record, paused: true }
        return HttpResponse.json(record)
      },
    ),
  )

  const { screen } = await openStore()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  const impact = screen.getByRole('dialog', { name: 'Pause all uses' })
  await expect.element(impact.getByText('Order and customer imports')).toBeVisible()
  await expect.element(impact.getByText('Event subscriptions')).toBeVisible()
  await expect.element(impact.getByText('Primary sender')).toBeVisible()
  await expect.element(impact.getByText('Secondary sender')).toBeVisible()
  await expectAccessible()
  await impact.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(screen.getByRole('button', { name: 'Remove subscription' })).toBeVisible()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  await impact.getByRole('button', { name: 'Pause all uses' }).click()
  await openStoreActions(screen)
  await expect.element(screen.getByRole('menuitem', { name: 'Resume uses' })).toBeVisible()
})

test('a Member who manages Connections inspects operation outcomes and recovers a delivery', async () => {
  const settled: string[] = []
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler({
      items: [
        {
          id: testId(57),
          kind: 'order.paid',
          outcome: 'failed',
          receivedAt: '2026-12-17T11:00:00Z',
        },
        {
          id: testId(56),
          kind: 'order.paid',
          outcome: 'conflict',
          receivedAt: '2026-12-17T10:00:00Z',
        },
        {
          id: testId(55),
          kind: 'order.paid',
          outcome: 'conflict',
          receivedAt: '2026-12-17T09:00:00Z',
          acknowledgedAt: '2026-12-17T09:30:00Z',
        },
      ],
      page: 1,
      pageSize: 25,
      totalItems: 3,
      totalPages: 1,
    }),
    http.post<{ workspaceId: string; businessEventDeliveryId: string }>(
      getSiteConnectionsRetryBusinessEventDeliveryUrl(':workspaceId', ':businessEventDeliveryId'),
      ({ params }) => {
        settled.push(`retry ${params.businessEventDeliveryId}`)
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; businessEventDeliveryId: string }>(
      getSiteConnectionsDiscardBusinessEventDeliveryUrl(':workspaceId', ':businessEventDeliveryId'),
      ({ params }) => {
        settled.push(`discard ${params.businessEventDeliveryId}`)
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; businessEventDeliveryId: string }>(
      getSiteConnectionsAcknowledgeBusinessEventDeliveryUrl(
        ':workspaceId',
        ':businessEventDeliveryId',
      ),
      ({ params }) => {
        settled.push(`acknowledge ${params.businessEventDeliveryId}`)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('button', { name: 'Acknowledge' })).toBeVisible()
  await expectAccessible()
  // A discard asks first: cancelling keeps the delivery, confirming drops it.
  const failed = screen.getByRole('row', { name: /Processing retries exhausted/ })
  await failed.getByRole('button', { name: 'Retry' }).click()
  await expect.poll(() => settled).toEqual([`retry ${testId(57)}`])
  await failed.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Discard' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()
  await screen.getByRole('button', { name: 'Acknowledge' }).click()
  await expect.poll(() => settled).toEqual([`retry ${testId(57)}`, `acknowledge ${testId(56)}`])
  await failed.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Discard' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Discard' }).click()
  await expect
    .poll(() => settled)
    .toEqual([`retry ${testId(57)}`, `acknowledge ${testId(56)}`, `discard ${testId(57)}`])
})

test('configures and copies the receiving address for a manual callback source', async () => {
  const provider: SiteProviderCatalogEntry = {
    ...SHOPIFY_SETUP_PROVIDER,
    providerId: 'example-direct-feed',
    displayName: 'Example direct feed',
    setup: 'accountSchema',
    accountSchema: '',
    canAuthorizeAccount: false,
    capabilities: [],
    dataSource: {
      receiveEvents: {
        mode: 'direct',
        accountConsentForms: false,
        consentForms: [
          {
            id: 'ticket-form',
            displayName: 'Ticket form',
            questions: [{ id: 'required', wording: 'I agree to receive updates', required: true }],
          },
        ],
        settingsSchema: JSON.stringify({
          type: 'object',
          additionalProperties: false,
          properties: { token: { type: 'string', title: 'Verification token', writeOnly: true } },
          required: ['token'],
        }),
      },
      subscriptionTopics: [],
      importStreams: [],
    },
  }
  const { oauthMetadata: _oauthMetadata, ...baseConnection } = store
  const connection: ConnectionDetails = {
    ...baseConnection,
    name: 'Manual callback',
    canChangeAuthorization: false,
    canCheck: false,
    providerId: provider.providerId,
  }
  const address = 'https://app.example.com/hooks/connections/manual-callback-address'
  let reception: SiteReception = {
    address,
    configured: false,
    values: {},
    consentQuestions: {},
  }
  worker.use(
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([connection]),
    getSiteConnectionsGetMockHandler(connection),
    getSiteConnectionsGetReceptionMockHandler(() => reception),
    getSiteConnectionsPutReceptionMockHandler(async ({ request }) => {
      expect(await request.json()).toEqual({
        values: {},
        secrets: { token: 'verification-test-value' },
        consentQuestions: { 'ticket-form': 'required' },
      })
      reception = {
        address,
        configured: true,
        values: {},
        consentQuestions: { 'ticket-form': 'required' },
      }
      return reception
    }),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )

  const { screen } = await openStore(provider.providerId)
  const hint =
    'Create a webhook at the service with this address, then enter its signing secret in the callback verification settings'
  await expect.element(screen.getByLabelText('Receiving address')).toHaveValue(address)
  await expect.element(screen.getByText(hint)).toBeVisible()
  await screen.getByRole('button', { name: 'Edit callback verification settings' }).click()
  await screen.getByLabelText(/Verification token/).fill('verification-test-value')
  await screen.getByRole('combobox', { name: 'Marketing consent question for Ticket form' }).click()
  await screen.getByRole('option', { name: 'I agree to receive updates' }).click()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Direct callbacks' })
    .getByRole('button', { name: 'Save', exact: true })
    .click()
  await expect.element(screen.getByText(hint)).not.toBeInTheDocument()
  await expect.element(screen.getByLabelText('Receiving address')).toHaveValue(address)
})

function leadFormsProvider(): SiteProviderCatalogEntry {
  return {
    ...SHOPIFY_SETUP_PROVIDER,
    providerId: 'example-lead-forms',
    displayName: 'Example lead forms',
    setup: 'accountSchema',
    accountSchema: '',
    canAuthorizeAccount: false,
    capabilities: [],
    dataSource: {
      receiveEvents: {
        mode: 'direct',
        accountConsentForms: true,
        settingsSchema: JSON.stringify({
          type: 'object',
          additionalProperties: false,
          properties: {
            appId: { type: 'string', title: 'App ID' },
            token: { type: 'string', title: 'Verification token', writeOnly: true },
          },
          required: ['appId', 'token'],
        }),
      },
      subscriptionTopics: [],
      importStreams: [],
    },
  }
}

// openLeadForms opens the verification settings of a saved Connection whose forms are the account's.
async function openLeadForms(reception: Partial<SiteReception> = {}) {
  const provider = leadFormsProvider()
  const { oauthMetadata: _oauthMetadata, ...base } = store
  const connection: ConnectionDetails = {
    ...base,
    canChangeAuthorization: false,
    providerId: provider.providerId,
  }
  worker.use(
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([connection]),
    getSiteConnectionsGetMockHandler(connection),
    getSiteConnectionsGetReceptionMockHandler({
      address: 'https://app.example.com/hooks/connections/lead-forms',
      configured: true,
      values: { appId: '42' },
      consentQuestions: {},
      ...reception,
    }),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )
  const { screen } = await openStore(provider.providerId)
  await screen.getByRole('button', { name: 'Edit callback verification settings' }).click()
  return screen
}

test('picks the consent question of an account form without typing the secret again', async () => {
  let saved: unknown
  worker.use(
    getSiteConnectionsListConsentFormsMockHandler({
      forms: [
        {
          id: 'spring',
          displayName: 'Spring webinar',
          questions: [{ id: 'news', wording: 'Send me product news', required: false }],
        },
      ],
      incomplete: true,
    }),
    getSiteConnectionsPutReceptionMockHandler(async ({ request }) => {
      saved = await request.json()
      return { address: null, configured: true, values: {}, consentQuestions: { spring: 'news' } }
    }),
  )

  const screen = await openLeadForms()
  await screen
    .getByRole('combobox', { name: 'Marketing consent question for Spring webinar' })
    .click()
  await screen.getByRole('option', { name: 'Send me product news' }).click()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Direct callbacks' })
    .getByRole('button', { name: 'Save', exact: true })
    .click()
  await expect
    .poll(() => saved)
    .toEqual({ values: { appId: '42' }, secrets: {}, consentQuestions: { spring: 'news' } })
})

test('shows a saved question that is no longer listed and takes it back', async () => {
  let saved: unknown
  worker.use(
    getSiteConnectionsListConsentFormsMockHandler({ forms: [], incomplete: false }),
    getSiteConnectionsPutReceptionMockHandler(async ({ request }) => {
      saved = await request.json()
      return { address: null, configured: true, values: {}, consentQuestions: {} }
    }),
  )

  const screen = await openLeadForms({ consentQuestions: { archived: 'news' } })
  await expect
    .element(screen.getByRole('combobox', { name: 'Marketing consent question for archived' }))
    .toHaveValue('Saved question, not in the list now')
  await screen.getByRole('button', { name: 'Clear', includeHidden: true }).click()
  await expect.element(screen.getByText('No form has a consent question')).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Direct callbacks' })
    .getByRole('button', { name: 'Save', exact: true })
    .click()
  await expect
    .poll(() => saved)
    .toEqual({ values: { appId: '42' }, secrets: {}, consentQuestions: {} })
})

test('renders subscription settings and recovers from a failed topic change', async () => {
  const parametersSchema = JSON.stringify({
    type: 'object',
    additionalProperties: false,
    properties: { queue: { type: 'string', title: 'Queue' } },
    required: ['queue'],
  })
  const provider: SiteProviderCatalogEntry = {
    ...SHOPIFY_SETUP_PROVIDER,
    providerId: 'example-helpdesk',
    displayName: 'Example Helpdesk',
    setup: 'accountSchema',
    capabilities: [],
    dataSource: {
      receiveEvents: { mode: 'direct', accountConsentForms: false, settingsSchema: '' },
      subscriptionTopics: [{ id: 'ticket-closed', displayName: 'Ticket closed', parametersSchema }],
      importStreams: [
        {
          id: 'closures',
          displayName: 'Ticket closures',
          reader: 'events',
          syncModes: ['backfill'],
          parametersSchema: '',
        },
      ],
    },
  }
  const { oauthMetadata: _oauthMetadata, ...base } = store
  const connection = { ...base, providerId: provider.providerId }
  let subscription: SiteTopicSubscription = {
    id: 'ticket-closed',
    displayName: 'Ticket closed',
    parametersSchema,
    parameters: {},
    state: 'inactive',
    active: false,
    desiredActive: false,
    canActivate: true,
    canRemove: false,
    offered: true,
  }
  const updated: SiteTopicSubscription = {
    ...subscription,
    parameters: { queue: 'Customer support' },
    state: 'active',
    active: true,
    desiredActive: true,
    canRemove: true,
    offered: true,
  }
  const nextResponse = inTurn<SiteTopicSubscription>(
    () => ({ ...updated, state: 'failed', active: false, issue: 'temporarilyUnavailable' }),
    () => updated,
  )
  worker.use(
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([connection]),
    getSiteConnectionsGetMockHandler(connection),
    getSiteConnectionsListTopicSubscriptionsMockHandler(() => [subscription]),
    getSiteConnectionsPutTopicSubscriptionMockHandler(async ({ request }) => {
      expect(await request.json()).toEqual({
        active: true,
        parameters: { queue: 'Customer support' },
      })
      subscription = nextResponse()
      return subscription
    }),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )
  const { screen } = await openStore(provider.providerId)
  await expect.element(screen.getByRole('heading', { name: 'Ticket closed' })).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Subscribe', exact: true }).click()
  const dialog = screen.getByRole('dialog', { name: 'Ticket closed' })
  await dialog.getByLabelText(/Queue/).fill('Customer support')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Save', exact: true }).click()
  await expect.element(screen.getByText('Subscription change failed')).toBeVisible()
  await screen.getByRole('button', { name: 'Retry subscription change' }).click()
  await expect.element(dialog.getByLabelText(/Queue/)).toHaveValue('Customer support')
  await dialog.getByRole('button', { name: 'Save', exact: true }).click()
  await expect.element(screen.getByText('Subscribed', { exact: true })).toBeVisible()
})

test('Test connection asks anew while a check of the same store still runs', async () => {
  const first = requestGate()
  const answer = { permissions: [], warnings: [], features: [] }
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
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

  const { screen } = await openStore()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  await first.received
  await userEvent.keyboard('{Escape}')
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const check = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(check.getByText('Available', { exact: true })).toBeVisible()
  first.release()
  await idle()
  await expect.element(check.getByText('Available', { exact: true })).toBeVisible()
})
