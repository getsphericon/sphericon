import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteWebhookEndpointResource,
  CreateWebhookInput,
  SiteUpdateWebhookInput,
  TestWebhookInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../generated/site-orval/site-audit/site-audit.ts'
import { getSiteEventsActionsMockHandler } from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteWebhooksListMockHandler } from '../../generated/site-orval/site-webhooks/site-webhooks.msw.ts'
import {
  getSiteWebhooksListUrl,
  getSiteWebhooksCreateUrl,
  getSiteWebhooksUpdateUrl,
  getSiteWebhookSecretRotationsCreateUrl,
  getSiteWebhooksTestUrl,
  getSiteWebhooksDeleteUrl,
} from '../../generated/site-orval/site-webhooks/site-webhooks.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as webhooksRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route as newWebhookRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks/new.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { eventActions, testId, TIMESTAMPS, workspace } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { WebhooksPage } from './settings/webhooks.tsx'
import { NewWebhookModal } from './WebhooksSection.tsx'

const WORKSPACE_ID = '101'
const mount = {
  ...routeMount(webhooksRoute, { workspaceId: WORKSPACE_ID }),
  destinations: [{ route: newWebhookRoute, ui: <NewWebhookModal /> }],
}
const LIST = `/workspaces/${WORKSPACE_ID}/settings/webhooks`
const NEW = `${LIST}/new`

function endpoint(over: Partial<SiteWebhookEndpointResource> = {}): SiteWebhookEndpointResource {
  return {
    id: testId(1),
    url: 'https://example.com/hook',
    secret: 'whsec_1',
    eventTypes: [],
    enabled: true,
    revision: 1,
    ...TIMESTAMPS,
    ...over,
  }
}

const list = (items: SiteWebhookEndpointResource[]) =>
  getSiteWebhooksListMockHandler({
    items,
    page: 1,
    pageSize: 20,
    totalItems: items.length,
    totalPages: 1,
  })

// Without a license the change-history link probes the Audit log and hides itself.
beforeEach(() => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    getSiteEventsActionsMockHandler(eventActions([])),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['webhooks:manage'] })]),
  )
})

test('distinguishes all events from the selected events of a disabled endpoint', async () => {
  worker.use(
    list([
      endpoint(),
      endpoint({
        id: testId(2),
        url: 'https://example.com/b',
        eventTypes: [
          { kind: 'system', action: 'email.opened' },
          { kind: 'system', action: 'message.clicked' },
        ],
        enabled: false,
      }),
    ]),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await expect.element(screen.getByText('https://example.com/hook')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('All events', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Disabled', { exact: true })).toBeInTheDocument()
  await screen.getByRole('button', { name: '2 events' }).hover()
  await expect.element(screen.getByText('Opened an email')).toBeVisible()
  await expect.element(screen.getByText('Clicked a link in a message')).toBeVisible()
})

test('pages and searches the endpoints through the route', async () => {
  const first = endpoint()
  const second = endpoint({ id: testId(2), url: 'https://example.com/second' })
  const requests: string[] = []
  const lists = new Map([
    ['1|', { items: [first], page: 1, pageSize: 1, totalItems: 2, totalPages: 2 }],
    ['2|', { items: [second], page: 2, pageSize: 1, totalItems: 2, totalPages: 2 }],
    ['1|second', { items: [second], page: 1, pageSize: 1, totalItems: 1, totalPages: 1 }],
  ])
  worker.use(
    http.get<{ workspaceId: string }>(getSiteWebhooksListUrl(':workspaceId'), ({ request }) => {
      const params = new URL(request.url).searchParams
      const key = `${params.get('page')}|${params.get('search') ?? ''}`
      requests.push(key)
      return HttpResponse.json(answerOf(lists, key))
    }),
  )
  const { screen, router } = await renderWithRouter(<WebhooksPage />, mount)

  await expect.element(screen.getByText(first.url)).toBeVisible()
  await screen.getByRole('button', { name: 'Next page' }).click()
  await expect.element(screen.getByText(second.url)).toBeVisible()
  expect(router.state.location.search).toMatchObject({ page: 2 })

  await screen.getByRole('textbox', { name: 'Search by URL' }).fill('second')
  await expect.poll(() => requests).toContain('1|second')
  expect(router.state.location.search).toEqual({ search: 'second' })
})

test('opens the webhook detail from the row and offers a native link', async () => {
  const record = endpoint()
  worker.use(list([record]))
  const { router, screen } = await renderWithRouter(<WebhooksPage />, mount)
  const path = `/workspaces/${WORKSPACE_ID}/settings/webhooks/${record.id}`
  await expect.element(screen.getByRole('link', { name: record.url })).toHaveAttribute('href', path)
  await screen.getByText('All events', { exact: true }).click()
  await expect.poll(() => router.state.location.pathname).toBe(path)
})

test('lists a failing endpoint with its last error', async () => {
  worker.use(
    list([
      endpoint({
        failure: {
          consecutiveFailures: 7,
          since: '2026-01-01T00:00:00Z',
          lastFailureAt: '2026-01-02T00:00:00Z',
          kind: 'http_status',
          status: 503,
        },
      }),
    ]),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await expect.element(screen.getByText(/HTTP 503: 7 deliveries failed/)).not.toBeInTheDocument()
  await expect.element(screen.getByText('Enabled', { exact: true })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Failing' }).click()

  await expect.element(screen.getByText(/HTTP 503: 7 deliveries failed/)).toBeInTheDocument()
})

test('shows an endpoint turned off for failing with its last error', async () => {
  worker.use(
    list([
      endpoint({
        enabled: false,
        disabledReason: 'persistent_failure',
        failure: {
          consecutiveFailures: 3,
          since: '2026-01-01T00:00:00Z',
          lastFailureAt: '2026-01-02T00:00:00Z',
          kind: 'timeout',
        },
      }),
    ]),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await expect.element(screen.getByText('Failing', { exact: true })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Disabled' }).click()

  await expect
    .element(screen.getByText('Turned off after failing for too long'))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/Timed out: 3 deliveries failed/)).toBeInTheDocument()
})

test('Add leads to the address of a new endpoint, and closing returns to the list as it was searched', async () => {
  worker.use(list([endpoint()]))
  const { screen, router } = await renderWithRouter(<WebhooksPage />, {
    ...mount,
    initialPath: `${LIST}?search=example&page=2`,
  })

  await screen.getByRole('link', { name: 'Add endpoint' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add endpoint' })
  await expect.element(dialog).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)

  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
  expect(router.state.location.search).toEqual({ search: 'example', page: 2 })
})

test('the address opens the form of a new endpoint', async () => {
  worker.use(list([]))
  const { screen } = await renderWithRouter(<WebhooksPage />, { ...mount, initialPath: NEW })

  const dialog = screen.getByRole('dialog', { name: 'Add endpoint' })
  await expect.element(dialog.getByLabelText(/^Endpoint URL/)).toHaveValue('')
})

test('tells a member without the permission so at the address of a new endpoint', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]), list([]))
  const { screen } = await renderWithRouter(<WebhooksPage />, { ...mount, initialPath: NEW })

  const dialog = screen.getByRole('dialog', { name: 'Add endpoint' })
  await expect
    .element(dialog.getByText('An Owner or Admin of this Workspace can give it', { exact: false }))
    .toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('creates an endpoint from the form', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([]),
    http.post<{ workspaceId: string }, CreateWebhookInput>(
      getSiteWebhooksCreateUrl(':workspaceId'),
      recording(bodies, endpoint(), 201),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('link', { name: 'Add endpoint' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Endpoint URL/).fill('  https://example.com/new  ')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Add endpoint' }).click()

  // The URL goes as typed: the server trims it.
  await expect.poll(() => bodies).toEqual([{ url: '  https://example.com/new  ', eventTypes: [] }])
})

test('subscribes to complaints before any events have occurred', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([]),
    http.post<{ workspaceId: string }, CreateWebhookInput>(
      getSiteWebhooksCreateUrl(':workspaceId'),
      recording(bodies, endpoint(), 201),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('link', { name: 'Add endpoint' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Endpoint URL/).fill('https://example.com/complaints')
  await dialog.getByLabelText('Events', { exact: true }).fill('email.complained')
  await screen.getByRole('option', { name: /email.complained/i }).click()
  await dialog.getByLabelText(/^Endpoint URL/).click()
  await dialog.getByRole('button', { name: 'Add endpoint' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        url: 'https://example.com/complaints',
        eventTypes: [{ kind: 'system', action: 'email.complained' }],
      },
    ])
})

test('toggles an endpoint off', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([endpoint({ eventTypes: [{ kind: 'system', action: 'email.opened' }] })]),
    http.put<{ workspaceId: string; webhookId: string }, SiteUpdateWebhookInput>(
      getSiteWebhooksUpdateUrl(':workspaceId', ':webhookId'),
      recording(bodies, endpoint({ enabled: false })),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Disable' }).click()

  await expect.poll(() => bodies).toEqual([{ enabled: false }])
})

test('rotates the secret after confirmation', async () => {
  let regenerated = false
  worker.use(
    list([endpoint()]),
    http.post<{ workspaceId: string; webhookId: string }>(
      getSiteWebhookSecretRotationsCreateUrl(':workspaceId', ':webhookId'),
      () => {
        regenerated = true
        return HttpResponse.json(
          {
            startedAt: '2026-12-10T09:00:00Z',
            previousSecretExpiresAt: '2026-12-11T09:00:00Z',
            webhook: endpoint({ secret: 'whsec_2' }),
          },
          { status: 201 },
        )
      },
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Rotate secret' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Rotate secret' }).click()

  await expect.poll(() => regenerated).toBe(true)
})

test('sends the subscribed complaint sample and shows what the receiver answered', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([endpoint({ eventTypes: [{ kind: 'system', action: 'email.complained' }] })]),
    http.post<{ workspaceId: string; webhookId: string }, TestWebhookInput>(
      getSiteWebhooksTestUrl(':workspaceId', ':webhookId'),
      recording(bodies, { delivered: false, kind: 'http_status', status: 410 }),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Send test event' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Send' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ eventType: { kind: 'system', action: 'email.complained' } }])
  await expect.element(screen.getByText('Not delivered: HTTP 410')).toBeInTheDocument()
  await expectAccessible()
})

test('keeps a comma in the configured customer action when sending a sample', async () => {
  const bodies: unknown[] = []
  const eventType = { kind: 'customer' as const, action: 'cart updated, checkout opened' }
  worker.use(
    list([endpoint({ eventTypes: [eventType] })]),
    http.post<{ workspaceId: string; webhookId: string }, TestWebhookInput>(
      getSiteWebhooksTestUrl(':workspaceId', ':webhookId'),
      recording(bodies, { delivered: true, status: 204 }),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Send test event' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Send' }).click()

  await expect.poll(() => bodies).toEqual([{ eventType }])
})

// The test event is a small form of its own: a refusal of the event type shows under it.
test('shows a refusal of the test event type under it', async () => {
  worker.use(
    list([endpoint()]),
    http.post<{ workspaceId: string; webhookId: string }, TestWebhookInput>(
      getSiteWebhooksTestUrl(':workspaceId', ':webhookId'),
      () => siteRefusal(400, { fields: { eventType: 'no sample exists for this event' } }),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Send test event' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Send' }).click()

  await expect
    .element(screen.getByRole('dialog').getByRole('combobox', { name: 'Event type' }))
    .toHaveAccessibleDescription('no sample exists for this event')
})

test('says a delivered test event was delivered, with what the receiver answered', async () => {
  worker.use(
    list([endpoint()]),
    http.post<{ workspaceId: string; webhookId: string }, TestWebhookInput>(
      getSiteWebhooksTestUrl(':workspaceId', ':webhookId'),
      () => HttpResponse.json({ delivered: true, status: 204 }),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Send test event' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Send' }).click()

  await expect
    .element(screen.getByText('Delivered: the receiver answered HTTP 204'))
    .toBeInTheDocument()
})

test('deletes an endpoint after confirmation', async () => {
  let deleted = false
  worker.use(
    list([endpoint()]),
    http.delete<{ workspaceId: string; webhookId: string }>(
      getSiteWebhooksDeleteUrl(':workspaceId', ':webhookId'),
      () => {
        deleted = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog
    .getByLabelText('Type https://example.com/hook to confirm')
    .fill('https://example.com/hook')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toBe(true)
})

test('reports a create failure', async () => {
  worker.use(
    list([]),
    http.post<{ workspaceId: string }, CreateWebhookInput>(
      getSiteWebhooksCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: {}, form: 'url must be https' }),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('link', { name: 'Add endpoint' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Endpoint URL/).fill('http://x.test')
  await dialog.getByRole('button', { name: 'Add endpoint' }).click()

  await expect.element(screen.getByText('Failed to create webhook')).toBeInTheDocument()
})

test('a success that arrives after the person left does not pull them back', async () => {
  worker.use(list([]))
  const gate = requestGate()
  worker.use(
    http.post(getSiteWebhooksCreateUrl(WORKSPACE_ID), async () => {
      await gate.hold()
      return HttpResponse.json(endpoint(), { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderWithRouter(<WebhooksPage />, {
    ...mount,
    initialPath: NEW,
  })
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Endpoint URL/).fill('https://example.com/hook')
  await dialog.getByRole('button', { name: 'Add endpoint' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})

test('the empty list offers Add endpoint at its address', async () => {
  worker.use(list([]))
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)
  await expect.element(screen.getByText('No webhook endpoints yet')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add endpoint' })
  await expect.element(links.last()).toHaveAttribute('href', NEW)
  expect(links.first().element()).not.toBe(links.last().element())
})
