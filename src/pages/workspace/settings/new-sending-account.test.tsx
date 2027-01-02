import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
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
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { answerOf, inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { siteProvider, workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, routePath } from '../../../test/routeMount.ts'
import { connection, object } from '../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { NewSendingAccountPage } from './new-sending-account.tsx'

const workspace = workspacePayload({ permissions: ['integrations:manage'] })

const created = connection(12, 'fixture-sender', { name: 'Fixture Sender' })

// A made-up Provider the frontend has never heard of: its account schema and its use schema are all
// it is described by (ADR 0319).
const madeUp = siteProvider({
  providerId: 'fixture-sender',
  displayName: 'Fixture Sender',
  description: 'A made-up Provider.',
  setup: 'accountSchema',
  categories: [{ id: 'email', title: 'Email' }],
  capabilities: ['emailSend'],
  accountSchema: object(['apiKey'], {
    apiKey: { type: 'string', title: 'API key', writeOnly: true },
  }),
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
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateConnectionInput>(
      getSiteConnectionsCreateUrl(':workspaceId'),
      recording(
        bodies,
        inTurn(
          () =>
            siteRefusal(400, {
              fields: { 'authorization.secrets.apiKey': 'The key is not accepted' },
            }),
          () => HttpResponse.json(created, { status: 201 }),
        ),
      ),
    ),
  )
  const { screen, router } = await render('fixture-sender')
  await expect
    .element(screen.getByRole('heading', { level: 1, name: 'Add workspace' }))
    .toBeVisible()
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
      authorization: { values: {}, secrets: { apiKey: 'wrong-key' } },
      sender: {
        name: '',
        isDefault: false,
        config: {
          kind: 'generic',
          providerId: 'fixture-sender',
          channel: 'email',
          values: { from: 'hello@example.com' },
          secrets: {},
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
      routePath(accountRoute, {
        workspaceId: workspace.id,
        providerId: 'fixture-sender',
        accountId: created.id,
      }),
    )
  expect(bodies.at(-1)).toMatchObject({ authorization: { secrets: { apiKey: 'right-key' } } })
})

test('recovers from an unavailable directory and selects from the current sender choices', async () => {
  const lookups: unknown[] = []
  const saved: unknown[] = []
  const oldResponse = Promise.withResolvers<null>()
  const catalogEntry = {
    ...madeUp,
    accountSchema: `{
      "type": "object", "additionalProperties": false, "required": ["passphrase"],
      "properties": {
        "passphrase": { "type": "string", "title": "Directory key", "writeOnly": true },
        "comment": { "type": "string", "title": "Directory label" }
      },
      "if": { "properties": { "passphrase": { "const": "directory-key" } } },
      "then": { "required": ["comment"] }
    }`,
    useSchemas: {
      emailSend: `{
        "type": "object", "additionalProperties": false, "required": ["territory", "mailbox"],
        "x-identity": ["mailbox"],
        "properties": {
          "territory": { "type": "string", "title": "Territory", "enum": ["North", "South"] },
          "mailbox": { "type": "string", "title": "Directory mailbox",
            "x-options": { "source": "directory", "dependsOn": ["territory"] }
          },
          "desk": { "type": "string", "title": "Desk label" }
        },
        "if": { "required": ["territory"], "properties": { "territory": { "const": "North" } } },
        "then": { "required": ["desk"] }
      }`,
    },
  }
  const pages = new Map<string, () => Response | Promise<Response>>([
    [
      JSON.stringify(['North', '', '']),
      () =>
        HttpResponse.json({
          options: [{ value: 'news@example.com', label: 'News' }],
          nextPageToken: 'next',
        }),
    ],
    [
      JSON.stringify(['North', '', 'next']),
      () =>
        HttpResponse.json({
          options: [{ value: 'updates@example.com', label: 'Updates' }],
          nextPageToken: '',
        }),
    ],
    [
      JSON.stringify(['North', 'late', '']),
      async () => {
        await oldResponse.promise
        return HttpResponse.json({
          options: [{ value: 'old@example.com', label: 'Old North choice' }],
          nextPageToken: 'old-page',
        })
      },
    ],
    [
      JSON.stringify(['South', '', '']),
      () =>
        HttpResponse.json({
          options: [{ value: 'south@example.com', label: 'South Mail' }],
          nextPageToken: '',
        }),
    ],
    [
      JSON.stringify(['South', 'missing', '']),
      () => HttpResponse.json({ options: [], nextPageToken: '' }),
    ],
    [
      JSON.stringify(['South', 'offline', '']),
      () => siteRefusal(503, { fields: {}, form: 'Service unavailable' }),
    ],
  ])
  worker.use(
    getSiteConnectionsCatalogMockHandler([catalogEntry]),
    http.post<{ workspaceId: string }, PreviewSenderOptionsInput>(
      getSiteConnectionsPreviewSenderOptionsUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        lookups.push(body)
        const { dependencies, pageToken, search } = body.lookup
        return answerOf(pages, JSON.stringify([dependencies?.['territory'], search, pageToken]))()
      },
    ),
    http.post<{ workspaceId: string }, SiteCreateConnectionInput>(
      getSiteConnectionsCreateUrl(':workspaceId'),
      recording(saved, created, 201),
    ),
  )
  const { screen } = await render(madeUp.providerId)
  // The browser must not put the person's own password in a Provider's secret.
  await expect
    .element(screen.getByLabelText(/^Directory key/))
    .toHaveAttribute('autocomplete', 'new-password')
  await screen.getByLabelText(/^Directory key/).fill('directory-key')
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect.element(screen.getByText(/Directory label is required/)).toBeVisible()
  await screen.getByLabelText(/^Directory label/).fill('Newsroom')
  await screen.getByRole('button', { name: 'Next' }).click()
  const territory = screen.getByRole('combobox', { name: /^Territory/ })
  const mailbox = screen.getByRole('combobox', { name: /^Directory mailbox/ })
  const search = screen.getByRole('textbox', { name: 'Search senders' })
  const more = screen.getByRole('button', { name: 'Load more senders' })
  await territory.click()
  await screen.getByRole('option', { name: 'North' }).click()
  await expect
    .poll(() => lookups)
    .toContainEqual({
      providerId: madeUp.providerId,
      authorization: {
        values: { comment: 'Newsroom' },
        secrets: { passphrase: 'directory-key' },
      },
      lookup: {
        channel: 'email',
        field: 'mailbox',
        dependencies: { territory: 'North' },
        search: '',
        pageToken: '',
      },
    })
  await more.click()
  await mailbox.click()
  await screen.getByRole('option', { name: 'Updates' }).click()
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.element(screen.getByText(/Desk label is required/)).toBeVisible()
  expect(saved).toEqual([])
  await screen.getByLabelText(/^Desk label/).fill('Visitor desk')
  await search.fill('late')
  await expect
    .poll(() => lookups)
    .toContainEqual(
      expect.objectContaining({ lookup: expect.objectContaining({ search: 'late' }) }),
    )
  await territory.click()
  await screen.getByRole('option', { name: 'South' }).click()
  oldResponse.resolve(null)
  await expect.element(search).toHaveValue('')
  await expect.element(mailbox).toHaveValue('')
  await expect.element(more).not.toBeInTheDocument()
  await search.fill('missing')
  await mailbox.click()
  await expect.element(screen.getByText('No matching senders')).toBeVisible()
  await search.fill('offline')
  await expect.element(screen.getByText('Could not load available senders')).toBeVisible()
  await expect.element(screen.getByLabelText(/^Desk label/)).toHaveValue('Visitor desk')
  await search.fill('')
  await mailbox.click()
  await expect
    .element(screen.getByRole('option', { name: 'Old North choice' }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'South Mail' }).click()
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect
    .poll(() => saved)
    .toMatchObject([
      {
        authorization: {
          values: { comment: 'Newsroom' },
          secrets: { passphrase: 'directory-key' },
        },
        sender: {
          config: {
            channel: 'email',
            values: {
              territory: 'South',
              mailbox: 'south@example.com',
              desk: 'Visitor desk',
            },
          },
        },
      },
    ])
})
