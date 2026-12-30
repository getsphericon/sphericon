import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test } from 'vitest'
import { page as browser, userEvent } from 'vitest/browser'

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
  getSiteConnectionsGetUrl,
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
  FORWARDED_DATA_SOURCE,
  genericEmailConfig,
  SHOPIFY_DATA_SOURCE,
  SHOPIFY_SETUP_PROVIDER,
  testId,
  workspace,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount } from '../../../test/routeMount.ts'
import { connection, unreadableStanding } from '../../../test/sendingProviders.ts'
import { worker } from '../../../test/worker.ts'
import { clearOAuthDraft, rememberOAuthDraft } from '../../../utils/oauthDraft.ts'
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

const PLATFORM = `/workspaces/101/settings/integrations/${provider.providerId}`

const CONNECTION = { route: connectionRoute, ui: <IntegrationConnectionPage /> }
const NEW_CONNECTION = { route: newConnectionRoute, ui: <NewConnectionModal /> }

// The service's page, its dialog of a new Connection as its child route, and the page of a Connection.
async function renderStore(path = '') {
  worker.use(getSiteEventSourcesListMockHandler([]))
  return renderWithRouter(<PlatformSourcePage />, {
    ...routeMount(platformRoute, { workspaceId: '101', providerId: provider.providerId }),
    destinations: [CONNECTION, NEW_CONNECTION],
    ...(path && { initialPath: `${PLATFORM}${path}` }),
  })
}

test('draws OAuth setup for a discovered Provider using its account schema, on a phone', async () => {
  await browser.viewport(390, 844)
  serveStores()
  const { screen } = await renderStore()
  await expect.element(screen.getByRole('heading', { name: 'Fixture Commerce' })).toBeVisible()
  await expect.element(screen.getByText('No connections')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('link', { name: 'Add connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect
    .element(dialog.getByRole('combobox', { name: /Tenant identifier/ }))
    .toHaveValue('North')
  await expect
    .element(screen.getByText('Copy the identifier from your account profile.'))
    .toBeVisible()
  await expect.element(screen.getByText(instructions)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(screen.getByText('No connections')).toBeVisible()
  await expect.element(screen.getByText(instructions)).toBeVisible()
})

test("a paused store in the list names its trouble in the status's details", async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([
      connection(8, provider.providerId, {
        name: 'Saved store',
        status: 'paused',
        troubles: ['unauthorized'],
      }),
    ]),
  )

  const { screen } = await renderStore()
  const row = screen.getByRole('row', { name: /Saved store/ })
  await row.getByRole('button', { name: 'Paused' }).click()
  await expect.element(screen.getByText('Authorization is missing or unusable.')).toBeVisible()
})

test.each([
  ['unsupportedProvider', /this provider cannot be set up from the console/i],
  ['executorUnavailable', 'The adapter of this service is temporarily unavailable'],
  ['oauthNotConfigured', 'Ask your instance operator to configure OAuth for this provider.'],
] as const)('shows the guide and saved account through %s', async (setup, message) => {
  const { canAuthorizeAccount: _canAuthorize, ...catalog } = provider
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([{ ...catalog, setup }]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([
      connection(8, provider.providerId, { name: 'Saved store' }),
    ]),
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

test('the accounts of a service are listed with their activity, each leading to its page', async () => {
  const first = connection(8, provider.providerId, {
    name: 'North store',
    oauthMetadata: { account: 'north.example.com', hasAuthorization: true, grantedScopes: [] },
  })
  const second: ConnectionDetails = {
    ...first,
    id: testId(9),
    name: 'South store',
    paused: true,
    status: 'paused',
    oauthMetadata: { account: 'south.example.com', hasAuthorization: true, grantedScopes: [] },
  }
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteConnectionsCatalogMockHandler([{ ...provider, canAuthorizeAccount: false }]),
    getSiteDataSourcesListMockHandler([
      {
        providerId: provider.providerId,
        uses: [],
        connectionCount: 2,
        enabledCount: 1,
        attentionCount: 0,
        needsSetupCount: 0,
        disabled: false,
        lastActivityAt: '2026-12-17T10:00:00Z',
        canViewLiveEvents: false,
        connectionActivity: [
          { connectionId: first.id, lastActivityAt: null },
          { connectionId: second.id, lastActivityAt: '2026-12-17T10:00:00Z' },
        ],
      },
    ]),
    getSiteConnectionsListMockHandler([first, second]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      ({ params }) => {
        expect(params.connectionId).toBe(second.id)
        return HttpResponse.json(second)
      },
    ),
  )
  const { screen } = await renderStore()
  await expect.element(screen.getByRole('link', { name: 'North store' })).toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /North store/ }).getByText('Waiting for activity'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /South store/ }).getByRole('time'))
    .toHaveAttribute('datetime', '2026-12-17T10:00:00Z')
  const south = screen.getByRole('link', { name: 'South store' })
  await expect.element(south).toBeVisible()
  await expect.element(screen.getByText(instructions)).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Add connection' })).not.toBeInTheDocument()
  south.element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(screen.getByRole('heading', { name: 'South store' })).toBeVisible()
  await expect.element(screen.getByText('Account south.example.com')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a single service page lets a manager authorize a store and open Event source setup', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['event_sources:manage', 'integrations:manage'] }),
    ]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...provider,
        dataSource: { ...SHOPIFY_DATA_SOURCE, receiveEvents: FORWARDED_DATA_SOURCE.receiveEvents },
        canAddEventSourceInput: true,
        eventSourceSetup: 'eventSource',
      },
    ]),
    getSiteEventSourcesListMockHandler([]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([]),
  )
  const { screen } = await renderWithRouter(<PlatformSourcePage />, {
    ...routeMount(platformRoute, { workspaceId: '101', providerId: provider.providerId }),
    destinations: [CONNECTION, NEW_CONNECTION],
  })
  const connections = screen.getByRole('region', { name: 'Connections' })
  const addInput = screen.getByRole('link', { name: 'Add connection' }).first()
  await expect.element(addInput).toHaveAttribute('href', `${PLATFORM}/inputs/new`)
  await expect.element(screen.getByText(instructions)).toBeVisible()
  await connections.getByRole('link', { name: 'Add connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByRole('combobox', { name: /Tenant identifier/ })).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(addInput).toBeVisible()
})

async function openDirectConnection(requiresAccount: boolean) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...directProvider,
        canAuthorizeAccount: requiresAccount,
        canCreateConnection: !requiresAccount,
        accountSchema: requiresAccount
          ? JSON.stringify({
              type: 'object',
              required: ['team', 'apiKey'],
              properties: {
                team: { type: 'string', title: 'Team name' },
                apiKey: { type: 'string', title: 'API key', writeOnly: true },
              },
            })
          : '',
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
  const dialog = await openDirectConnection(true)
  await expect.element(dialog.getByLabelText(/Team name/)).toBeRequired()
  await expect.element(dialog.getByLabelText(/API key/)).toHaveAttribute('type', 'password')
  await expectAccessible()
})

test('opens setup without credential fields for an account-free Data source', async () => {
  const dialog = await openDirectConnection(false)
  await expect.element(dialog.getByLabelText(/Team name/)).not.toBeInTheDocument()
  await expect.element(dialog.getByLabelText(/API key/)).not.toBeInTheDocument()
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
  const { screen } = await renderStore('/connections/new')
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByText(/You do not have permission to add this/)).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test("a Member without the permission reads on the store's page to ask who manages integrations", async () => {
  serveStores([])
  const { screen } = await renderStore()
  await expect
    .element(screen.getByText(/^Ask someone who can manage integrations in this workspace/))
    .toBeVisible()
})

test('the draft of a refused or granted authorization is kept on the platform', async () => {
  serveStores()
  rememberOAuthDraft('101', 'https://store.example.com/authorize?state=101.attempt', {
    providerId: provider.providerId,
    draft: { name: 'North store', account: 'North' },
  })
  onTestFinished(() => clearOAuthDraft('101'))
  const { screen } = await renderStore()

  await screen.getByRole('link', { name: 'Add connection' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByRole('textbox', { name: 'Name' })).toHaveValue('North store')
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
      settings: {},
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
  expect(router.state.location.pathname).toBe(`${PLATFORM}/connections/${saved.id}`)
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
      return HttpResponse.json({ id: testId(8) }, { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderStore('/connections/new')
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
      return HttpResponse.json({ authorizationUrl }, { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderStore('/connections/new')
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await dialog.getByRole('textbox', { name: 'Name' }).fill('North store')
  await dialog.getByRole('button', { name: 'Continue to authorization' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
  expect(window.location.hash).not.toBe('#store')
})

test('a service that takes no account says so in the dialog', async () => {
  serveStores()
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      { ...provider, canAuthorizeAccount: false, setup: 'guideOnly' },
    ]),
  )
  const { screen } = await renderStore('/connections/new')
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByText('This service cannot be connected now')).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
})

test('a service that only takes audiences is connected in the same dialog', async () => {
  const { dataSource: _dataSource, ...base } = provider
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([{ ...base, adAudiences: { minimumMembers: 100 } }]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([]),
  )
  const { screen } = await renderStore()
  await expect.element(screen.getByRole('heading', { name: 'Connections' })).toBeVisible()

  await screen.getByRole('link', { name: 'Add connection' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByRole('combobox', { name: /Tenant identifier/ })).toBeVisible()
  await expectAccessible()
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
    .toHaveAttribute('href', `${PLATFORM}/connections/${testId(8)}`)
  await expect.element(screen.getByText('Sending account')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Add connection' })).not.toBeInTheDocument()
})

test('a held store names why in the list and on its page', async () => {
  const held = connection(8, provider.providerId, {
    name: 'North store',
    status: 'settings_unusable',
    standing: unreadableStanding,
  })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([held]),
    getSiteConnectionsGetMockHandler(held),
  )
  const { screen } = await renderStore()
  const row = screen.getByRole('row', { name: /North store/ })
  await expect.element(row.getByText('Settings cannot be used')).toBeVisible()

  await screen.getByRole('link', { name: 'North store' }).click()
  await expect
    .element(screen.getByRole('alert').filter({ hasText: 'cannot be opened' }))
    .toBeVisible()
})

test('a service that sends is not an integration, whatever else it does', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([{ ...provider, sends: true }]),
    getSiteConnectionsListMockHandler([
      connection(8, provider.providerId, { name: 'Saved store' }),
    ]),
  )
  const { screen } = await renderStore()

  await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
  await expect.element(screen.getByText('Saved store')).not.toBeInTheDocument()
})

test('a service the catalog does not list and nothing is connected to is unavailable', async () => {
  serveStores()
  worker.use(
    getSiteConnectionsCatalogMockHandler([]),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([]),
  )
  const { screen } = await renderStore()

  await expect.element(screen.getByText('This integration is unavailable')).toBeVisible()
})
