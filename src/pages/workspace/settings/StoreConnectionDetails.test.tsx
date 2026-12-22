import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  ConnectionDetails,
  ConnectionResource,
  OrderImportProgress,
  SiteStartConnectionOAuthInput,
  SiteProviderCatalogEntry,
  SiteTopicSubscription,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsGetReceptionMockHandler,
  getSiteConnectionsPutReceptionMockHandler,
  getSiteConnectionsListTopicSubscriptionsMockHandler,
  getSiteConnectionsPutTopicSubscriptionMockHandler,
  getSiteConnectionsListStoreOrderEventsMockHandler,
  getSiteConnectionsGetOrderImportMockHandler,
  getSiteConnectionsDependenciesMockHandler,
  getSiteConnectionsCheckMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsListUrl,
  getSiteConnectionsCheckUrl,
  getSiteConnectionsGetUrl,
  getSiteConnectionsPutTopicSubscriptionUrl,
  getSiteConnectionsGetOrderImportUrl,
  getSiteConnectionsRunOrderImportUrl,
  getSiteConnectionsPauseUrl,
  getSiteConnectionsCreateOAuthAttemptUrl,
  getSiteConnectionsDiscardStoreOrderEventUrl,
  getSiteConnectionsListStoreOrderEventsUrl,
  getSiteConnectionsRetryStoreOrderEventUrl,
  getSiteConnectionsAcknowledgeStoreOrderEventUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as newConnectionRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/new.tsx'
import { answerOf, inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  SHOPIFY_DATA_SOURCE,
  SHOPIFY_SETUP_PROVIDER,
  noProviderLimit,
  standing,
  testId,
  workspace,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { PlatformSourcePage } from './platform-source.tsx'
import { NewStoreConnectionModal } from './StoreConnections.tsx'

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

  ...noProviderLimit(),
  standing: standing(),
  waitingOrderEvents: 0,
  needsAttention: false,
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
}

const inactiveOrderTopic: SiteTopicSubscription = {
  ...activeOrderTopic,
  state: 'inactive',
  active: false,
  desiredActive: false,
  canRemove: false,
}

beforeEach(() => {
  worker.use(getSiteConnectionsGetReceptionMockHandler({ address: null, consentQuestions: {} }))
})

test('a paused store says how many deliveries wait for its resume', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler({ ...store, paused: true, waitingOrderEvents: 3 }),
  )

  const { screen } = await openStore()
  await expect
    .element(screen.getByText('3 order deliveries are waiting for the connection to resume.'))
    .toBeVisible()
})

async function openStore(providerId = store.providerId, page?: string) {
  worker.use(getSiteDataSourcesListMockHandler([]), getSiteEventSourcesListMockHandler([]))
  return renderWithRouter(<PlatformSourcePage />, {
    ...withSearch(routeMount(platformRoute, { workspaceId: '101', platform: providerId }), {
      connectionId: JSON.stringify(store.id),
      ...(page && { page }),
    }),
    destinations: [{ route: newConnectionRoute, ui: <NewStoreConnectionModal /> }],
  })
}

test('a Member can read store authorization and callback verification rules', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('Account example-store.myshopify.com')).toBeVisible()
  await expect.element(screen.getByText('read_orders', { exact: true })).toBeVisible()
  await expect.element(screen.getByText(/Sphericon verifies callbacks from Shopify/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('starts live order delivery independently and resumes a failed historical import', async () => {
  let subscription = inactiveOrderTopic
  let progress: OrderImportProgress = {
    syncMode: 'backfill',
    parameters: {},
    started: true,
    complete: false,
    failed: false,
    processed: 12,
  }
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    http.get<{ workspaceId: string }>(getSiteConnectionsListUrl(':workspaceId'), () =>
      HttpResponse.json([store]),
    ),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      () => HttpResponse.json(store),
    ),
    http.post(
      getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
      inTurn(
        () =>
          HttpResponse.json({
            access: 'available',
            permissions: [],
            warnings: [],
            features: [
              {
                capability: 'deliveryCallbacks',
                availability: 'unavailable',
                issue: 'permissionDenied',
              },
            ],
          }),
        () =>
          HttpResponse.json({
            access: 'available',
            permissions: [],
            warnings: [],
            features: [{ capability: 'deliveryCallbacks', availability: 'available' }],
          }),
      ),
    ),
    getSiteConnectionsListTopicSubscriptionsMockHandler(() => [subscription]),
    http.put(
      getSiteConnectionsPutTopicSubscriptionUrl(':workspaceId', ':connectionId', ':topicId'),
      () => {
        subscription = activeOrderTopic
        return HttpResponse.json(subscription)
      },
    ),
    getSiteConnectionsListStoreOrderEventsMockHandler({
      items: [],
      page: 1,
      pageSize: 25,
      totalItems: 0,
      totalPages: 0,
    }),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetOrderImportUrl(':workspaceId', ':connectionId', {
        streamId: 'orders',
      }).replace('?streamId=orders', ''),
      () => HttpResponse.json(progress),
    ),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsRunOrderImportUrl(':workspaceId', ':connectionId', {
        streamId: 'orders',
      }).replace('?streamId=orders', ''),
      () => {
        progress = { ...progress, failed: true }
        return HttpResponse.json(progress)
      },
      { once: true },
    ),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsRunOrderImportUrl(':workspaceId', ':connectionId', {
        streamId: 'orders',
      }).replace('?streamId=orders', ''),
      () => {
        progress = { ...progress, started: true, complete: true, failed: false, processed: 16 }
        return HttpResponse.json(progress)
      },
    ),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('dialog', { name: 'Test store' })).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('read_orders', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const check = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(check.getByText('Unavailable')).toBeVisible()
  await check.getByRole('button', { name: 'Test again' }).click()
  await expect.element(check.getByText('Unavailable')).not.toBeInTheDocument()
  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'Subscribe' }).click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Test store' }).getByText('Subscribed'))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Orders', exact: true }).click()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()

  await screen.getByRole('button', { name: 'Resume import' }).click()
  await expect.element(screen.getByText('Order import interrupted')).toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()
  await screen.getByRole('button', { name: 'Resume import' }).click()
  await expect.element(screen.getByText('Import complete')).toBeVisible()
  await expect.element(screen.getByText('16 orders processed')).toBeVisible()
  await expectAccessible()
  await userEvent.keyboard('{Escape}')
  await expect
    .element(screen.getByRole('dialog', { name: 'Test store' }).getByText('Subscribed'))
    .toBeVisible()
  await expectAccessible()
})

test('pausing historical import keeps a live subscription and its event history', async () => {
  const nextPage = Promise.withResolvers<Response>()
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListStoreOrderEventsMockHandler({
      items: [
        {
          id: testId(56),
          kind: 'orderPaid',
          outcome: 'applied',
          operations: [{ kind: 'order', outcome: 'accepted' }],
          receivedAt: '2026-12-17T10:00:00Z',
        },
      ],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
    getSiteConnectionsGetOrderImportMockHandler({
      syncMode: 'backfill',
      parameters: {},
      started: true,
      complete: false,
      failed: false,
      processed: 12,
    }),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsRunOrderImportUrl(':workspaceId', ':connectionId', {
        streamId: 'orders',
      }).replace('?streamId=orders', ''),
      async () => nextPage.promise,
      { once: true },
    ),
  )

  const { screen } = await openStore()
  await expect
    .element(screen.getByRole('dialog', { name: 'Test store' }).getByText('Subscribed'))
    .toBeVisible()
  await expect.element(screen.getByText('Order · Accepted', { exact: true })).toBeVisible()
  await screen.getByRole('button', { name: 'Orders', exact: true }).click()
  await screen.getByRole('button', { name: 'Resume import' }).click()
  await screen.getByRole('button', { name: 'Pause import' }).click()
  nextPage.resolve(
    HttpResponse.json({ started: true, complete: false, failed: false, processed: 12 }),
  )

  await expect.element(screen.getByRole('button', { name: 'Resume import' })).toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()
  await expectAccessible()
  await userEvent.keyboard('{Escape}')
  await expect
    .element(screen.getByRole('dialog', { name: 'Test store' }).getByText('Subscribed'))
    .toBeVisible()
  await expect.element(screen.getByText('Order · Accepted', { exact: true })).toBeVisible()
})

test('reviews all affected store and sending uses before pausing the account', async () => {
  let record: ConnectionResource = store
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    http.get<{ workspaceId: string }>(getSiteConnectionsListUrl(':workspaceId'), () =>
      HttpResponse.json([record]),
    ),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      () => HttpResponse.json(record),
    ),
    getSiteConnectionsListStoreOrderEventsMockHandler({
      items: [],
      page: 1,
      pageSize: 25,
      totalItems: 0,
      totalPages: 0,
    }),
    getSiteConnectionsGetOrderImportMockHandler({
      syncMode: 'backfill',
      parameters: {},
      started: false,
      complete: false,
      failed: false,
      processed: 0,
    }),
    getSiteConnectionsDependenciesMockHandler({
      topicSubscriptions: true,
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
  await expect.element(screen.getByText('No verified deliveries yet.')).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  const impact = screen.getByRole('dialog', { name: 'Pause all uses' })
  await expect.element(impact.getByText('Order and customer imports')).toBeVisible()
  await expect.element(impact.getByText('Event subscriptions')).toBeVisible()
  await expect.element(impact.getByText('Primary sender')).toBeVisible()
  await expect.element(impact.getByText('Secondary sender')).toBeVisible()
  await expectAccessible()
  await impact.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(screen.getByRole('button', { name: 'Remove subscription' })).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  await impact.getByRole('button', { name: 'Pause all uses' }).click()
  await expect.element(screen.getByText('No verified deliveries yet.')).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await expect.element(screen.getByRole('menuitem', { name: 'Resume uses' })).toBeVisible()
})

test('offers to reauthorize the same store when the connection check reports a missing grant', async () => {
  const requests: unknown[] = []
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetOrderImportMockHandler({
      syncMode: 'backfill',
      parameters: {},
      started: false,
      complete: false,
      failed: false,
      processed: 0,
    }),
    getSiteConnectionsListStoreOrderEventsMockHandler({
      items: [],
      page: 1,
      pageSize: 25,
      totalItems: 0,
      totalPages: 0,
    }),
    getSiteConnectionsCheckMockHandler({
      access: 'available',
      features: [],
      warnings: [],
      permissions: [
        { permission: 'read_customers', availability: 'available' },
        { permission: 'read_orders', availability: 'unavailable' },
      ],
    }),
    http.post<{ workspaceId: string }, SiteStartConnectionOAuthInput>(
      getSiteConnectionsCreateOAuthAttemptUrl(':workspaceId'),
      async ({ request }) => {
        requests.push(await request.json())
        return siteRefusal(503, { fields: {}, form: 'Reauthorize request stopped for this test' })
      },
    ),
  )
  const { screen } = await openStore()
  await expect.element(screen.getByText('No verified deliveries yet.')).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(dialog.getByText(/requests a fixed set of permissions/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Reauthorize' }).click()
  await expect
    .poll(() => requests)
    .toEqual([{ providerId: 'shopify', connectionId: store.id, name: '', account: '' }])
})

test('a store the catalog declares by capabilities and setup gets the same screens under any provider id', async () => {
  const example = { ...store, providerId: 'example-shop' }
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...SHOPIFY_SETUP_PROVIDER,
        providerId: 'example-shop',
        displayName: 'Example Shop',
        canAuthorizeAccount: true,
        accountSchema: JSON.stringify({
          type: 'object',
          required: ['store'],
          properties: { store: { type: 'string', description: 'Enter your account slug.' } },
        }),
      },
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([example]),
    getSiteConnectionsGetMockHandler(example),
    getSiteConnectionsListTopicSubscriptionsMockHandler([inactiveOrderTopic]),
    getSiteConnectionsGetOrderImportMockHandler({
      syncMode: 'backfill',
      parameters: {},
      started: false,
      complete: false,
      failed: false,
      processed: 0,
    }),
    getSiteConnectionsListStoreOrderEventsMockHandler({
      items: [],
      page: 1,
      pageSize: 25,
      totalItems: 0,
      totalPages: 0,
    }),
  )

  const { screen } = await openStore(example.providerId)
  await expect
    .element(screen.getByText(/Sphericon verifies callbacks from Example Shop/))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Orders', exact: true }).click()
  await expect
    .element(
      screen
        .getByRole('dialog', { name: 'Orders' })
        .getByText(
          'Import paid orders available to this connection without triggering Automations.',
        ),
    )
    .toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await expect.element(screen.getByRole('menuitem', { name: 'Revoke authorization' })).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'Close' })
    .click()
  await screen.getByRole('link', { name: 'Add store connection' }).click()
  const add = screen.getByRole('dialog', { name: 'Add store connection' })
  await expect.element(add.getByRole('textbox', { name: 'store' })).toBeVisible()
  await expect.element(add.getByText('Enter your account slug.')).toBeVisible()
  await expect.element(add.getByRole('button', { name: 'Continue to authorization' })).toBeVisible()
})

test('a store whose setup is not OAuth offers no revoke and no callback verification copy', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...SHOPIFY_SETUP_PROVIDER,
        dataSource: { ...SHOPIFY_DATA_SOURCE, subscriptionTopics: [] },
        setup: 'accountSchema',
      },
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetOrderImportMockHandler({
      syncMode: 'backfill',
      parameters: {},
      started: false,
      complete: false,
      failed: false,
      processed: 0,
    }),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Data sync' })).toBeVisible()
  await expect.element(screen.getByText(/Sphericon verifies callbacks/)).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).not.toBeInTheDocument()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Revoke authorization' }))
    .not.toBeInTheDocument()
})

test('a Member who manages Connections inspects operation outcomes and recovers a delivery', async () => {
  const settled: string[] = []
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetOrderImportMockHandler({
      syncMode: 'backfill',
      parameters: {},
      started: true,
      complete: true,
      failed: false,
      processed: 12,
    }),
    getSiteConnectionsListStoreOrderEventsMockHandler({
      items: [
        {
          id: testId(57),
          kind: 'order.paid',
          outcome: 'failed',
          operations: [
            { kind: 'identify', outcome: 'accepted' },
            { kind: 'other', outcome: 'ignored' },
            { kind: 'track', outcome: 'refused' },
            { kind: 'track', outcome: 'failed' },
          ],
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
    http.post<{ workspaceId: string; orderEventId: string }>(
      getSiteConnectionsRetryStoreOrderEventUrl(':workspaceId', ':orderEventId'),
      ({ params }) => {
        settled.push(`retry ${params.orderEventId}`)
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; orderEventId: string }>(
      getSiteConnectionsDiscardStoreOrderEventUrl(':workspaceId', ':orderEventId'),
      ({ params }) => {
        settled.push(`discard ${params.orderEventId}`)
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; orderEventId: string }>(
      getSiteConnectionsAcknowledgeStoreOrderEventUrl(':workspaceId', ':orderEventId'),
      ({ params }) => {
        settled.push(`acknowledge ${params.orderEventId}`)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('button', { name: 'Acknowledge' })).toBeVisible()
  await expectAccessible()
  // A discard asks first: cancelling keeps the delivery, confirming drops it.
  const failed = screen.getByRole('row', { name: /Processing retries exhausted/ })
  await expect.element(failed.getByText('Identify · Accepted')).toBeVisible()
  await expect.element(failed.getByText('Other operation · Ignored')).toBeVisible()
  await expect.element(failed.getByText('Track · Refused')).toBeVisible()
  await expect.element(failed.getByText('Track · Failed')).toBeVisible()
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

test('a Member without the right to manage Connections sees no delivery to settle', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetOrderImportMockHandler({
      syncMode: 'backfill',
      parameters: {},
      started: false,
      complete: false,
      failed: false,
      processed: 0,
    }),
    getSiteConnectionsListStoreOrderEventsMockHandler({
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
      ],
      page: 1,
      pageSize: 25,
      totalItems: 2,
      totalPages: 1,
    }),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('Processing retries exhausted')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Acknowledge' })).not.toBeInTheDocument()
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
    providerId: provider.providerId,
  }
  const address = 'https://app.example.com/hooks/events/manual-callback-address'
  let reception: { address: string | null; consentQuestions: Record<string, string> } = {
    address: null,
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
        settings: { token: 'verification-test-value' },
        consentQuestions: { 'ticket-form': 'required' },
      })
      reception = { address, consentQuestions: { 'ticket-form': 'required' } }
      return reception
    }),
    getSiteConnectionsListStoreOrderEventsMockHandler({
      items: [],
      page: 1,
      pageSize: 25,
      totalItems: 0,
      totalPages: 0,
    }),
  )

  const { screen } = await openStore(provider.providerId)
  await expect
    .element(screen.getByRole('heading', { name: 'Authentication' }))
    .not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Edit callback verification settings' }).click()
  await screen.getByLabelText(/Verification token/).fill('verification-test-value')
  await screen.getByRole('combobox', { name: 'Marketing consent question for Ticket form' }).click()
  await screen.getByRole('option', { name: 'I agree to receive updates' }).click()
  await expect
    .element(screen.getByText('This question is required. Its answers cannot record consent.'))
    .toBeVisible()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Direct callbacks' })
    .getByRole('button', { name: 'Save', exact: true })
    .click()
  await expect.element(screen.getByLabelText('Receiving address')).toHaveValue(address)
  await screen.getByRole('button', { name: 'Copy Receiving address' }).click()
  await expect.element(screen.getByText('No verified deliveries yet.')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).not.toBeInTheDocument()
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
      receiveEvents: { mode: 'direct', settingsSchema: '' },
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
  }
  const updated: SiteTopicSubscription = {
    ...subscription,
    parameters: { queue: 'Customer support' },
    state: 'active',
    active: true,
    desiredActive: true,
    canRemove: true,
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
    getSiteConnectionsListStoreOrderEventsMockHandler({
      items: [],
      page: 1,
      pageSize: 25,
      totalItems: 0,
      totalPages: 0,
    }),
  )
  const { screen } = await openStore(provider.providerId)
  await expect.element(screen.getByRole('heading', { name: 'Ticket closed' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Ticket closures' })).toBeVisible()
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
  await expect
    .element(screen.getByRole('heading', { name: 'Order import' }))
    .not.toBeInTheDocument()
})

// One page of a store's order events, of 26 deliveries at 25 a page.
const eventsPage = (page: number, kind: string) => () =>
  HttpResponse.json({
    items: [
      { id: testId(60 - page), kind, outcome: 'applied', receivedAt: '2026-12-17T10:00:00Z' },
    ],
    page,
    pageSize: 25,
    totalItems: 26,
    totalPages: 2,
  })

test("pages a store's order events by number, the page in the URL, with the total", async () => {
  const asked: (string | null)[][] = []
  const answers = new Map<string | null, () => Response>([
    ['1', eventsPage(1, 'order.paid')],
    ['2', eventsPage(2, 'order.refunded')],
  ])
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetOrderImportMockHandler({
      syncMode: 'backfill',
      parameters: {},
      started: true,
      complete: true,
      failed: false,
      processed: 12,
    }),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsListStoreOrderEventsUrl(':workspaceId', ':connectionId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        asked.push([query.get('page'), query.get('pageSize')])
        return answerOf(answers, query.get('page'))()
      },
    ),
  )

  const { screen, router } = await openStore()
  await expect.element(screen.getByText('order.paid')).toBeVisible()
  await expect.element(screen.getByText('order.refunded')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Next page' }).click()

  await expect.element(screen.getByText('order.refunded')).toBeVisible()
  expect(router.state.location.search).toMatchObject({ page: 2 })
  expect(asked).toContainEqual(['2', '25'])
})

test("opens the order events page of the route's search", async () => {
  const asked: (string | null)[] = []
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetOrderImportMockHandler({
      syncMode: 'backfill',
      parameters: {},
      started: true,
      complete: true,
      failed: false,
      processed: 12,
    }),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsListStoreOrderEventsUrl(':workspaceId', ':connectionId'),
      ({ request }) => {
        asked.push(new URL(request.url).searchParams.get('page'))
        return HttpResponse.json({
          items: [
            {
              id: testId(58),
              kind: 'order.refunded',
              outcome: 'applied',
              receivedAt: '2026-12-17T10:00:00Z',
            },
          ],
          page: 2,
          pageSize: 25,
          totalItems: 26,
          totalPages: 2,
        })
      },
    ),
  )

  const { screen } = await openStore(store.providerId, '2')
  await expect.element(screen.getByText('order.refunded')).toBeVisible()
  expect(asked).toContain('2')
})
