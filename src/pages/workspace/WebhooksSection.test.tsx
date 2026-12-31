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
import { getSiteTokensListMockHandler } from '../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import { getSiteUserGetMeQueryKey } from '../../generated/site-orval/site-user/site-user.ts'
import { getSiteWebhooksListMockHandler } from '../../generated/site-orval/site-webhooks/site-webhooks.msw.ts'
import {
  getSiteWebhooksCreateUrl,
  getSiteWebhooksUpdateUrl,
  getSiteWebhookSecretRotationsCreateUrl,
  getSiteWebhooksTestUrl,
  getSiteWebhooksDeleteUrl,
} from '../../generated/site-orval/site-webhooks/site-webhooks.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as webhooksRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route as newWebhookRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  apiToken,
  eventActions,
  page,
  siteUser,
  testId,
  TIMESTAMPS,
  workspace,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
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

function endpoint(over: Partial<SiteWebhookEndpointResource> = {}): SiteWebhookEndpointResource {
  return {
    id: testId(1),
    url: 'https://example.com/hook',
    secret: 'whsec_1',
    eventTypes: [],
    excludedApiTokenIds: [],
    enabled: true,
    pausedUntil: null,
    revision: 1,
    ...TIMESTAMPS,
    ...over,
  }
}

const list = (items: SiteWebhookEndpointResource[]) => getSiteWebhooksListMockHandler(page(items))

// The header's link: once an empty list has loaded, its empty state has the same one.
async function openNewDialog(screen: Screen) {
  await screen.getByRole('link', { name: 'Add endpoint' }).first().click()
  return screen.getByRole('dialog')
}

async function sendTestEvent(screen: Screen) {
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Send test event' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Send' }).click()
}

// Without a license the change-history link probes the Audit log and hides itself.
beforeEach(() => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    getSiteEventsActionsMockHandler(eventActions([])),
    getSiteTokensListMockHandler([]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['webhooks:manage'] })]),
  )
})

test('leaves out the changes of an API token, and says what is lost with them', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([]),
    getSiteTokensListMockHandler([
      apiToken({ id: testId(7), name: 'CRM sync' }),
      apiToken({ id: testId(8), name: 'Old sync', revokedAt: '2026-01-02T00:00:00Z' }),
    ]),
    http.post<{ workspaceId: string }, CreateWebhookInput>(
      getSiteWebhooksCreateUrl(':workspaceId'),
      recording(bodies, endpoint(), 201),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  const dialog = await openNewDialog(screen)
  await dialog.getByLabelText(/^Endpoint URL/).fill('https://example.com/new')
  await dialog.getByLabelText('API tokens left out', { exact: true }).click()
  await expect.element(screen.getByRole('option', { name: 'CRM sync' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: /Old sync/ })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'CRM sync' }).click()
  await expectAccessible()
  await dialog.getByLabelText(/^Endpoint URL/).click()
  await dialog.getByRole('button', { name: 'Add endpoint' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ url: 'https://example.com/new', eventTypes: [], excludedApiTokenIds: [testId(7)] }])
})

test('keeps a revoked API token in the list of an endpoint that names it', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([endpoint({ excludedApiTokenIds: [testId(8)] })]),
    getSiteTokensListMockHandler([
      apiToken({ id: testId(7), name: 'New sync' }),
      apiToken({ id: testId(8), name: 'Old sync', revokedAt: '2026-01-02T00:00:00Z' }),
    ]),
    http.put<{ workspaceId: string; webhookId: string }, SiteUpdateWebhookInput>(
      getSiteWebhooksUpdateUrl(':workspaceId', ':webhookId'),
      recording(bodies, endpoint()),
    ),
  )
  const { screen } = await renderWithRouter(<WebhooksPage />, mount)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit endpoint' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText('Old sync (revoked)')).toBeVisible()
  await dialog.getByLabelText('API tokens left out', { exact: true }).click()
  await screen.getByRole('option', { name: 'New sync' }).click()
  await dialog.getByLabelText(/^Endpoint URL/).click()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        url: 'https://example.com/hook',
        eventTypes: [],
        excludedApiTokenIds: [testId(8), testId(7)],
      },
    ])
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

  const dialog = await openNewDialog(screen)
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
        excludedApiTokenIds: [],
      },
    ])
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
  const { screen, queryClient } = await renderWithRouter(<WebhooksPage />, mount)
  queryClient.setQueryData(getSiteUserGetMeQueryKey(), siteUser({ timezone: 'Asia/Kathmandu' }))

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Rotate secret' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Rotate signing secret' })
  await expect.element(dialog.getByText(endpoint().url, { exact: true })).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Rotate secret' }).click()

  await expect.poll(() => regenerated).toBe(true)
  // When the old secret stops working, in the User's zone by its name.
  await expect.element(screen.getByText(/12\/11\/2026 2:45:00 PM Asia\/Kathmandu/)).toBeVisible()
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

  await sendTestEvent(screen)

  await expect.poll(() => bodies).toEqual([{ eventType }])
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
