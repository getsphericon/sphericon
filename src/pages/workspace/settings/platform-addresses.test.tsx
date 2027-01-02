import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  SiteEventSourceResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'
import { getSiteAttentionGetMockHandler } from '../../../generated/site-orval/site-attention/site-attention.msw.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsGetReceptionMockHandler,
  getSiteConnectionsListBusinessEventDeliveriesMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as inputRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId/inputs/$inputId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, siteProvider, testId, TIMESTAMPS } from '../../../test/payloads.ts'
import { appShell, renderApp } from '../../../test/renderWithRouter.tsx'
import { routePath } from '../../../test/routeMount.ts'
import { connection } from '../../../test/sendingProviders.ts'
import { worker } from '../../../test/worker.ts'

// The addresses under a service: an input is a dialog over its page and a Connection a page of its
// own. In the whole app: what focuses the page on a change of address is the app's.

const PARAMS = { workspaceId: '101', providerId: 'fixture-commerce' }
const PLATFORM = routePath(platformRoute, PARAMS)

const provider: SiteProviderCatalogEntry = siteProvider({
  providerId: 'fixture-commerce',
  displayName: 'Fixture Commerce',
  setupKind: 'accountSchema',
  dataSource: {
    receiveEvents: { mode: 'direct', accountConsentForms: false, settingsSchema: '' },
    subscriptionTopics: [],
    importStreams: [],
  },
  eventSourceSetup: 'eventSource',
})

const input: SiteEventSourceResource = {
  id: testId(7),
  platform: provider.providerId,
  inputId: testId(70),
  inputName: 'Default',
  state: 'active',
  keyLastUsedAt: null,
  keyExpiresAt: null,
  keyPrefix: 'abcdefghij12',
  keyIssuedAt: TIMESTAMPS.createdAt,
  serverOnly: false,
  lastDeliveredAt: null,
  createdAt: TIMESTAMPS.createdAt,
}

const store = connection(8, provider.providerId, { name: 'Back office' })

beforeEach(() => {
  worker.use(
    ...appShell(),
    getSiteAttentionGetMockHandler({ items: [] }),
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteEventSourcesListMockHandler([input]),
    getSiteConnectionsListMockHandler([store]),
    getSiteIntegrationsListMockHandler([]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsGetReceptionMockHandler({
      address: null,
      configured: false,
      values: {},
      consentQuestions: {},
    }),
    getSiteDataSourcesListMockHandler([]),
    // The route preloads the deliveries of the address it is at.
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )
})

const INPUT = routePath(inputRoute, { ...PARAMS, inputId: input.inputId })

test('the row of an input opens its dialog, and closing gives the focus back to the row', async () => {
  const { screen, router } = await renderApp(PLATFORM)
  const row = screen.getByRole('link', { name: 'Default', exact: true })
  await expect.element(row).toHaveAttribute('href', INPUT)
  row.element().focus()
  await userEvent.keyboard('{Enter}')
  const dialog = screen.getByRole('dialog', { name: 'Default' })
  await expect.element(dialog).toBeVisible()
  await expect.poll(() => dialog.element().contains(document.activeElement)).toBe(true)
  await expect.poll(() => router.state.location.pathname).toBe(INPUT)
  await expectAccessible()

  await userEvent.keyboard('{Escape}')

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.poll(() => router.state.location.pathname).toBe(PLATFORM)
  await expect.element(row).toHaveFocus()
})
