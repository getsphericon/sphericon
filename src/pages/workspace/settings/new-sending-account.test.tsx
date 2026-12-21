import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  ConnectionResource,
  SiteCreateConnectionInput,
  PreviewSenderOptionsInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsListMockHandler,
  getSiteConnectionsCatalogMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsCreateUrl,
  getSiteConnectionsPreviewSenderOptionsUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  siteProvider,
  noProviderLimit,
  standing,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { NewSendingAccountPage } from './new-sending-account.tsx'

const object = (required: string[], properties: Record<string, unknown>) =>
  JSON.stringify({ type: 'object', required, properties, additionalProperties: false })

const workspace = workspacePayload({ permissions: ['integrations:manage'] })

const created: ConnectionResource = {
  id: testId(12),
  name: 'Fixture Sender',
  providerId: 'fixture-sender',
  settingsVersion: 1,
  paused: false,
  managed: false,
  canChangeAuthorization: true,
  orderSubscriptionState: 'inactive',
  ...noProviderLimit(),
  standing: standing(),
  canSetPause: true,
  canDelete: true,
}

// A made-up Provider the console has never heard of: its account schema and its use schema are all
// it is described by (ADR 0319).
const madeUp = siteProvider({
  providerId: 'fixture-sender',
  displayName: 'Fixture Sender',
  description: 'A made-up Provider.',
  setup: 'accountSchema',
  categories: ['email'],
  capabilities: ['emailSend'],
  accountSchema: object(['apiKey'], { apiKey: { type: 'string', title: 'API key' } }),
  useSchemas: { emailSend: object(['from'], { from: { type: 'string', title: 'From address' } }) },
  accountNoun: 'workspace',
  accountNounPlural: 'workspaces',
})

beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([madeUp]),
  )
})

async function render(providerId: string) {
  return renderWithRouter(
    <NewSendingAccountPage />,
    routeMount(Route, { workspaceId: workspace.id, providerId }),
  )
}

test('walks the two steps of an account of any Provider, goes back to the access when it is refused and lands on the account', async () => {
  const bodies: unknown[] = []
  const refusals = [
    siteRefusal(400, { fields: { 'authorization.apiKey': 'The key is not accepted' } }),
    HttpResponse.json(created, { status: 201 }),
  ]
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateConnectionInput>(
      getSiteConnectionsCreateUrl(':workspaceId'),
      async ({ request }) => {
        bodies.push(await request.json())
        return refusals[bodies.length - 1]
      },
    ),
  )
  const { screen, router } = await render('fixture-sender')
  await expect.element(screen.getByRole('heading', { level: 1, name: 'Add account' })).toBeVisible()
  await expectAccessible()

  // Next checks the first step in the browser, and the second step is not shown yet.
  await expect.element(screen.getByLabelText(/^From address/)).not.toBeVisible()
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect.element(screen.getByText('API key is required. Fill it in.')).toBeVisible()
  await expect.element(screen.getByLabelText(/^From address/)).not.toBeVisible()
  expect(bodies).toEqual([])

  await screen.getByLabelText(/^API key/).fill('wrong-key')
  await screen.getByRole('button', { name: 'Next' }).click()
  await screen.getByLabelText(/^From address/).fill('hello@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()

  // The refusal comes back to the access, with the error on its field.
  await expect.element(screen.getByText('The key is not accepted')).toBeVisible()
  await expect.element(screen.getByLabelText(/^From address/)).not.toBeVisible()
  expect(bodies).toEqual([
    {
      name: 'Fixture Sender',
      providerId: 'fixture-sender',
      authorization: { apiKey: 'wrong-key' },
      sender: {
        name: '',
        isDefault: false,
        config: {
          kind: 'generic',
          providerId: 'fixture-sender',
          channel: 'email',
          values: { from: 'hello@example.com' },
        },
      },
    },
  ])

  await screen.getByLabelText(/^API key/).fill('right-key')
  await screen.getByRole('button', { name: 'Next' }).click()
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      `/workspaces/${workspace.id}/settings/sending-providers/fixture-sender/accounts/${created.id}`,
    )
  expect(bodies.at(-1)).toMatchObject({ authorization: { apiKey: 'right-key' } })
})

test('shows a refusal of the sender at its field in the second step', async () => {
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateConnectionInput>(
      getSiteConnectionsCreateUrl(':workspaceId'),
      () =>
        siteRefusal(400, {
          fields: { 'sender.config.values.from': 'The address is not one of the account' },
        }),
    ),
  )
  const { screen } = await render('fixture-sender')
  await screen.getByLabelText(/^API key/).fill('key')
  await screen.getByRole('button', { name: 'Next' }).click()
  await screen.getByLabelText(/^From address/).fill('hello@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.element(screen.getByText('The address is not one of the account')).toBeVisible()
  await expect.element(screen.getByLabelText(/^From address/)).toBeVisible()
})

test('looks the sender choices up with the access of the first step and saves nothing', async () => {
  const lookups: unknown[] = []
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...madeUp,
        useSchemas: {
          emailSend: object(['from'], {
            from: {
              type: 'string',
              title: 'Sender',
              'x-options': { source: 'senders', dependsOn: [], exclusive: false },
            },
          }),
        },
      },
    ]),
    http.post<{ workspaceId: string }, PreviewSenderOptionsInput>(
      getSiteConnectionsPreviewSenderOptionsUrl(':workspaceId'),
      async ({ request }) => {
        lookups.push(await request.json())
        return HttpResponse.json({
          options: [{ value: 'hello@example.com', label: 'Hello' }],
          nextPageToken: '',
        })
      },
    ),
  )
  const { screen } = await render('fixture-sender')
  await screen.getByLabelText(/^API key/).fill('the-key')
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect
    .poll(() => lookups)
    .toContainEqual({
      providerId: 'fixture-sender',
      authorization: { apiKey: 'the-key' },
      lookup: { dependencies: {}, search: '', pageToken: '' },
    })
  await expect.element(screen.getByRole('combobox', { name: /^Sender/ })).toBeVisible()
})

test('links to the setup guide of the Provider the account is for', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...madeUp,
        displayName: 'Example Mail',
        documentationUrl: 'https://docs.example.com/example-mail',
        setup: 'accountSchema',
      },
    ]),
  )
  const { screen } = await render(madeUp.providerId)
  await expect
    .element(screen.getByRole('link', { name: 'How to connect Example Mail' }))
    .toHaveAttribute('href', 'https://docs.example.com/example-mail')
})
