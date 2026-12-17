import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteConnectionsDependencies,
  handleSiteConnectionsGet,
  handleSiteConnectionsSetPause,
  handleSiteConnectionsGetOrderImport,
  handleSiteConnectionsListStoreOrderEvents,
  handleSiteConnectionsRunOrderImport,
  handleSiteConnectionsSetOrderSubscription,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { ConnectionResource, OrderImportProgress } from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { StoreSourcePage } from './store-source.tsx'

const store: ConnectionResource = {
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
}

test('starts live order delivery independently and resumes a failed historical import', async () => {
  let record = store
  let progress: OrderImportProgress = { started: true, complete: false, processed: 12 }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['integrations:manage'] })] }),
    handleSiteConnectionsGet(() => HttpResponse.json(record)),
    handleSiteConnectionsSetOrderSubscription(async ({ request }) => {
      expect(await request.json()).toEqual({ active: true })
      record = { ...store, orderSubscriptionState: 'active' }
      return HttpResponse.json(record)
    }),
    handleSiteConnectionsListStoreOrderEvents({ body: { items: [] } }),
    handleSiteConnectionsGetOrderImport(() => HttpResponse.json(progress)),
    handleSiteConnectionsRunOrderImport(
      () => HttpResponse.json({ detail: 'The store could not provide orders' }, { status: 503 }),
      { once: true },
    ),
    handleSiteConnectionsRunOrderImport(() => {
      progress = { started: true, complete: true, processed: 16 }
      return HttpResponse.json(progress)
    }),
  )

  const { screen } = await renderWithRouter(
    <StoreSourcePage />,
    routeMount(Route, { workspaceId: '101', connectionId: store.id }),
  )
  await expect.element(screen.getByRole('heading', { name: 'Test store' })).toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()
  await screen.getByRole('button', { name: 'Start live orders' }).click()
  await expect.element(screen.getByText('Live orders are on')).toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()

  await screen.getByRole('button', { name: 'Resume import' }).click()
  await expect.element(screen.getByText('Order import interrupted')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Stop live orders' })).toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()
  await screen.getByRole('button', { name: 'Resume import' }).click()
  await expect.element(screen.getByText('Import complete')).toBeVisible()
  await expect.element(screen.getByText('16 orders processed')).toBeVisible()
  await expect.element(screen.getByText('Live orders are on')).toBeVisible()
  await expectAccessible()
})

test('pausing historical import keeps a live subscription and its event history', async () => {
  const nextPage = Promise.withResolvers<Response>()
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['integrations:manage'] })] }),
    handleSiteConnectionsGet({ body: { ...store, orderSubscriptionState: 'active' } }),
    handleSiteConnectionsListStoreOrderEvents({
      body: {
        items: [
          {
            id: testId(56),
            kind: 'orderPaid',
            outcome: 'applied',
            receivedAt: '2026-12-17T10:00:00Z',
          },
        ],
      },
    }),
    handleSiteConnectionsGetOrderImport({
      body: { started: true, complete: false, processed: 12 },
    }),
    handleSiteConnectionsRunOrderImport(async () => nextPage.promise, { once: true }),
  )

  const { screen } = await renderWithRouter(
    <StoreSourcePage />,
    routeMount(Route, { workspaceId: '101', connectionId: store.id }),
  )
  await expect.element(screen.getByText('Live orders are on')).toBeVisible()
  await expect.element(screen.getByText('Accepted', { exact: true })).toBeVisible()
  await screen.getByRole('button', { name: 'Resume import' }).click()
  await screen.getByRole('button', { name: 'Pause import' }).click()
  nextPage.resolve(HttpResponse.json({ started: true, complete: false, processed: 12 }))

  await expect.element(screen.getByRole('button', { name: 'Resume import' })).toBeVisible()
  await expect.element(screen.getByText('12 orders processed')).toBeVisible()
  await expect.element(screen.getByText('Live orders are on')).toBeVisible()
  await expect.element(screen.getByText('Accepted', { exact: true })).toBeVisible()
})

test('reviews all affected store and sending uses before pausing the account', async () => {
  let record: ConnectionResource = { ...store, orderSubscriptionState: 'active' }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['integrations:manage'] })] }),
    handleSiteConnectionsGet(() => HttpResponse.json(record)),
    handleSiteConnectionsListStoreOrderEvents({ body: { items: [] } }),
    handleSiteConnectionsGetOrderImport({
      body: { started: false, complete: false, processed: 0 },
    }),
    handleSiteConnectionsDependencies({
      body: {
        orderSubscription: true,
        senders: [
          { id: testId(58), name: 'Primary sender' },
          { id: testId(59), name: 'Secondary sender' },
        ],
      },
    }),
    handleSiteConnectionsSetPause(async ({ request }) => {
      expect(await request.json()).toEqual({ paused: true })
      record = { ...record, paused: true }
      return HttpResponse.json(record)
    }),
  )

  const { screen } = await renderWithRouter(
    <StoreSourcePage />,
    routeMount(Route, { workspaceId: '101', connectionId: store.id }),
  )
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  const impact = screen.getByRole('dialog', { name: 'Pause all uses' })
  await expect.element(impact.getByText('Order and customer imports')).toBeVisible()
  await expect.element(impact.getByText('Live order delivery')).toBeVisible()
  await expect.element(impact.getByText('Primary sender')).toBeVisible()
  await expect.element(impact.getByText('Secondary sender')).toBeVisible()
  await expectAccessible()
  await impact.getByRole('button', { name: 'Pause all uses' }).click()
  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Resume uses' })).toBeVisible()
})
