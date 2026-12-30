import { beforeEach, expect, test } from 'vitest'

import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms.tsx'
import { Route as newRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { SHOPIFY_SETUP_PROVIDER, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { connection, refusedStanding } from '../../../test/sendingProviders.ts'
import { worker } from '../../../test/worker.ts'
import { AdPlatformCatalogModal, AdPlatformsPage } from './ad-platforms.tsx'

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

  await expect
    .element(screen.getByRole('link', { name: 'Brand account' }))
    .toHaveAttribute(
      'href',
      '/workspaces/101/settings/integrations/fixture-ad-platform/connections/1',
    )
  await expect
    .element(screen.getByRole('link', { name: 'Shop and ads' }))
    .toHaveAttribute('href', '/workspaces/101/settings/integrations/fixture-both/connections/3')
  await expect.element(screen.getByRole('link', { name: 'Back office' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a chosen platform opens the dialog of a new Connection over its page', async () => {
  worker.use(getSiteConnectionsCatalogMockHandler([platform, store]))
  const { screen } = await renderWithRouter(
    <AdPlatformCatalogModal />,
    routeMount(newRoute, { workspaceId: '101' }),
  )

  const dialog = screen.getByRole('dialog', { name: 'Add ad platform' })
  await expect
    .element(dialog.getByRole('link', { name: /^Example Ad Platform/ }))
    .toHaveAttribute(
      'href',
      '/workspaces/101/settings/integrations/fixture-ad-platform/connections/new',
    )
})

test('a held Connection to an Ad platform names why in the list', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([platform]),
    getSiteConnectionsListMockHandler([
      connection(1, platform.providerId, {
        name: 'Brand account',
        status: 'provider_refused',
        standing: refusedStanding,
      }),
    ]),
  )
  const { screen } = await renderWithRouter(
    <AdPlatformsPage />,
    routeMount(listRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByText('Access refused')).toBeVisible()
})
