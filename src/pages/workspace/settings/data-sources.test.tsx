import { http, HttpResponse } from 'msw'
import { beforeEach, expect, onTestFinished, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { getSiteLiveEventsListMockHandler } from '../../../generated/site-orval/live-events/live-events.msw.ts'
import type {
  SiteDataSourceSummary,
  SiteEventSourceResource,
  SiteProviderCatalogEntry,
  SiteCreateEventSourceInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAttentionGetMockHandler } from '../../../generated/site-orval/site-attention/site-attention.msw.ts'
import { getSiteAttentionGetUrl } from '../../../generated/site-orval/site-attention/site-attention.ts'
import {
  getSiteConnectionsListMockHandler,
  getSiteConnectionsCatalogMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteDataSourcesListUrl } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import {
  getSiteEventSourcesListUrl,
  getSiteEventSourcesAddInputUrl,
  getSiteEventSourcesDisableUrl,
  getSiteEventSourcesRevokeKeysUrl,
  getSiteEventSourcesCreateKeyUrl,
} from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { getSitePersonalTokensListMockHandler } from '../../../generated/site-orval/site-personal-tokens/site-personal-tokens.msw.ts'
import { getSiteTokensListMockHandler } from '../../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as newSourceRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/new.tsx'
import { Route as backendRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/backend.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/http-api.tsx'
import { Route as mobileRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/mobile.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as platformInputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/$inputId.tsx'
import { Route as newInputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/new.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  FORWARDED_DATA_SOURCE,
  attentionItem,
  page,
  SHOPIFY_DATA_SOURCE,
  SHOPIFY_SETUP_PROVIDER,
  testId,
  workspace,
  siteProvider,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { docsLink } from '../../../utils/docs.ts'
import { ApiKeysPage } from './api-keys.tsx'
import { BackendSourcePage } from './backend-source.tsx'
import { DataSourcesPage } from './data-sources.tsx'
import { DataSourceCatalogModal } from './DataSourceCatalog.tsx'
import { HttpApiSourcePage } from './http-api-source.tsx'
import { MobileSourcePage } from './mobile-source.tsx'
import { NewPlatformInputModal } from './NewPlatformInputModal.tsx'
import { PlatformInputModal, PlatformSourcePage } from './platform-source.tsx'
import { WebsiteSourcePage } from './website-source.tsx'

const CATALOG = { route: newSourceRoute, ui: <DataSourceCatalogModal /> }
const DATA_SOURCES = {
  ...routeMount(dataSourcesRoute, { workspaceId: '101' }),
  destinations: [CATALOG],
}

const segment: SiteProviderCatalogEntry = siteProvider({
  providerId: 'segment',
  displayName: 'Segment',
  categories: [],
  dataSource: FORWARDED_DATA_SOURCE,
  logoHash: '',
  description: '',
  documentationUrl: 'https://getsphericon.com/docs/integrations/segment',
  accountSchema: '',
  maturity: 'stable',
  setup: 'eventSource',
  eventSourceSetup: 'eventSource',
  eventSourceUrls: {
    delivery: 'https://ingest.sphericon.test/sources/segment',
    testAuth: 'https://ingest.sphericon.test/sources/segment/test-auth',
    testDelivery: 'https://ingest.sphericon.test/sources/segment/test',
  },
})

const workflow: SiteProviderCatalogEntry = siteProvider({
  providerId: 'workflow-guide',
  displayName: 'Workflow guide',
  categories: [],
  dataSource: { subscriptionTopics: [], importStreams: [] },
  accountSchema: '',
  logoHash: '',
  description: '',
  documentationUrl: '',
  setup: 'guideOnly',
  setupSections: [
    {
      title: 'Forward an event',
      body: 'Send the JSON body from your workflow. <button>Injected button</button>',
    },
  ],
})

beforeEach(() => {
  worker.use(getSiteEventSourcesListMockHandler([]), getSiteDataSourcesListMockHandler([]))
})

function eventSource(overrides: Partial<SiteEventSourceResource> = {}): SiteEventSourceResource {
  return {
    id: testId(7),
    platform: 'segment',
    inputId: testId(70),
    inputName: 'Default',
    state: 'active',
    keyExpiresAt: null,
    keyLastUsedAt: null,
    keyPrefix: 'abcdefghij12',
    keyIssuedAt: '2026-01-01T00:00:00Z',
    serverOnly: false,
    lastDeliveredAt: null,
    createdAt: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

function summary(overrides: Partial<SiteDataSourceSummary> = {}): SiteDataSourceSummary {
  return {
    providerId: 'segment',
    connectionCount: 1,
    enabledCount: 1,
    attentionCount: 0,
    disabled: false,
    lastActivityAt: null,
    canViewLiveEvents: true,
    connectionActivity: [],
    ...overrides,
  }
}

test('a new Workspace can find Website and Mobile app setup before its first event', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([]),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...DATA_SOURCES,
    destinations: [
      CATALOG,
      { route: websiteRoute, ui: <WebsiteSourcePage /> },
      { route: mobileRoute, ui: <MobileSourcePage /> },
    ],
  })

  await expect.element(screen.getByRole('heading', { name: 'Data sources' })).toBeVisible()
  const website = screen.getByRole('row', { name: /Website/ })
  await expect
    .element(website.getByRole('link', { name: 'Website' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/website')
  await expectAccessible()
  await website.getByRole('button', { name: 'No recent events' }).click()
  await expect
    .element(screen.getByText('No accepted website events in the last 24 hours'))
    .toBeVisible()

  // The row has no activity of its own: events of an app and of a browser share one endpoint.
  const mobile = screen.getByRole('row', { name: /Mobile app/ })
  await expect
    .element(mobile.getByRole('link', { name: 'Mobile app' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/mobile')
  await expect.element(mobile.getByText('-').first()).toBeVisible()
  await expect.element(mobile.getByText('No recent events')).not.toBeInTheDocument()
  await expect.element(mobile.getByText('Receiving events')).not.toBeInTheDocument()

  await screen.getByRole('link', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await expect.element(catalog.getByText('Requires permission to import Contacts')).toBeVisible()
  await expect.element(catalog.getByRole('link', { name: /^CSV import/ })).toBeDisabled()
  await catalog.getByRole('link', { name: /^Website/ }).click()
  await expect.element(screen.getByRole('heading', { name: 'Website', level: 1 })).toBeVisible()
  await expect.element(screen.getByRole('tab')).not.toBeInTheDocument()
})

test('the address of the catalog opens it over the list, and closing returns to the list', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsCatalogMockHandler([]),
  )
  const { screen, router } = await renderWithRouter(<DataSourcesPage />, {
    ...DATA_SOURCES,
    initialPath: '/workspaces/101/settings/data-sources/new',
  })
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await expect.element(catalog.getByRole('link', { name: /^Website/ })).toBeVisible()
  await expect.element(screen.getByRole('table')).toBeInTheDocument()
  await expectAccessible()

  await catalog.getByRole('button', { name: 'Close' }).click()

  await expect.element(catalog).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe('/workspaces/101/settings/data-sources')
  await expect
    .element(screen.getByRole('link', { name: 'Add source' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/new')
})

test('an empty external catalog still opens the built-in workflows', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:import'] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsCatalogMockHandler([]),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, DATA_SOURCES)

  await screen.getByRole('link', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await expect.element(catalog.getByRole('link', { name: /^Website/ })).toBeVisible()
  await expect.element(catalog.getByRole('link', { name: /^HTTP API/ })).toBeVisible()
  await expect
    .element(catalog.getByRole('link', { name: /^On-site forms/ }))
    .toHaveAttribute('href', '/workspaces/101/onsite-forms')
  await expect
    .element(catalog.getByRole('link', { name: /^CSV import/ }))
    .toHaveAttribute('href', '/workspaces/101/contacts/imports/new')
  await expectAccessible()
})

test('groups the available ways to add a data source', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['event_sources:manage'] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([segment, SHOPIFY_SETUP_PROVIDER, workflow]),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...DATA_SOURCES,
    destinations: [
      CATALOG,
      { route: backendRoute, ui: <BackendSourcePage /> },
      { route: httpApiRoute, ui: <HttpApiSourcePage /> },
    ],
  })

  await screen.getByRole('link', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await expect.element(catalog.getByRole('heading', { name: 'Websites and apps' })).toBeVisible()
  await expect.element(catalog.getByRole('link', { name: /^Website/ })).toBeVisible()
  await expect.element(catalog.getByRole('link', { name: /^Mobile app/ })).toBeVisible()
  await expect.element(catalog.getByRole('heading', { name: 'External services' })).toBeVisible()
  await expect.element(catalog.getByRole('heading', { name: 'Ecommerce' })).not.toBeInTheDocument()
  await expect.element(catalog.getByRole('heading', { name: 'Custom sources' })).toBeVisible()
  await expect.element(catalog.getByRole('heading', { name: 'Workflow tools' })).toBeVisible()
  await expect
    .element(catalog.getByRole('link', { name: /^Segment/ }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/platforms/segment')
  await expect
    .element(catalog.getByRole('link', { name: /^Shopify/ }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/platforms/shopify')
  await expect
    .element(catalog.getByRole('link', { name: 'Workflow guide' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/platforms/workflow-guide')
  await expectAccessible()

  await catalog.getByRole('link', { name: /^Backend/ }).click()
  await expect.element(screen.getByRole('heading', { name: 'Backend', level: 1 })).toBeVisible()
  await expect.element(screen.getByRole('tab', { name: 'Node' })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'API access' }))
    .toHaveAttribute('href', '/workspaces/101/settings/api-keys')
})

test('the HTTP API tile opens the curl sample without a list of SDKs', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([]),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...DATA_SOURCES,
    destinations: [CATALOG, { route: httpApiRoute, ui: <HttpApiSourcePage /> }],
  })

  await screen.getByRole('link', { name: 'Add source' }).click()
  await screen
    .getByRole('dialog', { name: 'Add source' })
    .getByRole('link', { name: /^HTTP API/ })
    .click()
  await expect.element(screen.getByRole('heading', { name: 'HTTP API', level: 1 })).toBeVisible()
  await expect
    .element(screen.getByRole('heading', { name: 'Send events from an external workflow' }))
    .toBeVisible()
  await expect.element(screen.getByRole('tab')).not.toBeInTheDocument()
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
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([segment]),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...DATA_SOURCES,
    destinations: [CATALOG, { route: platformRoute, ui: <PlatformSourcePage /> }],
  })

  await expect.element(screen.getByRole('link', { name: 'Website' })).toBeVisible()
  await screen.getByRole('link', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  await expect.element(catalog.getByRole('link', { name: /^Backend/ })).toBeVisible()
  await catalog.getByRole('link', { name: /^Segment/ }).click()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add connection' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a source with forwarded events and account operations shows both setup sections', async () => {
  worker.use(
    getSiteDataSourcesListMockHandler([summary()]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['event_sources:manage'] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...segment,
        dataSource: {
          ...SHOPIFY_DATA_SOURCE,
          receiveEvents: FORWARDED_DATA_SOURCE.receiveEvents,
        },
        setupKind: 'oauth',
      },
    ]),
    getSiteEventSourcesListMockHandler([eventSource({ inputName: 'Website feed' })]),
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
    ...DATA_SOURCES,
    destinations: [CATALOG, { route: platformRoute, ui: <PlatformSourcePage /> }],
  })

  const destination = '/workspaces/101/settings/data-sources/platforms/segment'
  await expect
    .element(screen.getByRole('row', { name: /Segment/ }).getByRole('link', { name: 'Segment' }))
    .toHaveAttribute('href', destination)
  const addSource = screen.getByRole('link', { name: 'Add source' })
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
  await expect.element(screen.getByRole('heading', { name: 'Store connections' })).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  expect(router.state.location.pathname).toBe(destination)
  expect(router.state.location.search).toEqual({})
  const writes = requests.filter(
    ({ method, url }) => method !== 'GET' && new URL(url).pathname.startsWith('/ui/'),
  )
  expect(writes).toEqual([])
  await expectAccessible()
})

// The list after the input's intake was turned off.
function disabling(inputs: SiteEventSourceResource[], inputId: string): SiteEventSourceResource[] {
  return inputs.map((input) =>
    input.inputId === inputId ? { ...input, state: 'disabled' } : input,
  )
}

test('manages an unfamiliar Event source from the catalog and the configured list', async () => {
  const providerId = 'fixture-event-feed'
  let inputs: SiteEventSourceResource[] = []
  const setupSection = { title: 'Forward events', body: 'Use the connection’s Key.' }
  worker.use(
    getSiteAttentionGetMockHandler({ items: [] }),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['event_sources:manage'] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...segment,
        providerId,
        displayName: 'Example Event Feed',
        documentationUrl: 'https://example.com/event-feed',
        setupSections: [setupSection],
        canAddEventSourceInput: true,
        eventSourceUrls: {
          delivery: 'https://ingest.sphericon.test/sources/fixture-event-feed',
          testAuth: 'https://ingest.sphericon.test/sources/fixture-event-feed/test-auth',
          testDelivery: 'https://ingest.sphericon.test/sources/fixture-event-feed/test',
        },
      },
    ]),
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json(inputs),
    ),
    http.post<{ workspaceId: string; platform: string }, SiteCreateEventSourceInput>(
      getSiteEventSourcesAddInputUrl(':workspaceId', ':platform'),
      async ({ request, params }) => {
        expect(params.platform).toBe(providerId)
        const { name, serverOnly = false } = await request.json()
        const prefix = name.toLowerCase() + '-key'
        const resource = eventSource({
          platform: providerId,
          inputId: testId(70 + inputs.length),
          inputName: name,
          keyPrefix: prefix,
          serverOnly,
        })
        inputs.push(resource)
        return HttpResponse.json({ resource, key: 'omes_' + prefix + '_secret' }, { status: 201 })
      },
    ),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesDisableUrl(':workspaceId', ':inputId'),
      ({ params }) => {
        expect(params.inputId).toBe(testId(70))
        inputs = disabling(inputs, params.inputId)
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.get<{ workspaceId: string }>(getSiteDataSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json(
        [
          summary({
            providerId,
            connectionCount: inputs.length,
            enabledCount: inputs.filter(({ state }) => state === 'active').length,
          }),
        ].filter(({ connectionCount }) => connectionCount > 0),
      ),
    ),
  )
  const { screen, router } = await renderWithRouter(<DataSourcesPage />, {
    ...DATA_SOURCES,
    destinations: [
      CATALOG,
      { route: platformRoute, ui: <PlatformSourcePage /> },
      { route: platformInputRoute, ui: <PlatformInputModal /> },
      { route: newInputRoute, ui: <NewPlatformInputModal /> },
    ],
  })

  const openCatalog = screen.getByRole('link', { name: 'Add source' })
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  const tile = catalog.getByRole('link', { name: /^Example Event Feed/ })
  await openCatalog.click()
  const providerPath = '/workspaces/101/settings/data-sources/platforms/' + providerId
  await expect.element(tile).toHaveAttribute('href', providerPath)
  await tile.click()

  const guide = screen.getByText(setupSection.body, { exact: true })
  await expect.element(guide).toBeVisible()
  expect(inputs).toEqual([])
  const addConnection = async (name: string) => {
    const add = screen.getByRole('dialog', { name: 'Add connection' })
    await screen.getByRole('link', { name: 'Add connection' }).click()
    await add.getByRole('textbox', { name: 'Input name' }).fill(name)
    await add.getByRole('button', { name: 'Add connection' }).click()
    const issued = screen.getByRole('dialog', { name })
    await expect
      .element(issued.getByRole('textbox', { name: /^Copy this Key now/ }))
      .toHaveValue('omes_' + name.toLowerCase() + '-key_secret')
    await issued.getByRole('button', { name: 'Close' }).click()
    await expect.element(screen.getByRole('link', { name })).toBeVisible()
  }

  await addConnection('Website')
  await addConnection('Backend')

  const website = screen.getByRole('row', { name: /Website/ })
  await website.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Disable intake' }).click()
  await screen
    .getByRole('dialog', { name: 'Disable input intake' })
    .getByRole('button', { name: 'Disable intake' })
    .click()
  await expect.element(website.getByText('Disabled', { exact: true })).toBeVisible()

  const goToList = async () =>
    router.navigate({
      to: '/workspaces/$workspaceId/settings/data-sources',
      params: { workspaceId: '101' },
    })
  await goToList()
  const row = screen.getByRole('row', { name: /Example Event Feed/ })
  await expect.element(row.getByText('1 of 2 enabled')).toBeVisible()
  const entry = row.getByRole('link', { name: 'Example Event Feed' })
  await expect.element(entry).toHaveAttribute('href', providerPath)
  await entry.click()
  await expect.element(guide).toBeVisible()
  await expect.element(website.getByText('Disabled', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await screen.getByRole('link', { name: 'Backend' }).click()
  const backend = screen.getByRole('dialog', { name: 'Backend' })
  await expect.element(backend.getByText('Key starting omes_backend-key')).toBeVisible()
  await expect.element(backend.getByText('Key starting omes_website-key')).not.toBeInTheDocument()
  await backend.getByRole('button', { name: 'Close' }).click()
  await goToList()
  await openCatalog.click()
  await expect.element(tile.getByText('Connected', { exact: true })).toBeVisible()
  await tile.click()
  await expect.element(guide).toBeVisible()
  await expect.element(website.getByText('Disabled', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Backend' })).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expectAccessible()
})

test('a Member can follow instructions for an unfamiliar workflow and open API access', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ role: 'member', permissions: [] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsListMockHandler([]),
    getSitePersonalTokensListMockHandler([]),
    getSiteTokensListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([{ ...workflow, setup: 'executorUnavailable' }]),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...DATA_SOURCES,
    destinations: [
      CATALOG,
      { route: platformRoute, ui: <PlatformSourcePage /> },
      { route: apiKeysRoute, ui: <ApiKeysPage /> },
    ],
  })
  await screen.getByRole('link', { name: 'Add source' }).click()
  const catalog = screen.getByRole('dialog', { name: 'Add source' })
  const guide = catalog.getByRole('link', { name: 'Workflow guide' })
  await expect.element(guide).toBeVisible()
  await expect.element(catalog.getByText('Connected', { exact: true })).not.toBeInTheDocument()
  await guide.click()

  await expect.element(screen.getByRole('heading', { name: 'Workflow guide' })).toBeVisible()
  await expect
    .element(
      screen.getByText('Send the JSON body from your workflow. <button>Injected button</button>'),
    )
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Injected button' }))
    .not.toBeInTheDocument()
  const sample = screen.getByRole('region', { name: 'Sample request' })
  await expect.element(sample).toBeVisible()
  expect(sample.element().textContent).toContain('POST https://crm.example.com/api/events')
  expect(sample.element().textContent).toContain('Authorization: Bearer WORKSPACE_API_TOKEN')
  expect(sample.element().textContent).toContain('"action": "setup.test"')
  await expect.element(screen.getByRole('link', { name: 'Add connection' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('table')).not.toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('link', { name: 'API access' }).click()
  await expect.element(screen.getByRole('heading', { name: 'API access' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add API token' })).not.toBeInTheDocument()
})

test('a quiet source keeps its delivery history and settings after reconnecting', async () => {
  let listed = eventSource({
    serverOnly: true,
    lastDeliveredAt: '2026-01-02T00:00:00Z',
  })
  const disabledSibling: SiteEventSourceResource = {
    ...listed,
    inputId: testId(71),
    inputName: 'Paused backend',
    state: 'disabled',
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
    getSiteDataSourcesListMockHandler([
      summary({
        connectionCount: 3,
        enabledCount: 2,
        attentionCount: 1,
        lastActivityAt: '2026-01-03T00:00:00Z',
      }),
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['event_sources:manage'] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([
      segment,
      { ...segment, providerId: 'rudderstack', displayName: 'RudderStack' },
    ]),
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json([disabledSibling, listed]),
    ),
    http.get<{ workspaceId: string }>(getSiteAttentionGetUrl(':workspaceId'), () =>
      HttpResponse.json({ items: attention }),
    ),
    http.delete<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesRevokeKeysUrl(':workspaceId', ':inputId'),
      () => {
        listed = { ...listed, keyPrefix: null, keyIssuedAt: null }
        attention = []
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesCreateKeyUrl(':workspaceId', ':inputId'),
      () => {
        listed = { ...listed, keyPrefix: 'klmnopqrst34', keyIssuedAt: '2026-01-03T00:00:00Z' }
        attention = [quiet]
        return HttpResponse.json(
          { key: 'omes_klmnopqrst34_reconnect', resource: listed },
          { status: 201 },
        )
      },
    ),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, {
    ...DATA_SOURCES,
    destinations: [
      CATALOG,
      { route: platformRoute, ui: <PlatformSourcePage /> },
      { route: platformInputRoute, ui: <PlatformInputModal /> },
    ],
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
  const sourceLink = screen.getByRole('link', { name: 'Segment' })
  await expect
    .element(sourceLink)
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/platforms/segment')
  await sourceLink.click()
  await expect.element(screen.getByRole('heading', { name: 'Segment', level: 1 })).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('navigation', { name: 'Breadcrumbs' }).getByRole('link'))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources')
  await expect.element(screen.getByRole('link', { name: /webhook in Segment/ })).toBeVisible()
  await expect.element(screen.getByText('RudderStack', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Quiet', { exact: true })).toBeVisible()
  await screen.getByRole('link', { name: 'Default' }).click()
  const settings = screen.getByRole('dialog', { name: 'Default' })
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke access' }).click()
  await screen
    .getByRole('dialog', { name: 'Revoke input access' })
    .getByRole('textbox', { name: /Type Default/ })
    .fill('Default')
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Revoke input access' })
    .getByRole('button', { name: 'Revoke access' })
    .click()
  await expect.element(settings.getByText('Not connected', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Quiet', { exact: true })).not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Issue a Key' }).click()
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
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteDataSourcesListMockHandler([
      summary({
        providerId: 'shopify',
        canViewLiveEvents: false,
        connectionCount: 2,
        enabledCount: 0,
        disabled: true,
        connectionActivity: [
          { connectionId: testId(45), lastActivityAt: null },
          { connectionId: testId(46), lastActivityAt: null },
        ],
      }),
    ]),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, DATA_SOURCES)
  const stores = screen.getByRole('row', { name: /Shopify/ })
  await expect.element(stores.getByText('2', { exact: true })).toBeVisible()
  await expect.element(stores.getByText('Disabled', { exact: true })).toBeVisible()
  await expect.element(stores.getByText('Waiting for activity')).toBeVisible()
  await expect
    .element(stores.getByRole('link', { name: 'Shopify' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources/platforms/shopify')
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
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['event_sources:manage'] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([segment]),
    getSiteAttentionGetMockHandler({ items: [] }),
    http.get<{ workspaceId: string }>(getSiteDataSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json(connected),
    ),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, DATA_SOURCES)

  await expect.element(screen.getByRole('link', { name: 'Website' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Segment' })).not.toBeInTheDocument()
  connected = [summary()]
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.element(screen.getByRole('link', { name: 'Segment' })).toBeVisible()
})

test('a source with nothing on still says how many of its stores ask for a Member', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteDataSourcesListMockHandler([
      summary({ providerId: 'shopify', enabledCount: 0, attentionCount: 1, disabled: true }),
    ]),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, DATA_SOURCES)

  const stores = screen.getByRole('row', { name: /Shopify/ })
  await expect.element(stores.getByText('1 needs attention')).toBeVisible()
})
