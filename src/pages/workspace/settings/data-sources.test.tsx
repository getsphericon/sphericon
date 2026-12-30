import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteLiveEventsListMockHandler } from '../../../generated/site-orval/live-events/live-events.msw.ts'
import { getSiteLiveEventsListUrl } from '../../../generated/site-orval/live-events/live-events.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as newSourceRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/new.tsx'
import { Route as backendRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/backend.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/http-api.tsx'
import { Route as mobileRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/mobile.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, testId, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { docsLink } from '../../../utils/docs.ts'
import { BackendSourcePage } from './backend-source.tsx'
import { DataSourcesPage } from './data-sources.tsx'
import { DataSourceCatalogModal } from './DataSourceCatalog.tsx'
import { HttpApiSourcePage } from './http-api-source.tsx'
import { MobileSourcePage } from './mobile-source.tsx'
import { WebsiteSourcePage } from './website-source.tsx'

const CATALOG = { route: newSourceRoute, ui: <DataSourceCatalogModal /> }
const DATA_SOURCES = {
  ...routeMount(dataSourcesRoute, { workspaceId: '101' }),
  destinations: [CATALOG],
}

test('a new Workspace can find Website and Mobile app setup before its first event', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteLiveEventsListMockHandler(page([])),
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

test('the catalog opens the built-in workflows, and leads to Integrations for an outside service', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:import'] })]),
    getSiteLiveEventsListMockHandler(page([])),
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
  await expect
    .element(catalog.getByRole('link', { name: 'Integrations', exact: true }))
    .toHaveAttribute('href', '/workspaces/101/settings/integrations')
  await expectAccessible()
})

test('groups the available ways to add a data source', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['event_sources:manage'] })]),
    getSiteLiveEventsListMockHandler(page([])),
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
  await expect.element(catalog.getByRole('heading', { name: 'Custom sources' })).toBeVisible()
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

const browserEvent = () => ({
  id: testId(1),
  requestId: 'request-1',
  receivedAt: '2026-01-02T00:00:00Z',
  source: 'browser',
  call: 'event',
  action: 'page.view',
  outcome: 'accepted',
  reason: '',
  payload: null,
  identityTokenPresent: false,
  identityVerification: '',
})

test('Refresh reads the events the Website row is drawn from', async () => {
  let received: ReturnType<typeof browserEvent>[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    http.get<{ workspaceId: string }>(getSiteLiveEventsListUrl(':workspaceId'), () =>
      HttpResponse.json(page(received)),
    ),
  )
  const { screen } = await renderWithRouter(<DataSourcesPage />, DATA_SOURCES)

  const website = screen.getByRole('row', { name: /Website/ })
  await expect.element(website.getByText('No recent events')).toBeVisible()
  received = [browserEvent()]
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.element(website.getByText('Receiving events')).toBeVisible()
})
