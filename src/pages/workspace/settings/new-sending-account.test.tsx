import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCreate,
  handleSiteConnectionsList,
  handleSiteConnectionsPreviewSenderOptions,
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { ConnectionResource } from '../../../generated/site/types.gen.ts'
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
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteConnectionsCatalog({ body: [madeUp] }),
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
    HttpResponse.json(
      {
        code: 'invalid_request',
        status: 400,
        title: 'Bad Request',
        detail: 'check the apiKey',
        errors: [
          {
            pointer: '/authorization/apiKey',
            code: 'invalid_value',
            detail: 'The key is not accepted',
          },
        ],
      },
      { status: 400 },
    ),
    HttpResponse.json(created, { status: 201 }),
  ]
  worker.use(
    handleSiteConnectionsCreate(async ({ request }) => {
      bodies.push(await request.json())
      return refusals[bodies.length - 1]
    }),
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
    handleSiteConnectionsCreate(() =>
      HttpResponse.json(
        {
          code: 'invalid_request',
          status: 400,
          title: 'Bad Request',
          detail: 'check the sender',
          errors: [
            {
              pointer: '/sender/config/values/from',
              code: 'invalid_value',
              detail: 'The address is not one of the account',
            },
          ],
        },
        { status: 400 },
      ),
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
    handleSiteConnectionsCatalog({
      body: [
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
      ],
    }),
    handleSiteConnectionsPreviewSenderOptions(async ({ request }) => {
      lookups.push(await request.json())
      return HttpResponse.json({
        options: [{ value: 'hello@example.com', label: 'Hello' }],
        nextPageToken: '',
      })
    }),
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
    handleSiteConnectionsCatalog({
      body: [
        {
          ...madeUp,
          displayName: 'Example Mail',
          documentationUrl: 'https://docs.example.com/example-mail',
          setup: 'accountSchema',
        },
      ],
    }),
  )
  const { screen } = await render(madeUp.providerId)
  await expect
    .element(screen.getByRole('link', { name: 'How to connect Example Mail' }))
    .toHaveAttribute('href', 'https://docs.example.com/example-mail')
})
