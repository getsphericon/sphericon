import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test } from 'vitest'

import type {
  ConnectionDetails,
  Permission,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsCreateMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsGetReceptionMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsCreateOAuthAttemptUrl,
  getSiteConnectionsCreateUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as newConnectionRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId/connections/new.tsx'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../../test/leaveBeforeAnswer.ts'
import {
  emailIntegration,
  genericEmailConfig,
  SHOPIFY_SETUP_PROVIDER,
  testId,
  workspace,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount, routePath } from '../../../test/routeMount.ts'
import { connection } from '../../../test/sendingProviders.ts'
import { worker } from '../../../test/worker.ts'
import { clearOAuthDraft } from '../../../utils/oauthDraft.ts'
import { IntegrationConnectionPage } from './integration-connection.tsx'
import { NewConnectionModal } from './IntegrationConnections.tsx'
import { PlatformSourcePage } from './platform-source.tsx'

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
        enum: ['North', 'South'],
        default: 'North',
      },
    },
  }),
  canAuthorizeAccount: true,
}

// The same Provider as a Data source whose account is saved from its fields, with no authorization.
const directProvider: SiteProviderCatalogEntry = {
  ...provider,
  setup: 'accountSchema',
  setupKind: 'accountSchema',
  canAuthorizeAccount: false,
  canCreateConnection: true,
  accountSchema: '',
  dataSource: {
    receiveEvents: { mode: 'direct', accountConsentForms: false, settingsSchema: '' },
    importStreams: [],
    subscriptionTopics: [],
  },
}

const PARAMS = { workspaceId: '101', providerId: provider.providerId }
const PLATFORM = routePath(platformRoute, PARAMS)
const NEW = routePath(newConnectionRoute, PARAMS)

const CONNECTION = { route: connectionRoute, ui: <IntegrationConnectionPage /> }
const NEW_CONNECTION = { route: newConnectionRoute, ui: <NewConnectionModal /> }

// The service's page, its dialog of a new Connection as its child route, and the page of a Connection.
async function renderStore(initialPath = PLATFORM) {
  worker.use(getSiteEventSourcesListMockHandler([]))
  return renderWithRouter(<PlatformSourcePage />, {
    ...routeMount(platformRoute, PARAMS),
    destinations: [CONNECTION, NEW_CONNECTION],
    initialPath,
  })
}

async function openCredentialConnection() {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...directProvider,
        canAuthorizeAccount: true,
        canCreateConnection: false,
        accountSchema: JSON.stringify({
          type: 'object',
          required: ['team', 'apiKey'],
          properties: {
            team: { type: 'string', title: 'Team name' },
            apiKey: { type: 'string', title: 'API key', writeOnly: true },
          },
        }),
      },
    ]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([]),
  )
  const { screen } = await renderStore()
  await screen.getByRole('link', { name: 'Add connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByRole('button', { name: 'Save changes' })).toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'Continue to authorization' }))
    .not.toBeInTheDocument()
  return dialog
}

test('renders the declared settings for a credential Data source account', async () => {
  const dialog = await openCredentialConnection()
  await expect.element(dialog.getByLabelText(/Team name/)).toBeRequired()
  await expect.element(dialog.getByLabelText(/API key/)).toHaveAttribute('type', 'password')
  await expectAccessible()
})

function serveStores(permissions: Permission[] = ['integrations:manage']) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions })]),
    getSiteConnectionsCatalogMockHandler([
      { ...provider, canAuthorizeAccount: permissions.includes('integrations:manage') },
    ]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([]),
  )
}

test('a Member without the permission reads why the store cannot be connected', async () => {
  serveStores([])
  const { screen } = await renderStore(NEW)
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByText(/You do not have permission to add this/)).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('a saved Connection opens on its page, which Back does not leave for the form', async () => {
  const saved = connection(8, provider.providerId, { name: 'Back office' })
  let listed: ConnectionDetails[] = []
  serveStores()
  worker.use(
    getSiteConnectionsCatalogMockHandler([directProvider]),
    getSiteConnectionsListMockHandler(() => listed),
    getSiteConnectionsGetMockHandler(saved),
    getSiteConnectionsGetReceptionMockHandler({
      address: null,
      configured: false,
      values: {},
      consentQuestions: {},
    }),
    getSiteConnectionsCreateMockHandler(() => {
      listed = [saved]
      return saved
    }),
  )
  const { screen, router } = await renderStore()
  await screen.getByRole('link', { name: 'Add connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Back office')

  await dialog.getByRole('button', { name: 'Save changes' }).click()

  await expect.element(screen.getByRole('heading', { name: 'Back office' })).toBeVisible()
  expect(router.state.location.pathname).toBe(
    routePath(connectionRoute, { ...PARAMS, connectionId: saved.id }),
  )
  router.history.back()
  await expect.poll(() => router.state.location.pathname).toBe(PLATFORM)
})

test('a success that arrives after the person left does not pull them back', async () => {
  serveStores()
  const gate = requestGate()
  worker.use(
    getSiteConnectionsCatalogMockHandler([directProvider]),
    http.post(getSiteConnectionsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json(connection(8, directProvider.providerId), { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderStore(NEW)
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Back office')
  await dialog.getByRole('button', { name: 'Save changes' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})

test('a late authorization answer does not send the person to the store', async () => {
  serveStores()
  onTestFinished(() => clearOAuthDraft('101'))
  const gate = requestGate()
  // A hash of this page: following it moves the address without leaving the test.
  const authorizationUrl = new URL('#store', window.location.href).href
  onTestFinished(() => window.history.replaceState(null, '', window.location.pathname))
  worker.use(
    http.post(getSiteConnectionsCreateOAuthAttemptUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json({ authorizationUrl })
    }),
  )
  const { screen, router, queryClient } = await renderStore(NEW)
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await dialog.getByRole('textbox', { name: 'Name' }).fill('North store')
  await dialog.getByRole('button', { name: 'Continue to authorization' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
  expect(window.location.hash).not.toBe('#store')
})

test('a service the catalog no longer lists keeps the Connections that do not send in reach', async () => {
  const sending = connection(9, provider.providerId, { name: 'Sending account' })
  worker.use(
    getSiteIntegrationsListMockHandler([
      emailIntegration(testId(1), 'Newsletter', {
        config: genericEmailConfig(sending.id, 'news@example.com'),
      }),
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([
      connection(8, provider.providerId, { name: 'Saved store' }),
      sending,
    ]),
  )
  const { screen } = await renderStore()

  await expect
    .element(screen.getByRole('link', { name: 'Saved store' }))
    .toHaveAttribute('href', routePath(connectionRoute, { ...PARAMS, connectionId: testId(8) }))
  await expect.element(screen.getByText('Sending account')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Add connection' })).not.toBeInTheDocument()
})
