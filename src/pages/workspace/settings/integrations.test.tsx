import { beforeEach, expect, test } from 'vitest'

import type { SiteDataSourceSummary } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsListMockHandler,
  getSiteConnectionsCatalogMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as integrationsRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations.tsx'
import { Route as catalogRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations/catalog.tsx'
import { Route as connectedRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations/index.tsx'
import { Route as serviceRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, workspace, siteProvider, SHOPIFY_DATA_SOURCE } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, routePath } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { IntegrationCatalog } from './IntegrationCatalog.tsx'
import { ConnectedIntegrations, IntegrationsPage } from './integrations.tsx'

const INTEGRATIONS = {
  ...routeMount(integrationsRoute, { workspaceId: '101' }),
  destinations: [
    { route: connectedRoute, ui: <ConnectedIntegrations /> },
    { route: catalogRoute, ui: <IntegrationCatalog /> },
  ],
}

const LEAD_ADS = { workspaceId: '101', providerId: 'example-lead-ads' }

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

function serve(summaries: SiteDataSourceSummary[]) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([leadAds]),
    getSiteDataSourcesListMockHandler(summaries),
  )
}

beforeEach(() => {
  worker.use(
    getSiteConnectionsListMockHandler([]),
    getSiteDataSourcesListMockHandler([]),
    getSiteEventSourcesListMockHandler([]),
  )
})

// An Event source input is counted with the Connections, and has no page of a Connection.
test.each([
  {
    name: 'one Connection leads to it',
    row: summary({ connectionActivity: [activity(45)] }),
    link: 'Example Lead Ads',
    href: routePath(connectionRoute, { ...LEAD_ADS, connectionId: testId(45) }),
  },
  {
    name: 'two Connections leads to its page',
    row: summary({ connectionCount: 2, connectionActivity: [activity(45), activity(46)] }),
    link: 'Example Lead Ads',
    href: routePath(serviceRoute, LEAD_ADS),
  },
  {
    name: 'a Connection and an input leads to its page',
    row: summary({ connectionCount: 2, connectionActivity: [activity(45)] }),
    link: 'Example Lead Ads',
    href: routePath(serviceRoute, LEAD_ADS),
  },
  {
    name: 'one input leads to its page',
    row: summary({ connectionActivity: [] }),
    link: 'Example Lead Ads',
    href: routePath(serviceRoute, LEAD_ADS),
  },
  {
    name: 'a Provider no longer listed is named by its id',
    row: summary({ providerId: 'example-gone', connectionActivity: [activity(47)] }),
    link: 'example-gone',
    href: routePath(connectionRoute, {
      workspaceId: '101',
      providerId: 'example-gone',
      connectionId: testId(47),
    }),
  },
])('the row of a service with $name', async ({ row, link, href }) => {
  serve([row])

  const { screen } = await renderWithRouter(<IntegrationsPage />, INTEGRATIONS)

  await expect.element(screen.getByRole('link', { name: link })).toHaveAttribute('href', href)
  await expectAccessible()
})
