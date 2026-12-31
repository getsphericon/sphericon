import { http, HttpResponse } from 'msw'
import { beforeEach, expect, onTestFinished, test } from 'vitest'
import { userEvent, page as browser } from 'vitest/browser'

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
import { Route as integrationsRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations.tsx'
import { Route as catalogRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations/catalog.tsx'
import { Route as connectedRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations/index.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as platformInputRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId/inputs/$inputId.tsx'
import { Route as newInputRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId/inputs/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  FORWARDED_DATA_SOURCE,
  SHOPIFY_SETUP_PROVIDER,
  testId,
  workspace,
  siteProvider,
  SMTP_SETUP_PROVIDER,
  SHOPIFY_DATA_SOURCE,
  attentionItem,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { ApiKeysPage } from './api-keys.tsx'
import { IntegrationCatalog } from './IntegrationCatalog.tsx'
import { ConnectedIntegrations, IntegrationsPage } from './integrations.tsx'
import { NewPlatformInputModal } from './NewPlatformInputModal.tsx'
import { PlatformInputModal, PlatformSourcePage } from './platform-source.tsx'

const INTEGRATIONS = {
  ...routeMount(integrationsRoute, { workspaceId: '101' }),
  destinations: [
    { route: connectedRoute, ui: <ConnectedIntegrations /> },
    { route: catalogRoute, ui: <IntegrationCatalog /> },
  ],
}
const SERVICES = '/workspaces/101/settings/integrations'

// The widths of a phone and of a desktop: a table and a catalog are laid out differently on each.
const SCREENS = [
  { screenName: 'a desktop', width: 1280, height: 800 },
  { screenName: 'a phone', width: 390, height: 844 },
]

const leadAds = siteProvider({
  providerId: 'example-lead-ads',
  displayName: 'Example Lead Ads',
  dataSource: { subscriptionTopics: [], importStreams: SHOPIFY_DATA_SOURCE.importStreams },
  adAudiences: { minimumMembers: 100 },
  categories: [
    { id: 'advertising', title: 'Advertising' },
    { id: 'commerce', title: 'Commerce' },
  ],
})
// A Category the frontend has no text for, as of an operator's own adapter.
const neither = siteProvider({
  providerId: 'example-notes',
  displayName: 'Example Notes',
  description: 'Keeps what the team writes down',
  categories: [{ id: 'example-notebooks', title: 'Notebooks' }],
})
const workflow: SiteProviderCatalogEntry = siteProvider({
  providerId: 'workflow-guide',
  displayName: 'Workflow guide',
  categories: [],
  dataSource: { subscriptionTopics: [], importStreams: [] },
  takesConnections: false,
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

// A sending Provider the app cannot send through yet has no Channel to send on.
const push = siteProvider({
  providerId: 'example-push',
  displayName: 'Example Push',
  setup: 'upgradeRequired',
  sends: true,
})
const CATALOG: SiteProviderCatalogEntry[] = [leadAds, neither, workflow, push, SMTP_SETUP_PROVIDER]

function summary(overrides: Partial<SiteDataSourceSummary>): SiteDataSourceSummary {
  return {
    providerId: leadAds.providerId,
    uses: [],
    connectionCount: 1,
    enabledCount: 1,
    attentionCount: 0,
    needsSetupCount: 0,
    disabled: false,
    lastActivityAt: null,
    canViewLiveEvents: false,
    connectionActivity: [],
    ...overrides,
  }
}

const activity = (id: number) => ({ connectionId: testId(id), lastActivityAt: null })

function serve(summaries: SiteDataSourceSummary[], permissions = ['integrations:manage' as const]) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions })]),
    getSiteConnectionsCatalogMockHandler(CATALOG),
    getSiteDataSourcesListMockHandler(summaries),
  )
}

const segment: SiteProviderCatalogEntry = siteProvider({
  providerId: 'segment',
  displayName: 'Segment',
  categories: [],
  dataSource: FORWARDED_DATA_SOURCE,
  takesConnections: false,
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

const segmentSummary = (overrides: Partial<SiteDataSourceSummary> = {}) =>
  summary({ providerId: 'segment', canViewLiveEvents: true, ...overrides })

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

beforeEach(() => {
  worker.use(
    getSiteConnectionsListMockHandler([]),
    getSiteDataSourcesListMockHandler([]),
    getSiteEventSourcesListMockHandler([]),
  )
})

test.each(SCREENS)(
  'each service in use has a row that says what it is for, on $screenName',
  async ({ width, height }) => {
    await browser.viewport(width, height)
    serve([
      summary({
        uses: ['imports'],
        connectionActivity: [activity(45)],
        lastActivityAt: '2026-01-03T00:00:00Z',
      }),
      summary({ providerId: neither.providerId, connectionActivity: [activity(46)] }),
    ])

    const { screen } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)

    await expect
      .element(screen.getByRole('heading', { name: 'Integrations', level: 1 }))
      .toBeVisible()
    const leads = screen.getByRole('row', { name: /Example Lead Ads/ })
    await expect.element(leads.getByText('Imports', { exact: true })).toBeInTheDocument()
    // The catalog offers Ad audiences too, and none is on.
    await expect.element(leads.getByText('Ad audiences', { exact: true })).not.toBeInTheDocument()
    await expect
      .element(leads.getByRole('time'))
      .toHaveAttribute('datetime', '2026-01-03T00:00:00Z')
    await expect.element(leads.getByText('1 of 1 enabled')).toBeInTheDocument()
    const notes = screen.getByRole('row', { name: /Example Notes/ })
    await expect.element(notes.getByText('Waiting for activity')).toBeInTheDocument()
    await expectAccessible()
  },
)

// An Event source input is counted with the Connections, and has no page of a Connection.
test.each([
  {
    name: 'one Connection leads to it',
    row: summary({ connectionActivity: [activity(45)] }),
    link: 'Example Lead Ads',
    href: `${SERVICES}/example-lead-ads/connections/${testId(45)}`,
  },
  {
    name: 'two Connections leads to its page',
    row: summary({ connectionCount: 2, connectionActivity: [activity(45), activity(46)] }),
    link: 'Example Lead Ads',
    href: `${SERVICES}/example-lead-ads`,
  },
  {
    name: 'a Connection and an input leads to its page',
    row: summary({ connectionCount: 2, connectionActivity: [activity(45)] }),
    link: 'Example Lead Ads',
    href: `${SERVICES}/example-lead-ads`,
  },
  {
    name: 'one input leads to its page',
    row: summary({ connectionActivity: [] }),
    link: 'Example Lead Ads',
    href: `${SERVICES}/example-lead-ads`,
  },
  {
    name: 'a Provider no longer listed is named by its id',
    row: summary({ providerId: 'example-gone', connectionActivity: [activity(47)] }),
    link: 'example-gone',
    href: `${SERVICES}/example-gone/connections/${testId(47)}`,
  },
])('the row of a service with $name', async ({ row, link, href }) => {
  serve([row])

  const { screen } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)

  await expect.element(screen.getByRole('link', { name: link })).toHaveAttribute('href', href)
})

test('a Member who may not manage integrations sees the list and is offered no Add and no catalog', async () => {
  serve([summary({ connectionActivity: [activity(45)] })], [])

  const { screen } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)

  await expect.element(screen.getByRole('link', { name: 'Example Lead Ads' })).toBeVisible()
  await expect
    .element(screen.getByRole('tab', { name: 'Connected' }))
    .toHaveAttribute('aria-selected', 'true')
  await expect.element(screen.getByRole('tab', { name: 'Catalog' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Add integration' }))
    .not.toBeInTheDocument()
})

test('the Add of the header opens the catalog, which offers no Add of its own', async () => {
  serve([summary({ connectionActivity: [activity(45)] })])
  const { screen, router } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)

  const add = screen.getByRole('link', { name: 'Add integration' })
  await add.click()

  await expect.element(screen.getByRole('tabpanel', { name: 'Catalog' })).toBeVisible()
  expect(router.state.location.pathname).toBe(`${SERVICES}/catalog`)
  await expect.element(add).not.toBeInTheDocument()
})

test('an empty list offers the first integration', async () => {
  serve([])

  const { screen } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)

  await expect.element(screen.getByText('No integrations')).toBeVisible()
  await expect
    .element(screen.getByRole('tabpanel').getByRole('link', { name: 'Add integration' }))
    .toHaveAttribute('href', `${SERVICES}/catalog`)
  await expectAccessible()
})

test.each(SCREENS)(
  'the catalog has every service that does not send once, a guide too, on $screenName',
  async ({ width, height }) => {
    await browser.viewport(width, height)
    serve([summary({ connectionActivity: [activity(45)] })])

    const { screen } = await renderWithRouter(<IntegrationsPage />, {
      ...INTEGRATIONS,
      initialPath: `${SERVICES}/catalog`,
    })

    const catalog = screen.getByRole('tabpanel', { name: 'Catalog' })
    const lead = catalog.getByRole('link', { name: /^Example Lead Ads/ })
    await expect.element(lead).toHaveAttribute('href', `${SERVICES}/example-lead-ads`)
    await expect.element(lead.getByText('Connected', { exact: true })).toBeInTheDocument()
    const tiles = catalog.getByRole('link').elements()
    expect(tiles.map((tile) => tile.getAttribute('href'))).toEqual([
      `${SERVICES}/example-lead-ads`,
      `${SERVICES}/example-notes`,
      `${SERVICES}/workflow-guide`,
    ])
    const groups = catalog.getByRole('heading', { level: 2 }).elements()
    expect(groups.map((heading) => heading.textContent)).toEqual([
      'Advertising',
      'Notebooks',
      'Other services',
    ])
    await expect.element(lead.getByText('Imports', { exact: true })).toBeInTheDocument()
    await expect.element(lead.getByText('Ad audiences', { exact: true })).toBeInTheDocument()
    const guide = catalog.getByRole('link', { name: /^Workflow guide/ })
    await expect.element(guide.getByText('Guide', { exact: true })).toBeInTheDocument()
    await expectAccessible()
  },
)

test('the catalog is searched and a service opened by keyboard', async () => {
  serve([])
  const { screen, router } = await renderWithRouter(<IntegrationsPage />, {
    ...INTEGRATIONS,
    initialPath: `${SERVICES}/catalog`,
    destinations: [
      ...INTEGRATIONS.destinations,
      { route: platformRoute, ui: <PlatformSourcePage /> },
    ],
  })
  const catalog = screen.getByRole('tabpanel', { name: 'Catalog' })
  const search = catalog.getByRole('searchbox', { name: 'Search integrations' })
  const notes = catalog.getByRole('link', { name: /^Example Notes/ })
  const lead = catalog.getByRole('link', { name: /^Example Lead Ads/ })
  await expect.element(lead).toBeVisible()
  search.element().focus()

  await userEvent.keyboard('nothing like it')
  await expect.element(catalog.getByText('No matching records')).toBeVisible()
  await expectAccessible()
  await catalog.getByRole('button', { name: 'Clear filter' }).click()
  await expect.element(lead).toBeVisible()
  await expect.element(search).toHaveValue('')
  await expect.element(search).toHaveFocus()

  await userEvent.keyboard('PLE not')
  await expect.element(lead).not.toBeInTheDocument()
  await expect.element(notes).toBeVisible()
  await userEvent.keyboard('{Tab}')
  await expect.element(notes).toHaveFocus()
  await userEvent.keyboard('{Enter}')

  await expect.poll(() => router.state.location.pathname).toBe(`${SERVICES}/example-notes`)
})

test('a catalog with nothing but sending services says that there are no integrations', async () => {
  serve([])
  worker.use(getSiteConnectionsCatalogMockHandler([push, SMTP_SETUP_PROVIDER]))

  const { screen } = await renderWithRouter(<IntegrationsPage />, {
    ...INTEGRATIONS,
    initialPath: `${SERVICES}/catalog`,
  })

  const catalog = screen.getByRole('tabpanel', { name: 'Catalog' })
  await expect.element(catalog.getByText('This instance has no integrations')).toBeVisible()
  await expect.element(catalog.getByRole('searchbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('the address of the catalog says it is not for a Member who may not manage integrations', async () => {
  serve([], [])

  const { screen } = await renderWithRouter(<IntegrationsPage />, {
    ...INTEGRATIONS,
    initialPath: `${SERVICES}/catalog`,
  })

  await expect.element(screen.getByText(/^You do not have permission to add this/)).toBeVisible()
  await expect.element(screen.getByRole('searchbox')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('tab', { name: 'Catalog' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a Member reads the guide of a service in use without granting access', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteConnectionsCatalogMockHandler([segment]),
    getSiteDataSourcesListMockHandler([segmentSummary()]),
  )
  const { screen } = await renderWithRouter(<IntegrationsPage />, {
    ...INTEGRATIONS,
    destinations: [
      ...INTEGRATIONS.destinations,
      { route: platformRoute, ui: <PlatformSourcePage /> },
    ],
  })

  await screen.getByRole('link', { name: 'Segment' }).click()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add input' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a source with forwarded events and account operations shows both setup sections', async () => {
  worker.use(
    getSiteDataSourcesListMockHandler([segmentSummary()]),
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['event_sources:manage', 'integrations:manage'] }),
    ]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...segment,
        dataSource: {
          ...SHOPIFY_DATA_SOURCE,
          receiveEvents: FORWARDED_DATA_SOURCE.receiveEvents,
        },
        setupKind: 'oauth',
        takesConnections: true,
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
  const { screen, router } = await renderWithRouter(<IntegrationsPage />, {
    ...INTEGRATIONS,
    destinations: [
      ...INTEGRATIONS.destinations,
      { route: platformRoute, ui: <PlatformSourcePage /> },
    ],
  })

  const destination = '/workspaces/101/settings/integrations/segment'
  await expect
    .element(screen.getByRole('row', { name: /Segment/ }).getByRole('link', { name: 'Segment' }))
    .toHaveAttribute('href', destination)
  const openCatalog = screen.getByRole('tab', { name: 'Catalog' })
  const catalog = screen.getByRole('tabpanel', { name: 'Catalog' })
  await openCatalog.click()
  await expect
    .element(catalog.getByRole('link', { name: /^Segment/ }))
    .toHaveAttribute('href', destination)
  await expect.element(catalog.getByText('Connected', { exact: true })).toBeVisible()
  await screen.getByRole('tab', { name: 'Connected' }).click()
  await expect.element(catalog).not.toBeInTheDocument()
  await openCatalog.click()
  const tile = catalog.getByRole('link', { name: /^Segment/ })
  tile.element().focus()
  await userEvent.keyboard('{Enter}')

  await expect.element(screen.getByRole('heading', { name: 'Segment' })).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Connections' })).toBeVisible()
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
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['event_sources:manage', 'integrations:manage'] }),
    ]),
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
          segmentSummary({
            providerId,
            connectionCount: inputs.length,
            enabledCount: inputs.filter(({ state }) => state === 'active').length,
          }),
        ].filter(({ connectionCount }) => connectionCount > 0),
      ),
    ),
  )
  const { screen, router } = await renderWithRouter(<IntegrationsPage />, {
    ...INTEGRATIONS,
    destinations: [
      ...INTEGRATIONS.destinations,
      { route: platformRoute, ui: <PlatformSourcePage /> },
      { route: platformInputRoute, ui: <PlatformInputModal /> },
      { route: newInputRoute, ui: <NewPlatformInputModal /> },
    ],
  })

  const openCatalog = screen.getByRole('tab', { name: 'Catalog' })
  const catalog = screen.getByRole('tabpanel', { name: 'Catalog' })
  const tile = catalog.getByRole('link', { name: /^Example Event Feed/ })
  await openCatalog.click()
  const providerPath = '/workspaces/101/settings/integrations/' + providerId
  await expect.element(tile).toHaveAttribute('href', providerPath)
  await tile.click()

  const guide = screen.getByText(setupSection.body, { exact: true })
  await expect.element(guide).toBeVisible()
  expect(inputs).toEqual([])
  const addInput = async (name: string) => {
    const add = screen.getByRole('dialog', { name: 'Add input' })
    await screen.getByRole('link', { name: 'Add input' }).click()
    await add.getByRole('textbox', { name: 'Input name' }).fill(name)
    await add.getByRole('button', { name: 'Add input' }).click()
    const issued = screen.getByRole('dialog', { name })
    await expect
      .element(issued.getByRole('textbox', { name: /^Copy this Key now/ }))
      .toHaveValue('omes_' + name.toLowerCase() + '-key_secret')
    await issued.getByRole('button', { name: 'Close' }).click()
    await expect.element(screen.getByRole('link', { name })).toBeVisible()
  }

  await addInput('Website')
  await addInput('Backend')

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
      to: '/workspaces/$workspaceId/settings/integrations',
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

test('a workflow guide of the catalog has its instructions and leads to API access', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspace({ role: 'member', permissions: ['integrations:manage'] }),
    ]),
    getSitePersonalTokensListMockHandler([]),
    getSiteTokensListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([{ ...workflow, setup: 'executorUnavailable' }]),
  )
  const { screen } = await renderWithRouter(<IntegrationsPage />, {
    ...INTEGRATIONS,
    destinations: [
      ...INTEGRATIONS.destinations,
      { route: platformRoute, ui: <PlatformSourcePage /> },
      { route: apiKeysRoute, ui: <ApiKeysPage /> },
    ],
  })
  await screen.getByRole('tab', { name: 'Catalog' }).click()
  const catalog = screen.getByRole('tabpanel', { name: 'Catalog' })
  const guide = catalog.getByRole('link', { name: /^Workflow guide/ })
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
  await expect.element(screen.getByRole('link', { name: 'Add input' })).not.toBeInTheDocument()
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
      segmentSummary({
        connectionCount: 3,
        enabledCount: 2,
        attentionCount: 1,
        lastActivityAt: '2026-01-03T00:00:00Z',
      }),
    ]),
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['event_sources:manage', 'integrations:manage'] }),
    ]),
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
  const { screen } = await renderWithRouter(<IntegrationsPage />, {
    ...INTEGRATIONS,
    destinations: [
      ...INTEGRATIONS.destinations,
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
    .toHaveAttribute('href', '/workspaces/101/settings/integrations/segment')
  await sourceLink.click()
  await expect.element(screen.getByRole('heading', { name: 'Segment', level: 1 })).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('navigation', { name: 'Breadcrumbs' }).getByRole('link'))
    .toHaveAttribute('href', '/workspaces/101/settings/integrations')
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
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteDataSourcesListMockHandler([
      segmentSummary({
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
  const { screen } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)
  const stores = screen.getByRole('row', { name: /Shopify/ })
  await expect.element(stores.getByText('2', { exact: true })).toBeVisible()
  await expect.element(stores.getByText('Disabled', { exact: true })).toBeVisible()
  await expect.element(stores.getByText('Waiting for activity')).toBeVisible()
  await expect
    .element(stores.getByRole('link', { name: 'Shopify' }))
    .toHaveAttribute('href', '/workspaces/101/settings/integrations/shopify')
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
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['event_sources:manage', 'integrations:manage'] }),
    ]),
    getSiteConnectionsCatalogMockHandler([segment]),
    getSiteAttentionGetMockHandler({ items: [] }),
    http.get<{ workspaceId: string }>(getSiteDataSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json(connected),
    ),
  )
  const { screen } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)

  await expect.element(screen.getByText('No integrations')).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Segment' })).not.toBeInTheDocument()
  connected = [segmentSummary()]
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.element(screen.getByRole('link', { name: 'Segment' })).toBeVisible()
})

test('a source with nothing on still says how many of its stores ask for a Member', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteDataSourcesListMockHandler([
      segmentSummary({ providerId: 'shopify', enabledCount: 0, attentionCount: 1, disabled: true }),
    ]),
  )
  const { screen } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)

  const stores = screen.getByRole('row', { name: /Shopify/ })
  await expect.element(stores.getByText('1 needs attention')).toBeVisible()
})

test('a service whose only Connection waits for its setup says so, and what is missing', async () => {
  serve([
    summary({
      enabledCount: 0,
      needsSetupCount: 1,
      disabled: true,
      connectionActivity: [activity(45)],
    }),
  ])
  const { screen } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)

  const row = screen.getByRole('row', { name: /Example Lead Ads/ })
  await row.getByRole('button', { name: 'Needs setup' }).click()

  await expect
    .element(screen.getByText(/verification settings are not saved, so no events are received/))
    .toBeVisible()
})
