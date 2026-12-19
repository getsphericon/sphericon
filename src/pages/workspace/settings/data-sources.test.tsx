import { HttpResponse } from 'msw'
import { beforeEach, expect, onTestFinished, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteAttentionGet,
  handleSiteConnectionsCatalog,
  handleSiteEventSourcesReissueKey,
  handleSiteEventSourcesList,
  handleSiteEventSourcesRevokeKey,
  handleSiteConnectionsList,
  handleSiteDataSourcesList,
  handleSiteLiveEventsList,
  handleSitePersonalTokensList,
  handleSiteTokensList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  SiteDataSourceSummary,
  SiteEventSourceResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as guideRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/guides/$providerId.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/http-api.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  attentionItem,
  page,
  SHOPIFY_SETUP_PROVIDER,
  testId,
  workspace,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { docsLink } from '../../../utils/docs.ts'
import { ApiKeysPage } from './api-keys.tsx'
import { DataSourcesPage } from './data-sources.tsx'
import { HttpApiSourcePage } from './http-api-source.tsx'
import { PlatformSourcePage } from './platform-source.tsx'
import { WebsiteSourcePage } from './website-source.tsx'
import { WorkflowGuidePage } from './workflow-guide.tsx'

const segment: SiteProviderCatalogEntry = {
  providerId: 'segment',
  displayName: 'Segment',
  categories: ['eventSources'],
  capabilities: ['eventSource'],
  logoHash: '',
  description: '',
  documentationUrl: docsLink('integration-segment'),
  accountSchema: '',
  smsSendSchema: '',
  maturity: 'stable',
  setup: 'eventSource',
  eventSourceAvailable: true,
  eventSourcePaths: {
    delivery: '/sources/segment',
    testAuth: '/sources/segment/test-auth',
    testDelivery: '/sources/segment/test',
  },
}

const workflow: SiteProviderCatalogEntry = {
  providerId: 'workflow-guide',
  displayName: 'Workflow guide',
  categories: ['eventSources'],
  capabilities: [],
  accountSchema: '',
  smsSendSchema: '',
  logoHash: '',
  description: '',
  documentationUrl: '',
  setup: 'guideOnly',
  setupSections: [{ title: 'Forward an event', body: 'Send the JSON body from your workflow.' }],
}

beforeEach(() => {
  worker.use(handleSiteEventSourcesList({ body: [] }), handleSiteDataSourcesList({ body: [] }))
})

function summary(overrides: Partial<SiteDataSourceSummary> = {}): SiteDataSourceSummary {
  return {
    providerId: 'segment',
    connectionCount: 1,
    enabledCount: 1,
    attentionCount: 0,
    disabled: false,
    lastActivityAt: null,
    canViewLiveEvents: true,
    storeActivity: [],
    ...overrides,
  }
}

test('a new Workspace can find Web and Mobile setup before its first event', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({ body: [] }),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...routeMount(dataSourcesRoute, { workspaceId: '101' }),
    destinations: [{ route: websiteRoute, ui: <WebsiteSourcePage /> }],
  })

  await expect.element(screen.getByRole('heading', { name: 'Data sources' })).toBeVisible()
  const website = screen.getByRole('row', { name: /Website/ })
  await expect
    .element(website.getByRole('link', { name: 'Website and Mobile' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/website')
  await expectAccessible()
  await website.getByRole('button', { name: 'No recent events' }).click()
  await expect
    .element(screen.getByText('No accepted website events in the last 24 hours'))
    .toBeVisible()

  await screen.getByRole('button', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await expect.element(catalog.getByRole('link', { name: /^Browser SDK/ })).not.toBeInTheDocument()
  await catalog.getByRole('link', { name: /^Website and Mobile/ }).click()
  await expect.element(screen.getByRole('tab', { name: 'Web' })).toBeVisible()
  await expect.element(screen.getByRole('tab', { name: 'Mobile' })).toBeVisible()
})

test('groups the available ways to add a data source', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['event_sources:manage'] })] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteEventSourcesList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [segment, SHOPIFY_SETUP_PROVIDER, workflow],
    }),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...routeMount(dataSourcesRoute, { workspaceId: '101' }),
    destinations: [{ route: httpApiRoute, ui: <HttpApiSourcePage /> }],
  })

  await screen.getByRole('button', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await expect.element(catalog.getByRole('heading', { name: 'Websites and apps' })).toBeVisible()
  await expect
    .element(catalog.getByRole('heading', { name: 'Customer data platforms' }))
    .toBeVisible()
  await expect.element(catalog.getByRole('heading', { name: 'Ecommerce' })).toBeVisible()
  await expect.element(catalog.getByRole('heading', { name: 'Custom sources' })).toBeVisible()
  await expect.element(catalog.getByRole('heading', { name: 'Workflow tools' })).toBeVisible()
  await expect
    .element(catalog.getByRole('link', { name: /^Segment/ }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/platforms/segment')
  await expect
    .element(catalog.getByRole('link', { name: /^Shopify/ }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/connect-store/shopify')
  await expect
    .element(catalog.getByRole('link', { name: 'Workflow guide' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/guides/workflow-guide')
  await expectAccessible()

  await catalog.getByRole('link', { name: /^Backend/ }).click()
  await expect.element(screen.getByRole('heading', { name: 'Backend' })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Read the API guide' }))
    .toHaveAttribute('href', docsLink('guide-api'))
  await expect
    .element(screen.getByRole('link', { name: 'API access' }))
    .toHaveAttribute('href', '/workspaces/101/settings/api-keys')
  await expectAccessible()
})

test('a Member can open the one platform guide from the catalog without granting access', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: [] })] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({ body: [segment] }),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...routeMount(dataSourcesRoute, { workspaceId: '101' }),
    destinations: [{ route: platformRoute, ui: <PlatformSourcePage /> }],
  })

  await expect.element(screen.getByRole('link', { name: 'Website and Mobile' })).toBeVisible()
  await screen.getByRole('button', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await expect.element(catalog.getByRole('link', { name: /^Backend/ })).toBeVisible()
  await catalog.getByRole('link', { name: /^Segment/ }).click()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Add connection' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('a connected service with several Capabilities has one catalog link and one destination', async () => {
  worker.use(
    handleSiteDataSourcesList({ body: [summary()] }),
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['event_sources:manage'] })] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [{ ...segment, capabilities: ['eventSource', 'commerceSync', 'businessEvents'] }],
    }),
    handleSiteEventSourcesList({
      body: [
        {
          id: testId(7),
          platform: 'segment',
          inputId: testId(70),
          inputName: 'Website feed',
          enabled: true,
          archivedAt: null,
          keyExpiresAt: null,
          keyLastUsedAt: null,
          keyPrefix: 'abcdefghij12',
          keyIssuedAt: '2026-01-01T00:00:00Z',
          serverOnly: false,
          lastDeliveredAt: null,
          createdAt: '2026-01-01T00:00:00Z',
        },
      ],
    }),
  )
  const requests: Request[] = []
  const recordRequest = ({ request }: { request: Request }) => {
    requests.push(request)
  }
  worker.events.on('request:start', recordRequest)
  onTestFinished(() => {
    worker.events.removeListener('request:start', recordRequest)
  })
  const { screen, router } = await renderWithRouter(<DataSourcesPage />, {
    ...routeMount(dataSourcesRoute, { workspaceId: '101' }),
    destinations: [{ route: platformRoute, ui: <PlatformSourcePage /> }],
  })

  const destination = '/workspaces/101/settings/data-sources/platforms/segment'
  await expect
    .element(screen.getByRole('row', { name: /Segment/ }).getByRole('link', { name: 'Segment' }))
    .toHaveAttribute('href', destination)
  const addSource = screen.getByRole('button', { name: 'Add source' })
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await addSource.click()
  await expect
    .element(catalog.getByRole('link', { name: /^Segment/ }))
    .toHaveAttribute('href', destination)
  await expect.element(catalog.getByText('Connected', { exact: true })).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(catalog).not.toBeInTheDocument()
  await addSource.click()
  const tile = catalog.getByRole('link', { name: /^Segment/ })
  tile.element().focus()
  await userEvent.keyboard('{Enter}')

  await expect.element(screen.getByRole('heading', { name: 'Segment' })).toBeVisible()
  expect(router.state.location.pathname).toBe(destination)
  expect(router.state.location.search).toEqual({})
  const writes = requests.filter(
    ({ method, url }) => method !== 'GET' && new URL(url).pathname.startsWith('/site/'),
  )
  expect(writes).toEqual([])
})

test('a Member can follow instructions for an unfamiliar workflow and open API access', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ role: 'member', permissions: [] })] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsList({ body: [] }),
    handleSitePersonalTokensList({ body: [] }),
    handleSiteTokensList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [workflow],
    }),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...routeMount(dataSourcesRoute, { workspaceId: '101' }),
    destinations: [
      { route: guideRoute, ui: <WorkflowGuidePage /> },
      { route: apiKeysRoute, ui: <ApiKeysPage /> },
    ],
  })
  await screen.getByRole('button', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  const guide = catalog.getByRole('link', { name: 'Workflow guide' })
  await expect.element(guide).toBeVisible()
  await expect.element(catalog.getByText('Connected', { exact: true })).not.toBeInTheDocument()
  await guide.click()

  await expect.element(screen.getByRole('heading', { name: 'Workflow guide' })).toBeVisible()
  await expect.element(screen.getByText('Send the JSON body from your workflow.')).toBeVisible()
  const sample = screen.getByRole('region', { name: 'Sample request' })
  await expect.element(sample).toBeVisible()
  expect(sample.element().textContent).toContain(`POST ${window.location.origin}/api/events`)
  expect(sample.element().textContent).toContain('Authorization: Bearer WORKSPACE_API_TOKEN')
  expect(sample.element().textContent).toContain('"action": "setup.test"')
  await expect
    .element(screen.getByRole('button', { name: 'Add connection' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('table')).not.toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('link', { name: 'API access' }).click()
  await expect.element(screen.getByRole('heading', { name: 'API access' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Add API token' }))
    .not.toBeInTheDocument()
})

test('a quiet source keeps its delivery history and settings after reconnecting', async () => {
  let listed: SiteEventSourceResource = {
    id: testId(7),
    platform: 'segment',
    inputId: testId(70),
    inputName: 'Default',
    enabled: true,
    archivedAt: null,
    keyExpiresAt: null,
    keyLastUsedAt: null,
    keyPrefix: 'abcdefghij12',
    keyIssuedAt: '2026-01-01T00:00:00Z',
    serverOnly: true,
    lastDeliveredAt: '2026-01-02T00:00:00Z',
    createdAt: '2026-01-01T00:00:00Z',
  }
  const disabledSibling: SiteEventSourceResource = {
    ...listed,
    inputId: testId(71),
    inputName: 'Paused backend',
    enabled: false,
    lastDeliveredAt: '2026-01-03T00:00:00Z',
  }
  const quiet = {
    ...attentionItem({ kind: 'eventSourceQuiet', severity: 'degraded' }),
    subject: {
      type: 'eventSource' as const,
      id: listed.id,
      platform: listed.platform,
      inputId: listed.inputId,
      inputName: listed.inputName,
    },
  }
  let attention = [quiet]
  worker.use(
    handleSiteDataSourcesList({
      body: [
        summary({
          connectionCount: 3,
          enabledCount: 2,
          attentionCount: 1,
          lastActivityAt: '2026-01-03T00:00:00Z',
        }),
      ],
    }),
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['event_sources:manage'] })] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [segment, { ...segment, providerId: 'rudderstack', displayName: 'RudderStack' }],
    }),
    handleSiteEventSourcesList(() => HttpResponse.json([disabledSibling, listed])),
    handleSiteAttentionGet(() => HttpResponse.json({ items: attention })),
    handleSiteEventSourcesRevokeKey(() => {
      listed = { ...listed, keyPrefix: null, keyIssuedAt: null }
      attention = []
      return new HttpResponse(null, { status: 204 })
    }),
    handleSiteEventSourcesReissueKey(() => {
      listed = { ...listed, keyPrefix: 'klmnopqrst34', keyIssuedAt: '2026-01-03T00:00:00Z' }
      attention = [quiet]
      return HttpResponse.json(
        { key: 'omes_klmnopqrst34_reconnect', resource: listed },
        { status: 201 },
      )
    }),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...routeMount(dataSourcesRoute, { workspaceId: '101' }),
    destinations: [{ route: platformRoute, ui: <PlatformSourcePage /> }],
  })

  const row = screen.getByRole('row', { name: /Segment/ })
  await expect.element(row.getByText('2 of 3 enabled')).toBeVisible()
  await expect.element(row.getByText('1 needs attention')).toBeVisible()
  await row.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Live Events' }))
    .toHaveAttribute('href', '/workspaces/101/live-events?source=segment')
  await userEvent.keyboard('{Escape}')
  await expect.element(row.getByRole('time')).toHaveAttribute('datetime', '2026-01-03T00:00:00Z')
  await expect.element(screen.getByRole('columnheader', { name: 'Type' })).not.toBeInTheDocument()
  const sourceLink = screen.getByRole('link', { name: 'Segment' })
  await expect
    .element(sourceLink)
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/platforms/segment')
  await sourceLink.click()
  await expect.element(screen.getByRole('heading', { name: 'Segment', level: 1 })).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Data source', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: /webhook in Segment/ })).toBeVisible()
  await expect.element(screen.getByText('RudderStack', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Quiet', { exact: true })).toBeVisible()
  await screen.getByRole('button', { name: 'Default' }).click()
  const settings = screen.getByRole('dialog', { name: 'Default' })
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke access' }).click()
  await screen
    .getByRole('dialog', { name: 'Revoke access to this input?' })
    .getByRole('textbox', { name: /Type Default/ })
    .fill('Default')
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Revoke access to this input?' })
    .getByRole('button', { name: 'Revoke access' })
    .click()
  await expect.element(settings.getByText('Not connected', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Quiet', { exact: true })).not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Issue a Key' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_klmnopqrst34_reconnect')
  await expect.element(screen.getByText('Key starting omes_klmnopqrst34')).toBeVisible()
  await expect.element(settings.getByText(/^Last delivered /)).toBeVisible()
  await expect
    .element(screen.getByRole('switch', { name: /^Only server-side sources are connected/ }))
    .toBeChecked()
  await expectAccessible()
})

test('a read-only Member sees one disabled service for two stores without observed activity', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: [] })] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsCatalog({ body: [SHOPIFY_SETUP_PROVIDER] }),
    handleSiteDataSourcesList({
      body: [
        summary({
          providerId: 'shopify',
          canViewLiveEvents: false,
          connectionCount: 2,
          enabledCount: 0,
          disabled: true,
          storeActivity: [
            { connectionId: testId(45), lastActivityAt: null },
            { connectionId: testId(46), lastActivityAt: null },
          ],
        }),
      ],
    }),
  )
  const { screen } = await renderWithRouter(
    <DataSourcesPage />,
    routeMount(dataSourcesRoute, { workspaceId: '101' }),
  )
  const stores = screen.getByRole('row', { name: /Shopify/ })
  await expect.element(stores.getByText('2', { exact: true })).toBeVisible()
  await expect.element(stores.getByText('Disabled', { exact: true })).toBeVisible()
  await expect.element(stores.getByText('Waiting for activity')).toBeVisible()
  await expect
    .element(stores.getByRole('link', { name: 'Shopify' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/connect-store/shopify')
  await stores.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Open setup' })).toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Live Events' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('Refresh reads every query the rows are drawn from', async () => {
  let connected: SiteDataSourceSummary[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['event_sources:manage'] })] }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({ body: [segment] }),
    handleSiteAttentionGet({ body: { items: [] } }),
    handleSiteDataSourcesList(() => HttpResponse.json(connected)),
  )
  const { screen } = await renderWithRouter(
    <DataSourcesPage />,
    routeMount(dataSourcesRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('link', { name: 'Website and Mobile' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Segment' })).not.toBeInTheDocument()
  connected = [summary()]
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.element(screen.getByRole('link', { name: 'Segment' })).toBeVisible()
})
