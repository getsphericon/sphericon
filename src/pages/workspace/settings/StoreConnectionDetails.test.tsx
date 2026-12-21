import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  ConnectionDetails,
  ConnectionResource,
  OrderImportProgress,
  SiteStartConnectionOAuthInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsListStoreOrderEventsMockHandler,
  getSiteConnectionsGetOrderImportMockHandler,
  getSiteConnectionsDependenciesMockHandler,
  getSiteConnectionsCheckMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsListUrl,
  getSiteConnectionsCheckUrl,
  getSiteConnectionsGetUrl,
  getSiteConnectionsPutOrderSubscriptionUrl,
  getSiteConnectionsGetOrderImportUrl,
  getSiteConnectionsRunOrderImportUrl,
  getSiteConnectionsPauseUrl,
  getSiteConnectionsCreateOAuthAttemptUrl,
  getSiteConnectionsDiscardStoreOrderEventUrl,
  getSiteConnectionsAcknowledgeStoreOrderEventUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/new.tsx'
import { inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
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
import { ConnectStorePage } from './connect-store.tsx'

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
  orderSubscriptionState: 'inactive',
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

test('a paused store says how many deliveries wait for its resume', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler({ ...store, paused: true, waitingOrderEvents: 3 }),
  )

  const { screen } = await openStore()
  await expect
    .element(screen.getByText('3 order deliveries are waiting for the connection to resume.'))
    .toBeVisible()
})

async function openStore(providerId = store.providerId) {
  worker.use(getSiteDataSourcesListMockHandler([]))
  return renderWithRouter(
    <ConnectStorePage />,
    withSearch(routeMount(Route, { workspaceId: '101' }), {
      providerId,
      connectionId: JSON.stringify(store.id),
    }),
  )
}

test('a Member can read store authorization and callback verification rules', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('Account example-store.myshopify.com')).toBeVisible()
  await expect.element(screen.getByText('read_orders', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByText(/For Shopify order callbacks, Sphericon verifies the signature/))
    .toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Start live orders' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('starts live order delivery independently and resumes a failed historical import', async () => {
  let record = store
  let progress: OrderImportProgress = { started: true, complete: false, processed: 12 }
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    http.get<{ workspaceId: string }>(getSiteConnectionsListUrl(':workspaceId'), () =>
      HttpResponse.json([record]),
    ),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      () => HttpResponse.json(record),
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
                capability: 'businessEvents',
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
            features: [{ capability: 'businessEvents', availability: 'available' }],
          }),
      ),
    ),
    http.put<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsPutOrderSubscriptionUrl(':workspaceId', ':connectionId'),
      () => {
        record = { ...store, orderSubscriptionState: 'active' }
        return HttpResponse.json({ state: 'active' })
      },
    ),
    getSiteConnectionsListStoreOrderEventsMockHandler({ items: [], nextCursor: null }),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetOrderImportUrl(':workspaceId', ':connectionId'),
      () => HttpResponse.json(progress),
    ),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsRunOrderImportUrl(':workspaceId', ':connectionId'),
      () => siteRefusal(503, { fields: {}, form: 'The store could not provide orders' }),
      { once: true },
    ),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsRunOrderImportUrl(':workspaceId', ':connectionId'),
      () => {
        progress = { started: true, complete: true, processed: 16 }
        return HttpResponse.json(progress)
      },
    ),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('dialog', { name: 'Test store' })).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('read_orders', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const check = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(check.getByText('Unavailable')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Start live orders', includeHidden: true }))
    .not.toBeInTheDocument()
  await check.getByRole('button', { name: 'Test again' }).click()
  await expect.element(check.getByText('Unavailable')).not.toBeInTheDocument()
  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'Start live orders' }).click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Test store' }).getByText('Live orders are on'))
    .toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()

  await screen.getByRole('button', { name: 'Resume import' }).click()
  await expect.element(screen.getByText('Order import interrupted')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Stop live orders' })).toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()
  await screen.getByRole('button', { name: 'Resume import' }).click()
  await expect.element(screen.getByText('Import complete')).toBeVisible()
  await expect.element(screen.getByText('16 orders processed')).toBeVisible()
  await expect
    .element(screen.getByRole('dialog', { name: 'Test store' }).getByText('Live orders are on'))
    .toBeVisible()
  await expectAccessible()
})

test('pausing historical import keeps a live subscription and its event history', async () => {
  const nextPage = Promise.withResolvers<Response>()
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler({ ...store, orderSubscriptionState: 'active' }),
    getSiteConnectionsListStoreOrderEventsMockHandler({
      items: [
        {
          id: testId(56),
          kind: 'orderPaid',
          outcome: 'applied',
          receivedAt: '2026-12-17T10:00:00Z',
        },
      ],
      nextCursor: null,
    }),
    getSiteConnectionsGetOrderImportMockHandler({ started: true, complete: false, processed: 12 }),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsRunOrderImportUrl(':workspaceId', ':connectionId'),
      async () => nextPage.promise,
      { once: true },
    ),
  )

  const { screen } = await openStore()
  await expect
    .element(screen.getByRole('dialog', { name: 'Test store' }).getByText('Live orders are on'))
    .toBeVisible()
  await expect.element(screen.getByText('Accepted', { exact: true })).toBeVisible()
  await screen.getByRole('button', { name: 'Resume import' }).click()
  await screen.getByRole('button', { name: 'Pause import' }).click()
  nextPage.resolve(HttpResponse.json({ started: true, complete: false, processed: 12 }))

  await expect.element(screen.getByRole('button', { name: 'Resume import' })).toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()
  await expect
    .element(screen.getByRole('dialog', { name: 'Test store' }).getByText('Live orders are on'))
    .toBeVisible()
  await expect.element(screen.getByText('Accepted', { exact: true })).toBeVisible()
})

test('reviews all affected store and sending uses before pausing the account', async () => {
  let record: ConnectionResource = { ...store, orderSubscriptionState: 'active' }
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    http.get<{ workspaceId: string }>(getSiteConnectionsListUrl(':workspaceId'), () =>
      HttpResponse.json([record]),
    ),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      () => HttpResponse.json(record),
    ),
    getSiteConnectionsListStoreOrderEventsMockHandler({ items: [], nextCursor: null }),
    getSiteConnectionsGetOrderImportMockHandler({ started: false, complete: false, processed: 0 }),
    getSiteConnectionsDependenciesMockHandler({
      orderSubscription: true,
      deleteBlockedBy: 'orderSubscription',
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
  await expect.element(screen.getByText('No verified order events yet.')).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  const impact = screen.getByRole('dialog', { name: 'Pause all uses' })
  await expect.element(impact.getByText('Order and customer imports')).toBeVisible()
  await expect.element(impact.getByText('Live order delivery')).toBeVisible()
  await expect.element(impact.getByText('Primary sender')).toBeVisible()
  await expect.element(impact.getByText('Secondary sender')).toBeVisible()
  await expectAccessible()
  await impact.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(screen.getByRole('button', { name: 'Stop live orders' })).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  await impact.getByRole('button', { name: 'Pause all uses' }).click()
  await expect.element(screen.getByText('No verified order events yet.')).toBeVisible()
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
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetOrderImportMockHandler({ started: false, complete: false, processed: 0 }),
    getSiteConnectionsListStoreOrderEventsMockHandler({ items: [], nextCursor: null }),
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
  await expect.element(screen.getByText('No verified order events yet.')).toBeVisible()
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
    getSiteConnectionsGetOrderImportMockHandler({ started: false, complete: false, processed: 0 }),
    getSiteConnectionsListStoreOrderEventsMockHandler({ items: [], nextCursor: null }),
  )

  const { screen } = await openStore(example.providerId)
  await expect
    .element(screen.getByText(/For Example Shop order callbacks, Sphericon verifies/))
    .toBeVisible()
  await expect
    .element(
      screen.getByText(
        'Import paid orders available to this connection without triggering Automations.',
      ),
    )
    .toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Start live orders' })).toBeVisible()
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
  await screen.getByRole('button', { name: 'Add connection' }).click()
  const add = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(add.getByRole('textbox', { name: 'store' })).toBeVisible()
  await expect.element(add.getByText('Enter your account slug.')).toBeVisible()
  await expect.element(add.getByRole('button', { name: 'Continue to authorization' })).toBeVisible()
})

test('a store whose setup is not OAuth offers no revoke and no callback verification copy', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      { ...SHOPIFY_SETUP_PROVIDER, capabilities: ['commerceSync'], setup: 'accountSchema' },
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetOrderImportMockHandler({ started: false, complete: false, processed: 0 }),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Data sync' })).toBeVisible()
  await expect
    .element(screen.getByText(/order callbacks, Sphericon verifies/))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Start live orders' }))
    .not.toBeInTheDocument()
  await screen
    .getByRole('dialog', { name: 'Test store' })
    .getByRole('button', { name: 'More actions' })
    .click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Revoke authorization' }))
    .not.toBeInTheDocument()
})

test('a Member who manages Connections discards a failed delivery and acknowledges a Conflict', async () => {
  const settled: string[] = []
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler({ ...store, orderSubscriptionState: 'active' }),
    getSiteConnectionsGetOrderImportMockHandler({ started: true, complete: true, processed: 12 }),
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
        {
          id: testId(55),
          kind: 'order.paid',
          outcome: 'conflict',
          receivedAt: '2026-12-17T09:00:00Z',
          acknowledgedAt: '2026-12-17T09:30:00Z',
        },
      ],
      nextCursor: null,
    }),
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
  // A discard asks first: cancelling keeps the delivery, confirming drops it.
  const failed = screen.getByRole('row', { name: /Processing retries exhausted/ })
  await failed.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Discard' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()
  await screen.getByRole('button', { name: 'Acknowledge' }).click()
  await expect.poll(() => settled).toEqual([`acknowledge ${testId(56)}`])
  await failed.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Discard' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Discard' }).click()
  await expect.poll(() => settled).toEqual([`acknowledge ${testId(56)}`, `discard ${testId(57)}`])
})

test('a Member without the right to manage Connections sees no delivery to settle', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetOrderImportMockHandler({ started: false, complete: false, processed: 0 }),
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
      nextCursor: null,
    }),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('Processing retries exhausted')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Acknowledge' })).not.toBeInTheDocument()
})
