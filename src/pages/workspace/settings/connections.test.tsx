import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCheck,
  handleSiteConnectionsCreate,
  handleSiteConnectionsDependencies,
  handleSiteConnectionsList,
  handleSiteConnectionsLogo,
  handleSiteConnectionsPreviewCustomerImport,
  handleSiteConnectionsRunCustomerImport,
  handleSiteConnectionsSetCustomerImport,
  handleSiteConnectionsSetPause,
  handleSiteConnectionsUpdate,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { ConnectionResource } from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/connections.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { docsLink } from '../../../utils/docs.ts'
import { ConnectionsPage } from './connections.tsx'

test('validates and reviews manifest fields before adding an account without a sender', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const records: ConnectionResource[] = []
  const authorization = { apiKey: 'fixture-key', apiSecret: 'fixture-secret', region: 'eu' }
  const requested: unknown[] = []
  const updated: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList(() => HttpResponse.json(records)),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'vonage',
          displayName: 'Vonage',
          description: 'Send SMS with your Vonage account.',
          documentationUrl: '',
          maturity: 'beta',
          categories: ['messaging', 'sms'],
          capabilities: ['smsSend'],
          setup: 'vonage',
          smsSendSchema: '',
          logoHash: '',
          accountSchema: JSON.stringify({
            type: 'object',
            required: ['apiKey', 'apiSecret', 'region'],
            properties: {
              apiKey: { type: 'string', title: 'API key', writeOnly: true },
              apiSecret: { type: 'string', title: 'API secret', writeOnly: true },
              region: {
                type: 'string',
                title: 'Account region',
                'x-i18n': { en: { description: 'The region of the account.' } },
                enum: ['eu', 'us'],
              },
            },
          }),
        },
      ],
    }),
    handleSiteConnectionsCreate(async ({ request }) => {
      requested.push(await request.json())
      const record = {
        id: testId(12),
        name: 'Test account',
        providerId: 'vonage',
        settingsVersion: 1,
        paused: false,
        managed: false,
        canChangeAuthorization: true,
        orderSubscriptionState: 'inactive' as const,
        canSetPause: true,
        canDelete: true,
      }
      records.push(record)
      return HttpResponse.json(record, { status: 201 })
    }),
    handleSiteConnectionsUpdate(async ({ request }) => {
      updated.push(await request.json())
      const edited = {
        id: testId(12),
        name: 'Renamed account',
        providerId: 'vonage',
        settingsVersion: 1,
        paused: false,
        managed: false,
        canChangeAuthorization: true,
        orderSubscriptionState: 'inactive' as const,
        canSetPause: true,
        canDelete: true,
      }
      records.splice(0, 1, edited)
      return HttpResponse.json(edited)
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectionsPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await expect.element(screen.getByText('No connections')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Browse catalog' }).click()
  const search = screen.getByRole('textbox', { name: 'Search catalog' })
  await search.fill('vonage')
  const connect = screen.getByRole('button', { name: 'Connect', exact: true })
  await connect.click()
  await screen.getByRole('button', { name: 'Back', exact: true }).click()
  await expect.element(search).toHaveValue('vonage')
  await connect.click()
  const dialog = screen.getByRole('dialog', { name: 'Vonage' })
  await expect.element(dialog).toBeVisible()
  await expectAccessible()
  await dialog.getByLabelText(/^Name/).fill('Test account')
  const key = dialog.getByLabelText(/^API key/)
  await expect.element(key).toHaveAttribute('type', 'password')
  await key.fill(authorization.apiKey)
  await dialog.getByLabelText(/^API secret/).fill(authorization.apiSecret)
  await dialog.getByRole('button', { name: 'Review' }).click()
  await expect.element(dialog.getByText('Check this setting')).toBeInTheDocument()
  expect(requested).toEqual([])

  const region = dialog.getByLabelText(/^Account region/)
  await expect.element(dialog.getByText('The region of the account.')).toBeVisible()
  await region.click()
  await screen.getByRole('option', { name: 'eu' }).click()
  await dialog.getByRole('button', { name: 'Review' }).click()
  await expect.element(dialog.getByText('Hidden').first()).toBeVisible()
  await expect.element(dialog.getByText(authorization.apiSecret)).not.toBeInTheDocument()
  expect(requested).toEqual([])

  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await expect
    .poll(() => requested)
    .toEqual([{ name: 'Test account', providerId: 'vonage', authorization }])
  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(screen.getByText('Test account')).toBeVisible()
  await expect.element(screen.getByText('Vonage', { exact: true })).toBeVisible()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit connection' }).click()
  const edit = screen.getByRole('dialog', { name: 'Edit connection' })
  await expect.element(edit.getByLabelText(/^API key/)).toHaveValue('')
  await expect
    .element(edit.getByText(/To use a different account, create a new connection/))
    .toBeVisible()
  await edit.getByLabelText(/^Name/).fill('Renamed account')
  await edit.getByRole('button', { name: 'Review' }).click()
  await edit.getByRole('button', { name: 'Save changes' }).click()
  await expect.poll(() => updated).toEqual([{ name: 'Renamed account', authorization: {} }])
  await expect.element(screen.getByText('Renamed account')).toBeVisible()
})

test('offers known values by name, takes another one and links to the setup guide', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const requested: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'ses',
          displayName: 'Amazon SES',
          description: 'Send email through Amazon SES.',
          documentationUrl: '',
          maturity: 'stable',
          categories: ['messaging', 'email'],
          capabilities: ['emailSend'],
          setup: 'ses',
          smsSendSchema: '',
          logoHash: '',
          accountSchema: JSON.stringify({
            type: 'object',
            required: ['region', 'port'],
            properties: {
              region: {
                type: 'string',
                title: 'Region',
                examples: ['eu-central-1', 'us-east-1'],
                'x-labels': {
                  'eu-central-1': 'Europe (Frankfurt)',
                  'us-east-1': 'US East (N. Virginia)',
                },
              },
              port: {
                type: 'string',
                title: 'Port',
                default: '587',
                enum: ['587', '465'],
                'x-labels': { '587': '587 (STARTTLS)', '465': '465 (TLS from the start)' },
              },
            },
          }),
        },
      ],
    }),
    handleSiteConnectionsCreate(async ({ request }) => {
      requested.push(await request.json())
      return HttpResponse.json(
        {
          id: testId(12),
          name: 'Newsletters',
          providerId: 'ses',
          settingsVersion: 1,
          paused: false,
          managed: false,
          canChangeAuthorization: true,
          orderSubscriptionState: 'inactive' as const,
          canSetPause: true,
          canDelete: true,
        },
        { status: 201 },
      )
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectionsPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'Browse catalog' }).click()
  await screen.getByRole('button', { name: 'Connect', exact: true }).first().click()
  const dialog = screen.getByRole('dialog', { name: 'Amazon SES' })
  await expect
    .element(dialog.getByRole('link', { name: 'How to connect Amazon SES' }))
    .toHaveAttribute('href', docsLink('integration-ses'))
  await dialog.getByLabelText(/^Name/).fill('Newsletters')
  await expect.element(dialog.getByLabelText(/^Port/)).toHaveValue('587 (STARTTLS)')

  const region = dialog.getByLabelText(/^Region/)
  await region.fill('frankfurt')
  await expect.element(screen.getByRole('option', { name: /N. Virginia/ })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: /Europe \(Frankfurt\)/ }).click()
  await expect.element(region).toHaveValue('eu-central-1')
  await expectAccessible()
  await region.fill('custom-region-9')
  await dialog.getByRole('button', { name: 'Review' }).click()
  await expect.element(dialog.getByText('587 (STARTTLS)')).toBeVisible()
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await expect
    .poll(() => requested)
    .toEqual([
      {
        name: 'Newsletters',
        providerId: 'ses',
        authorization: { region: 'custom-region-9', port: '587' },
      },
    ])
})

test('pauses an account and shows senders that block deletion', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connection: ConnectionResource = {
    id: testId(12),
    name: 'Shared account',
    providerId: 'vonage',
    settingsVersion: 1,
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    orderSubscriptionState: 'inactive' as const,
    canSetPause: true,
    canDelete: true,
  }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList(() => HttpResponse.json([connection])),
    handleSiteConnectionsSetPause(async ({ request }) => {
      expect(await request.json()).toEqual({ paused: true })
      connection.paused = true
      return HttpResponse.json(connection)
    }),
    handleSiteConnectionsDependencies({
      body: { orderSubscription: false, senders: [{ id: testId(13), name: 'Main number' }] },
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectionsPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const actions = screen.getByRole('button', { name: 'More actions' })
  await actions.click()
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  const impact = screen.getByRole('dialog', { name: 'Pause all uses' })
  await expect.element(impact.getByText('Main number')).toBeVisible()
  await impact.getByRole('button', { name: 'Pause all uses' }).click()
  await expect.element(screen.getByText('Paused', { exact: true })).toBeVisible()

  await actions.click()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const review = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(review.getByText('Main number')).toBeVisible()
  await expect
    .element(review.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('shows account access separately from a feature that needs setup', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({
      body: [
        {
          id: testId(12),
          name: 'Shared account',
          providerId: 'vonage',
          settingsVersion: 1,
          paused: false,
          managed: false,
          canChangeAuthorization: true,
          orderSubscriptionState: 'inactive' as const,
          canSetPause: true,
          canDelete: true,
        },
      ],
    }),
    handleSiteConnectionsCheck({
      body: {
        access: 'available',
        issue: '',
        permissions: [{ permission: 'accountBalanceRead', availability: 'available' }],
        features: [
          {
            capability: 'deliveryCallbacks',
            availability: 'unavailable',
            issue: 'setupRequired',
            hookState: 'setupRequired',
          },
        ],
        accountBalance: { currency: 'EUR', amount: 12.34 },
      },
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectionsPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(dialog.getByText('Account access')).toBeVisible()
  await expect.element(dialog.getByText('Delivery reports', { exact: true })).toBeVisible()
  await expect.element(dialog.getByText('€12.34')).toBeVisible()
  await expect
    .element(dialog.getByText('Finish setting up signed delivery callbacks.'))
    .toBeVisible()
})

test('discovers and filters a remote provider alongside other integration flows', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const logos: string[] = []
  worker.use(
    handleSiteConnectionsLogo(({ params }) => {
      logos.push(params.hash)
      return new HttpResponse(null, { status: 404 })
    }),
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'shopify',
          displayName: 'Shopify',
          description: '',
          documentationUrl: '',
          maturity: 'stable',
          categories: [],
          capabilities: [],
          setup: 'oauthNotConfigured',
          logoHash: 'a'.repeat(64),
          accountSchema: '',
          smsSendSchema: '',
        },
        {
          providerId: 'fixture-sms',
          displayName: 'Fixture SMS',
          description: 'Deliver text messages.',
          documentationUrl: 'https://example.com/sms',
          maturity: 'beta',
          categories: ['messaging', 'sms'],
          capabilities: ['smsSend'],
          setup: 'upgradeRequired',
          logoHash: '',
          accountSchema: '',
          smsSendSchema: '',
        },
        {
          providerId: 'example-cdp',
          displayName: 'Example CDP',
          description: '',
          documentationUrl: '',
          iconUrl: 'https://example.com/cdp.svg',
          logoHash: '',
          maturity: 'stable',
          categories: ['eventSources'],
          capabilities: ['eventSource'],
          setup: 'eventSource',
          accountSchema: '',
          smsSendSchema: '',
        },
        {
          providerId: 'smtp',
          displayName: 'SMTP',
          description: 'SMTP alone reports no delivery, bounce or complaint feedback.',
          documentationUrl: '',
          maturity: 'stable',
          categories: ['messaging', 'email', 'eventSources'],
          capabilities: ['emailSend', 'eventSource'],
          eventSourceAvailable: true,
          setup: 'smtp',
          logoHash: '',
          accountSchema: '',
          smsSendSchema: '',
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectionsPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'Browse catalog' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Browse catalog' })
  await expect.element(dialog.getByRole('heading', { name: 'Example CDP' })).toBeVisible()
  await expect.element(dialog.getByRole('heading', { name: 'Webhooks' })).toBeVisible()

  await dialog.getByRole('textbox', { name: 'Search catalog' }).fill('shopify')
  await expect
    .element(dialog.getByRole('link', { name: 'Documentation' }))
    .toHaveAttribute('href', docsLink('integration-shopify'))
  await expect.element(dialog.getByRole('button', { name: 'Connect', exact: true })).toBeDisabled()
  await expect.poll(() => logos).toContain('a'.repeat(64))
  const reason = 'Ask the Instance operator to configure the Shopify app.'
  await dialog.getByRole('button', { name: reason }).hover()
  await expect.element(screen.getByRole('tooltip')).toHaveTextContent(reason)

  await dialog.getByRole('textbox', { name: 'Search catalog' }).fill('fixture')
  await expect.element(dialog.getByRole('heading', { name: 'Fixture SMS' })).toBeVisible()
  await expect.element(dialog.getByText('Beta', { exact: true })).toBeVisible()
  await expect.element(dialog.getByText('Send SMS', { exact: true })).toBeVisible()
  await expect
    .element(dialog.getByRole('link', { name: 'Documentation' }))
    .toHaveAttribute('href', 'https://example.com/sms')
  await expect
    .element(dialog.getByText('This provider requires a newer version of Sphericon.'))
    .toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'Connect', exact: true }))
    .not.toBeInTheDocument()

  await dialog.getByRole('textbox', { name: 'Search catalog' }).fill('smtp')
  await expect
    .element(dialog.getByRole('link', { name: 'Documentation' }))
    .toHaveAttribute('href', docsLink('integration-smtp'))
  await expect
    .element(dialog.getByText('SMTP alone reports no delivery, bounce or complaint feedback.'))
    .toBeVisible()
  await expect
    .element(dialog.getByRole('link', { name: 'Configure' }))
    .toHaveAttribute('href', `/workspaces/${workspace.id}/settings/email`)
  await expect
    .element(dialog.getByRole('link', { name: 'Customer data platforms' }))
    .toHaveAttribute('href', `/workspaces/${workspace.id}/settings/tracking/sources`)

  await expect.element(dialog.getByText('Stable', { exact: true })).not.toBeInTheDocument()
  await dialog.getByRole('textbox', { name: 'Search catalog' }).fill('')
  await dialog.getByLabelText('Categories').click()
  await screen.getByRole('option', { name: 'Messaging', exact: true }).click()
  await screen.getByRole('option', { name: 'SMS', exact: true }).click()
  await expect.element(dialog.getByRole('heading', { name: 'Fixture SMS' })).toBeVisible()
  await expect.element(dialog.getByRole('heading', { name: 'Example CDP' })).not.toBeInTheDocument()
})

test('opens credential replacement when account access has been revoked', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connection = {
    id: testId(12),
    name: 'Shared account',
    providerId: 'vonage',
    settingsVersion: 1,
    paused: true,
    managed: false,
    canChangeAuthorization: true,
    orderSubscriptionState: 'inactive' as const,
    canSetPause: true,
    canDelete: true,
  }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [connection] }),
    handleSiteConnectionsCatalog({ body: [] }),
    handleSiteConnectionsCheck({
      body: {
        access: 'unavailable',
        issue: 'invalidCredentials',
        permissions: [],
        features: [],
      },
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectionsPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const check = screen.getByRole('dialog', { name: 'Test connection' })
  await check.getByRole('button', { name: 'Replace credentials' }).click()
  await expect.element(check).not.toBeInTheDocument()
  const edit = screen.getByRole('dialog', { name: 'Edit connection' })
  await expect.element(edit.getByLabelText(/^Name/)).toHaveValue(connection.name)
})

test('shows operator management and only permits the controls granted to the workspace', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connection: ConnectionResource = {
    id: testId(12),
    name: 'Approved sender account',
    providerId: 'vonage',
    settingsVersion: 1,
    paused: false,
    managed: true,
    canChangeAuthorization: false,
    orderSubscriptionState: 'inactive' as const,
    canSetPause: false,
    canDelete: false,
  }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [connection] }),
    handleSiteConnectionsCatalog({ body: [] }),
    handleSiteConnectionsDependencies({ body: { orderSubscription: false, senders: [] } }),
  )
  const { screen } = await renderWithRouter(
    <ConnectionsPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )

  await expect.element(screen.getByText('Operator-managed')).toBeVisible()
  const actions = screen.getByRole('button', { name: 'More actions' })
  await actions.click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Pause all uses' }))
    .not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const review = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(review.getByText('Approved sender account')).toBeVisible()
  await expect
    .element(review.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('previews a store field selection before activating and running the customer import', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage', 'contacts:import'] })
  const saved: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({
      body: [
        {
          id: testId(12),
          name: 'Customer store',
          providerId: 'shopify',
          settingsVersion: 1,
          paused: false,
          managed: false,
          canChangeAuthorization: true,
          orderSubscriptionState: 'inactive' as const,
          canSetPause: true,
          canDelete: true,
        },
      ],
    }),
    handleSiteConnectionsPreviewCustomerImport({
      body: {
        settings: { mode: 'disabled', fields: [] },
        fields: [
          { key: 'email', example: 'ada@example.com' },
          { key: 'shopify.custom.loyalty', example: 'gold' },
        ],
        nextPageToken: '',
      },
    }),
    handleSiteConnectionsSetCustomerImport(async ({ request }) => {
      saved.push(await request.json())
      return new HttpResponse(null, { status: 204 })
    }),
    handleSiteConnectionsRunCustomerImport({
      body: { created: 1, updated: 0, skipped: 0, nextPageToken: '' },
    }),
  )
  const { screen } = await renderWithRouter(
    <ConnectionsPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Customer import' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Customer import' })
  await dialog.getByRole('button', { name: 'Preview store fields' }).click()
  await expect.element(dialog.getByText('gold', { exact: true })).toBeVisible()
  await expectAccessible()
  const run = dialog.getByRole('button', { name: 'Run customer import' })
  await expect.element(run).toBeDisabled()
  await dialog.getByRole('radio', { name: 'Include selected fields' }).click()
  await dialog.getByRole('checkbox', { name: 'shopify.custom.loyalty' }).click()
  await dialog.getByRole('button', { name: 'Save import settings' }).click()
  await expect.poll(() => saved).toEqual([{ mode: 'manual', fields: ['shopify.custom.loyalty'] }])
  await run.click()
  await expect.element(screen.getByText('Created 1, updated 0, skipped 0.')).toBeVisible()
})
