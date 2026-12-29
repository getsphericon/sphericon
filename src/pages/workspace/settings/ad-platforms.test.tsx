import { http, HttpResponse } from 'msw'
import { beforeEach, expect, onTestFinished, test } from 'vitest'

import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsDependenciesMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteConnectionsCreateOAuthAttemptUrl } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms.tsx'
import { Route as newConnectionRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms/new_.$providerId.tsx'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms_/$connectionId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { SHOPIFY_SETUP_PROVIDER, testId, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { connection, refusedStanding } from '../../../test/sendingProviders.ts'
import { worker } from '../../../test/worker.ts'
import { clearStoreOAuth, readStoreOAuth } from '../../../utils/storeOAuth.ts'
import { AdPlatformConnectionPage } from './ad-platform-connection.tsx'
import { AdPlatformsPage, NewAdPlatformConnectionModal } from './ad-platforms.tsx'

const { dataSource: _dataSource, ...base } = SHOPIFY_SETUP_PROVIDER

const platform: SiteProviderCatalogEntry = {
  ...base,
  providerId: 'fixture-ad-platform',
  displayName: 'Example Ad Platform',
  adAudiences: { minimumMembers: 100 },
  accountSchema: JSON.stringify({
    type: 'object',
    required: ['account'],
    properties: { account: { type: 'string', title: 'Advertiser account' } },
  }),
  canAuthorizeAccount: true,
}

const store: SiteProviderCatalogEntry = { ...SHOPIFY_SETUP_PROVIDER, providerId: 'fixture-store' }

beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
  )
})

test('lists the Connections to Ad platforms, a Provider that is a Data source too included', async () => {
  const both = { ...store, providerId: 'fixture-both', adAudiences: { minimumMembers: 1 } }
  worker.use(
    getSiteConnectionsCatalogMockHandler([platform, store, both]),
    getSiteConnectionsListMockHandler([
      connection(1, platform.providerId, { name: 'Brand account' }),
      connection(2, store.providerId, { name: 'Back office' }),
      connection(3, both.providerId, { name: 'Shop and ads' }),
    ]),
  )
  const { screen } = await renderWithRouter(
    <AdPlatformsPage />,
    routeMount(listRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('link', { name: 'Brand account' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Shop and ads' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Back office' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('an authorization started for an Ad platform is remembered as one of this page', async () => {
  onTestFinished(() => clearStoreOAuth('101'))
  // A scheme nothing answers: following it leaves the page where it is.
  const authorizationUrl = 'fixture-ad-platform:authorize?state=101.attempt'
  worker.use(
    getSiteConnectionsCatalogMockHandler([platform]),
    http.post(getSiteConnectionsCreateOAuthAttemptUrl('101'), () =>
      HttpResponse.json({ authorizationUrl }, { status: 201 }),
    ),
  )
  const { screen } = await renderWithRouter(
    <NewAdPlatformConnectionModal />,
    routeMount(newConnectionRoute, { workspaceId: '101', providerId: platform.providerId }),
  )
  const dialog = screen.getByRole('dialog', { name: 'Add ad platform' })
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Brand account')
  await dialog.getByRole('textbox', { name: 'Advertiser account' }).fill('example-advertiser')
  await dialog.getByRole('button', { name: 'Continue to authorization' }).click()

  await expect
    .poll(() => readStoreOAuth('101'))
    .toMatchObject({ page: 'adPlatforms', providerId: platform.providerId })
})

test('a platform the operator has not set up says so instead of a form', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      { ...platform, setup: 'oauthNotConfigured', canAuthorizeAccount: false },
    ]),
  )
  const { screen } = await renderWithRouter(
    <NewAdPlatformConnectionModal />,
    routeMount(newConnectionRoute, { workspaceId: '101', providerId: platform.providerId }),
  )

  const dialog = screen.getByRole('dialog', { name: 'Add ad platform' })
  await expect
    .element(dialog.getByText(/Ask your instance operator to configure OAuth/))
    .toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
})

test('a paused Connection says that people who left stay in the lists', async () => {
  const paused = connection(1, platform.providerId, {
    name: 'Brand account',
    paused: true,
    status: 'paused',
  })
  worker.use(
    getSiteConnectionsCatalogMockHandler([platform]),
    getSiteConnectionsGetMockHandler(paused),
  )
  const { screen } = await renderWithRouter(
    <AdPlatformConnectionPage />,
    routeMount(connectionRoute, { workspaceId: '101', connectionId: testId(1) }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Brand account' })).toBeVisible()
  await expect.element(screen.getByText(/stay in the lists at the platform/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).toBeVisible()
  await expectAccessible()
})

test('revoking says what ends, in words true of an ad platform', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([platform]),
    getSiteConnectionsGetMockHandler(
      connection(1, platform.providerId, { name: 'Brand account', canChangeAuthorization: true }),
    ),
    getSiteConnectionsDependenciesMockHandler({
      senders: [],
      topicSubscriptions: false,
      adAudiences: false,
      discardedDeliveries: 0,
      deleteBlockedBy: null,
    }),
  )
  const { screen } = await renderWithRouter(
    <AdPlatformConnectionPage />,
    routeMount(connectionRoute, { workspaceId: '101', connectionId: testId(1) }),
  )

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke authorization' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Revoke authorization' })
  await expect.element(dialog.getByText('Nothing uses this connection')).toBeVisible()
  await expect
    .element(dialog.getByText(/stops using this account until you authorize it again/))
    .toBeVisible()
})

test('a held Connection to an Ad platform names why in the list and on its page', async () => {
  const held = connection(1, platform.providerId, {
    name: 'Brand account',
    status: 'provider_refused',
    standing: refusedStanding,
  })
  worker.use(
    getSiteConnectionsCatalogMockHandler([platform]),
    getSiteConnectionsListMockHandler([held]),
    getSiteConnectionsGetMockHandler(held),
  )
  const list = await renderWithRouter(
    <AdPlatformsPage />,
    routeMount(listRoute, { workspaceId: '101' }),
  )
  await expect.element(list.screen.getByText('Access refused')).toBeVisible()
  await list.screen.unmount()

  const { screen } = await renderWithRouter(
    <AdPlatformConnectionPage />,
    routeMount(connectionRoute, { workspaceId: '101', connectionId: testId(1) }),
  )
  await expect.element(screen.getByText('Access refused')).toBeVisible()
  await expect
    .element(screen.getByRole('alert').filter({ hasText: 'Credentials refused' }))
    .toBeVisible()
})
