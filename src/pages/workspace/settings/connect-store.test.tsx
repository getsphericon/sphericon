import { expect, test } from 'vitest'

import {
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { SiteProviderCatalogEntry } from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { SHOPIFY_SETUP_PROVIDER, testId, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { ConnectStorePage } from './connect-store.tsx'

const instructions = 'Choose the workspace at your commerce provider.'

const provider: SiteProviderCatalogEntry = {
  ...SHOPIFY_SETUP_PROVIDER,
  providerId: 'fixture-commerce',
  displayName: 'Fixture Commerce',
  documentationUrl: 'https://example.com/commerce',
  setupInstructions: instructions,
  accountSchema: JSON.stringify({
    type: 'object',
    required: ['tenant'],
    properties: {
      tenant: {
        type: 'string',
        title: 'Tenant identifier',
        description: 'Copy the identifier from your account profile.',
      },
    },
  }),
  canAuthorizeAccount: true,
}

async function renderStore() {
  return renderWithRouter(
    <ConnectStorePage />,
    routeMount(Route, { workspaceId: '101', providerId: provider.providerId }),
  )
}

test('draws OAuth setup for a discovered Provider using its account schema', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['integrations:manage'] })] }),
    handleSiteConnectionsCatalog({ body: [provider] }),
    handleSiteConnectionsList({ body: [] }),
  )
  const { screen } = await renderStore()
  await expect.element(screen.getByRole('heading', { name: 'Fixture Commerce' })).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Tenant identifier' })).toBeVisible()
  await expect
    .element(screen.getByText('Copy the identifier from your account profile.'))
    .toBeVisible()
  await expect.element(screen.getByText(instructions)).toBeVisible()
  await expectAccessible()
})

test.each([
  ['unsupportedProvider', /this provider cannot be set up from the console/i],
  ['executorUnavailable', 'Store authorization is unavailable.'],
] as const)('shows the guide and saved account through %s', async (setup, message) => {
  const { canAuthorizeAccount: _canAuthorize, ...catalog } = provider
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['integrations:manage'] })] }),
    handleSiteConnectionsCatalog({ body: [{ ...catalog, setup }] }),
    handleSiteConnectionsList({
      body: [
        {
          id: testId(8),
          providerId: provider.providerId,
          settingsVersion: 1,
          name: 'Saved store',
          paused: false,
          managed: false,
          canChangeAuthorization: true,
          canSetPause: true,
          canDelete: true,
          orderSubscriptionState: 'inactive',
        },
      ],
    }),
  )
  const { screen } = await renderStore()
  await expect.element(screen.getByRole('link', { name: 'Saved store' })).toBeVisible()
  await expect.element(screen.getByText(message)).toBeVisible()
  await expect.element(screen.getByText(instructions)).toBeVisible()
  await expectAccessible()
  await expect
    .element(screen.getByRole('textbox', { name: 'Tenant identifier' }))
    .not.toBeInTheDocument()
})
