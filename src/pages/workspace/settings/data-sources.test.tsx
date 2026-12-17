import { expect, test } from 'vitest'

import {
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteLiveEventsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { DataSourcesPage } from './data-sources.tsx'

test('a new Workspace can find Website before its first event', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsList({ body: [] }),
  )
  const { screen } = await renderWithRouter(
    <DataSourcesPage />,
    routeMount(dataSourcesRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Data sources' })).toBeVisible()
  await expect
    .element(screen.getByText('No accepted website events in the last 24 hours'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Website' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/website')
  await expectAccessible()
})

test('groups the available ways to add a data source', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'segment',
          displayName: 'Segment',
          categories: ['eventSources'],
          capabilities: ['eventSource'],
          logoHash: '',
          description: '',
          documentationUrl: '',
          accountSchema: '',
          smsSendSchema: '',
          maturity: '',
          setup: '',
        },
        {
          providerId: 'shopify',
          displayName: 'Shopify',
          categories: ['commerce'],
          capabilities: ['commerceSync', 'businessEvents'],
          logoHash: '',
          description: '',
          documentationUrl: '',
          accountSchema: '',
          smsSendSchema: '',
          maturity: '',
          setup: '',
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(
    <DataSourcesPage />,
    routeMount(dataSourcesRoute, { workspaceId: '101' }),
  )

  await screen.getByRole('button', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await expect.element(catalog.getByRole('heading', { name: 'Websites and apps' })).toBeVisible()
  await expect
    .element(catalog.getByRole('heading', { name: 'Customer data platforms' }))
    .toBeVisible()
  await expect.element(catalog.getByRole('heading', { name: 'Ecommerce' })).toBeVisible()
  await expect.element(catalog.getByRole('heading', { name: 'Custom sources' })).toBeVisible()
  await expect.element(catalog.getByRole('link', { name: 'Segment' })).toBeVisible()
  await expect
    .element(catalog.getByRole('link', { name: 'Shopify' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/connect-store/shopify')
  await expect.element(catalog.getByRole('link', { name: 'HTTP API' })).toBeVisible()
  await expectAccessible()
})
