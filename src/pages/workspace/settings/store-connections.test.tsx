import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test } from 'vitest'
import { userEvent } from 'vitest/browser'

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
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as newConnectionRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../../test/leaveBeforeAnswer.ts'
import {
  FORWARDED_DATA_SOURCE,
  SHOPIFY_DATA_SOURCE,
  SHOPIFY_SETUP_PROVIDER,
  noProviderLimit,
  standing,
  testId,
  workspace,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { clearStoreOAuth, rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import { PlatformSourcePage } from './platform-source.tsx'
import { NewStoreConnectionModal } from './StoreConnections.tsx'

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

const PLATFORM = `/workspaces/101/settings/data-sources/platforms/${provider.providerId}`

const NEW_CONNECTION = { route: newConnectionRoute, ui: <NewStoreConnectionModal /> }

// The platform's page with its dialog of a new store connection as its child route.
async function renderStore(path = '') {
  worker.use(getSiteEventSourcesListMockHandler([]))
  return renderWithRouter(<PlatformSourcePage />, {
    ...routeMount(platformRoute, { workspaceId: '101', platform: provider.providerId }),
    destinations: [NEW_CONNECTION],
    ...(path && { initialPath: `${PLATFORM}${path}` }),
  })
}

test('draws OAuth setup for a discovered Provider using its account schema', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([]),
  )
  const { screen } = await renderStore()
  await expect.element(screen.getByRole('heading', { name: 'Fixture Commerce' })).toBeVisible()
  await expect.element(screen.getByText('No connections')).toBeVisible()
  await screen.getByRole('link', { name: 'Add store connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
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

test.each([
  ['unsupportedProvider', /this provider cannot be set up from the console/i],
  ['executorUnavailable', 'The store adapter is temporarily unavailable.'],
  ['oauthNotConfigured', 'Ask your instance operator to configure OAuth for this provider.'],
] as const)('shows the guide and saved account through %s', async (setup, message) => {
  const { canAuthorizeAccount: _canAuthorize, ...catalog } = provider
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([{ ...catalog, setup }]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([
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

        ...noProviderLimit(),
        standing: standing(),
      },
    ]),
  )
  const { screen } = await renderStore()
  await expect.element(screen.getByRole('button', { name: 'Saved store' })).toBeVisible()
  await expect.element(screen.getByText(message)).toBeVisible()
  await expect.element(screen.getByText(instructions)).toBeVisible()
  await expectAccessible()
  await expect
    .element(screen.getByRole('textbox', { name: 'Tenant identifier' }))
    .not.toBeInTheDocument()
})

test('opens only the chosen account and keeps the guide beneath both stores', async () => {
  const first: ConnectionDetails = {
    id: testId(8),
    providerId: provider.providerId,
    settingsVersion: 1,
    name: 'North store',
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    canSetPause: true,
    canDelete: true,

    ...noProviderLimit(),
    standing: standing(),
    waitingOrderEvents: 0,
    needsAttention: false,
    oauthMetadata: { account: 'north.example.com', hasAuthorization: true, grantedScopes: [] },
  }
  const second: ConnectionDetails = {
    ...first,
    id: testId(9),
    name: 'South store',
    paused: true,
    oauthMetadata: { account: 'south.example.com', hasAuthorization: true, grantedScopes: [] },
  }
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteConnectionsCatalogMockHandler([{ ...provider, canAuthorizeAccount: false }]),
    getSiteDataSourcesListMockHandler([
      {
        providerId: provider.providerId,
        connectionCount: 2,
        enabledCount: 1,
        attentionCount: 0,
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
  await expect.element(screen.getByRole('button', { name: 'North store' })).toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /North store/ }).getByText('Waiting for activity'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /South store/ }).getByRole('time'))
    .toHaveAttribute('datetime', '2026-12-17T10:00:00Z')
  const south = screen.getByRole('button', { name: 'South store' })
  await expect.element(south).toBeVisible()
  await expect.element(screen.getByText(instructions)).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Add store connection' }))
    .not.toBeInTheDocument()
  south.element().focus()
  await userEvent.keyboard('{Enter}')
  const settings = screen.getByRole('dialog', { name: 'South store' })
  await expect.element(settings.getByText('Account south.example.com')).toBeVisible()
  await expect
    .element(settings.getByRole('button', { name: 'Reauthorize' }))
    .not.toBeInTheDocument()
  await expectAccessible()
  await userEvent.keyboard('{Escape}')
  await expect.element(south).toBeVisible()
  await expect.element(screen.getByText(instructions)).toBeVisible()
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
    ...routeMount(platformRoute, { workspaceId: '101', platform: provider.providerId }),
    destinations: [NEW_CONNECTION],
  })
  await expect
    .element(screen.getByRole('link', { name: 'Add connection', exact: true }))
    .toBeVisible()
  await expect.element(screen.getByText(instructions)).toBeVisible()
  await screen.getByRole('link', { name: 'Add store connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
  await expect.element(dialog.getByRole('combobox', { name: /Tenant identifier/ })).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect
    .element(screen.getByRole('link', { name: 'Add connection', exact: true }))
    .toBeVisible()
})

async function openDirectConnection(requiresAccount: boolean) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...provider,
        setup: 'accountSchema',
        setupKind: 'accountSchema',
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
        dataSource: {
          receiveEvents: { mode: 'direct', settingsSchema: '' },
          importStreams: [],
          subscriptionTopics: [],
        },
      },
    ]),
    getSiteDataSourcesListMockHandler([]),
    getSiteConnectionsListMockHandler([]),
  )
  const { screen } = await renderStore()
  await screen.getByRole('link', { name: 'Add store connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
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

test('the address of a new store connection opens it over the platform, and closing returns', async () => {
  serveStores()
  const { screen, router } = await renderStore('/connections/new?page=2')
  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
  await expect.element(dialog.getByRole('textbox', { name: 'Name' })).toHaveFocus()
  await expect.element(screen.getByText('No connections')).toBeInTheDocument()
  await expectAccessible()

  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(PLATFORM)
  expect(router.state.location.search).toEqual({ page: 2 })
})

test('Add goes to the address of a new store connection', async () => {
  serveStores()
  const { screen, router } = await renderStore()

  await screen.getByRole('link', { name: 'Add store connection' }).click()

  await expect.element(screen.getByRole('dialog', { name: 'Add store connection' })).toBeVisible()
  expect(router.state.location.pathname).toBe(`${PLATFORM}/connections/new`)
})

test('a Member without the permission reads why the store cannot be connected', async () => {
  serveStores([])
  const { screen } = await renderStore('/connections/new')
  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
  await expect.element(dialog.getByText(/You do not have permission to add this/)).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('the draft of a refused or granted authorization is kept on the platform', async () => {
  serveStores()
  rememberStoreOAuth('101', 'https://store.example.com/authorize?state=101.attempt', {
    providerId: provider.providerId,
    draft: { name: 'North store', account: 'North' },
  })
  onTestFinished(() => clearStoreOAuth('101'))
  const { screen } = await renderStore()

  await screen.getByRole('link', { name: 'Add store connection' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
  await expect.element(dialog.getByRole('textbox', { name: 'Name' })).toHaveValue('North store')
})

test('a saved connection is selected on the platform page, which Back does not leave for the form', async () => {
  const saved: ConnectionDetails = {
    id: testId(8),
    providerId: provider.providerId,
    settingsVersion: 1,
    name: 'Back office',
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    canSetPause: true,
    canDelete: true,
    ...noProviderLimit(),
    standing: standing(),
    waitingOrderEvents: 0,
    needsAttention: false,
  }
  let listed: ConnectionDetails[] = []
  serveStores()
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...provider,
        setup: 'accountSchema',
        setupKind: 'accountSchema',
        canAuthorizeAccount: false,
        canCreateConnection: true,
        accountSchema: '',
        dataSource: {
          receiveEvents: { mode: 'direct', settingsSchema: '' },
          importStreams: [],
          subscriptionTopics: [],
        },
      },
    ]),
    getSiteConnectionsListMockHandler(() => listed),
    getSiteConnectionsGetMockHandler(saved),
    getSiteConnectionsGetReceptionMockHandler({ address: null, consentQuestions: {} }),
    getSiteConnectionsCreateMockHandler(() => {
      listed = [saved]
      return saved
    }),
  )
  const { screen, router } = await renderStore()
  await screen.getByRole('link', { name: 'Add store connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Back office')

  await dialog.getByRole('button', { name: 'Save changes' }).click()

  await expect.element(screen.getByRole('dialog', { name: 'Back office' })).toBeVisible()
  expect(router.state.location.pathname).toBe(PLATFORM)
  expect(router.state.location.search).toMatchObject({ connectionId: saved.id })
  router.history.back()
  await expect.poll(() => router.state.location.search).not.toHaveProperty('connectionId')
  expect(router.state.location.pathname).toBe(PLATFORM)
})

test('a success that arrives after the person left does not pull them back', async () => {
  serveStores()
  const gate = requestGate()
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...provider,
        setup: 'accountSchema',
        setupKind: 'accountSchema',
        canAuthorizeAccount: false,
        canCreateConnection: true,
        accountSchema: '',
      },
    ]),
    http.post(getSiteConnectionsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json({ id: testId(8) }, { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderStore('/connections/new')
  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Back office')
  await dialog.getByRole('button', { name: 'Save changes' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})

test('a late authorization answer does not send the person to the store', async () => {
  serveStores()
  onTestFinished(() => clearStoreOAuth('101'))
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
  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
  await dialog.getByRole('textbox', { name: 'Name' }).fill('North store')
  await dialog.getByRole('button', { name: 'Continue to authorization' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
  expect(window.location.hash).not.toBe('#store')
})

test('a platform that takes no store says so in the dialog', async () => {
  serveStores()
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      { ...provider, canAuthorizeAccount: false, setup: 'guideOnly' },
    ]),
  )
  const { screen } = await renderStore('/connections/new')
  const dialog = screen.getByRole('dialog', { name: 'Add store connection' })
  await expect.element(dialog.getByText('Store authorization is unavailable.')).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
})
