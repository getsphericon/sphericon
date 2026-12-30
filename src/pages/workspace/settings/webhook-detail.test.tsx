import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'

import type {
  SiteWebhookAttempt,
  SiteWebhookEndpointResource,
  TestWebhookInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import { getSiteEventsActionsMockHandler } from '../../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteTokensListMockHandler } from '../../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import {
  getSiteWebhookAttemptsListMockHandler,
  getSiteWebhooksGetMockHandler,
} from '../../../generated/site-orval/site-webhooks/site-webhooks.msw.ts'
import {
  getSiteWebhookAttemptsListUrl,
  getSiteWebhookRedeliveriesCreateUrl,
  getSiteWebhookSecretRotationsCreateUrl,
  getSiteWebhooksTestUrl,
  getSiteWebhooksDeleteUrl,
} from '../../../generated/site-orval/site-webhooks/site-webhooks.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { answerOf, inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { apiToken, eventActions, page, testId, TIMESTAMPS } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { WebhookDetailPage } from './webhook-detail.tsx'

const WORKSPACE = '101'

function attempt(over: Partial<SiteWebhookAttempt> = {}): SiteWebhookAttempt {
  return {
    id: testId(2),
    deliveryId: 'evt_example',
    eventType: 'contact.created',
    outcome: 'delivered',
    origin: 'schedule',
    createdAt: TIMESTAMPS.createdAt,
    httpStatus: 204,
    ...over,
  }
}

function attempts(items: SiteWebhookAttempt[], over: { page?: number; totalPages?: number } = {}) {
  return getSiteWebhookAttemptsListMockHandler({
    ...page(items),
    totalPages: 1,
    ...over,
  })
}

function endpointHandlers(id: string, over: Partial<SiteWebhookEndpointResource> = {}) {
  return [
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    getSiteWebhooksGetMockHandler({
      id,
      url: 'https://example.com/hook',
      secret: 'whsec_selected',
      eventTypes: [],
      excludedApiTokenIds: [],
      enabled: true,
      pausedUntil: null,
      revision: 1,
      ...TIMESTAMPS,
      ...over,
    }),
  ]
}

test('pages the endpoint’s attempts and filters them by outcome', async () => {
  const id = testId(1)
  const failed: SiteWebhookAttempt = {
    id: testId(3),
    deliveryId: 'evt_failed',
    eventType: 'contact.created',
    outcome: 'failed',
    origin: 'schedule',
    createdAt: TIMESTAMPS.createdAt,
    errorKind: 'timeout',
  }
  const asked: string[] = []
  const rows = new Map([
    [null, [attempt(), failed]],
    ['failed', [failed]],
  ])
  worker.use(
    ...endpointHandlers(id),
    http.get<{ workspaceId: string; webhookId: string }>(
      getSiteWebhookAttemptsListUrl(':workspaceId', ':webhookId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        asked.push(`${query.get('page')} ${query.get('outcome')}`)
        const items = answerOf(rows, query.get('outcome'))
        return HttpResponse.json({
          items,
          page: Number(query.get('page')),
          pageSize: 25,
          totalItems: 60,
          totalPages: 3,
        })
      },
    ),
  )
  const { screen, router } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )
  await expect.element(screen.getByText('HTTP 204')).toBeVisible()
  await expect.element(screen.getByText('Timed out')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Timed out' }).click()
  await expect.element(screen.getByText(/Check that the receiver answers quickly/)).toBeVisible()

  await screen.getByRole('button', { name: 'Next page' }).click()
  await expect.poll(() => router.state.location.search).toEqual({ page: 2 })
  expect(asked.at(-1)).toBe('2 null')

  await router.navigate({ to: '.', search: { outcome: 'failed' } })
  await expect.element(screen.getByText('HTTP 204')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Timed out')).toBeVisible()
  expect(asked.at(-1)).toBe('1 failed')
})

test('says that a delivery given up without a request waited too long', async () => {
  const id = testId(1)
  const { httpStatus: _none, ...unanswered } = attempt()
  worker.use(
    ...endpointHandlers(id),
    attempts([{ ...unanswered, outcome: 'failed', errorKind: 'expired' }]),
  )
  const { screen } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )

  await screen.getByRole('button', { name: 'Not sent: waited too long' }).click()
  await expect
    .element(screen.getByText('Redeliver it if the receiver still needs it'))
    .toBeVisible()
})

test('redelivers a delivery from its attempt and shows the refusal of a disabled endpoint', async () => {
  const id = testId(1)
  const bodies: unknown[] = []
  // The first Redelivery is accepted; the endpoint is disabled by the second.
  const answers = inTurn(
    () => HttpResponse.json({ deliveryId: 'evt_example' }, { status: 202 }),
    () => siteRefusal(409, { fields: {}, form: 'The webhook endpoint is disabled' }),
  )
  worker.use(
    ...endpointHandlers(id),
    attempts([
      attempt({ origin: 'redelivery' }),
      attempt({ id: testId(3), deliveryId: 'evt_other' }),
    ]),
    http.post<{ workspaceId: string; webhookId: string }>(
      getSiteWebhookRedeliveriesCreateUrl(':workspaceId', ':webhookId'),
      async ({ request }) => {
        bodies.push(await request.json())
        return answers()
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )
  await expect.element(screen.getByText('Redelivery')).toBeVisible()

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Redeliver' }).click()
  await expect.poll(() => bodies).toEqual([{ deliveryId: 'evt_example' }])
  await expect.element(screen.getByText(/Redelivery queued: its attempt/)).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Redeliver' }).click()
  await expect.element(screen.getByText('The webhook endpoint is disabled')).toBeInTheDocument()
})

test('says that a Redelivery to a paused receiver is sent after the pause, and until when', async () => {
  const id = testId(1)
  worker.use(
    ...endpointHandlers(id, { pausedUntil: '2026-12-10T11:00:00Z' }),
    attempts([attempt()]),
    http.post(getSiteWebhookRedeliveriesCreateUrl(':workspaceId', ':webhookId'), () =>
      HttpResponse.json({ deliveryId: 'evt_example' }, { status: 202 }),
    ),
  )
  const { screen } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Redeliver' }).click()

  await expect.element(screen.getByText(/sent after the pause ends at .*\d/)).toBeInTheDocument()
})

test('shows the new secret and when the previous one stops signing after a rotation', async () => {
  const id = testId(1)
  worker.use(
    ...endpointHandlers(id),
    attempts([]),
    http.post<{ workspaceId: string; webhookId: string }>(
      getSiteWebhookSecretRotationsCreateUrl(':workspaceId', ':webhookId'),
      () =>
        HttpResponse.json(
          {
            startedAt: '2026-12-10T09:00:00Z',
            previousSecretExpiresAt: '2026-12-11T09:00:00Z',
            webhook: {
              id,
              url: 'https://example.com/hook',
              secret: 'whsec_brand_new',
              eventTypes: [],
              excludedApiTokenIds: [],
              enabled: true,
              pausedUntil: null,
              revision: 2,
              ...TIMESTAMPS,
            },
          },
          { status: 201 },
        ),
    ),
  )
  const { screen } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )
  await screen.getByRole('button', { name: 'Webhook actions' }).click()
  await screen.getByRole('menuitem', { name: 'Rotate secret' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Rotate secret' }).click()

  const shown = screen.getByRole('dialog', { name: 'New signing secret' })
  await expect.element(shown.getByText('whsec_brand_new')).toBeVisible()
  await expect.element(shown.getByText(/signs beside the new one until/)).toBeVisible()
  await expectAccessible()
})

async function openEndpoint(id: string) {
  worker.use(...endpointHandlers(id), attempts([]))
  return renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )
}

test('names the API tokens the endpoint leaves out, a revoked one as revoked', async () => {
  const id = testId(1)
  worker.use(
    ...endpointHandlers(id, { excludedApiTokenIds: [testId(7), testId(8)] }),
    attempts([]),
    getSiteTokensListMockHandler([
      apiToken({ id: testId(7), name: 'CRM sync' }),
      apiToken({ id: testId(8), name: 'Old sync', revokedAt: '2026-01-02T00:00:00Z' }),
      apiToken({ id: testId(9), name: 'Shop' }),
    ]),
  )
  const { screen } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )

  await expect.element(screen.getByText('API tokens left out')).toBeVisible()
  await expect.element(screen.getByText('CRM sync', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Old sync (revoked)')).toBeVisible()
  await expect.element(screen.getByText('Shop')).not.toBeInTheDocument()
  await expectAccessible()
})

test('sends a test event to the open endpoint only after confirming the event type', async () => {
  const id = testId(1)
  const sent: string[] = []
  worker.use(
    getSiteEventsActionsMockHandler(eventActions([])),
    http.post<{ workspaceId: string; webhookId: string }, TestWebhookInput>(
      getSiteWebhooksTestUrl(':workspaceId', ':webhookId'),
      ({ params }) => {
        sent.push(params.webhookId)
        return HttpResponse.json({ delivered: true, status: 204 })
      },
    ),
  )
  const { screen } = await openEndpoint(id)
  await screen.getByRole('button', { name: 'Send test event' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByRole('combobox', { name: 'Event type' })).toBeVisible()
  await expectAccessible()
  expect(sent).toEqual([])
  await dialog.getByRole('button', { name: 'Send' }).click()
  await expect.poll(() => sent).toEqual([id])
})

test('copies the selected endpoint’s secret and returns to the list after deletion', async () => {
  const id = testId(1)
  const deleted: string[] = []
  worker.use(
    http.delete<{ workspaceId: string; webhookId: string }>(
      getSiteWebhooksDeleteUrl(':workspaceId', ':webhookId'),
      ({ params }) => {
        deleted.push(params.webhookId)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen, router } = await openEndpoint(id)

  const copy = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined)
  try {
    await screen.getByRole('button', { name: 'Copy secret' }).click()
    expect(copy).toHaveBeenCalledWith('whsec_selected')
  } finally {
    copy.mockRestore()
  }

  await screen.getByRole('button', { name: 'Webhook actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Disable' })).toBeVisible()
  await expect.element(screen.getByRole('menuitem', { name: 'Rotate secret' })).toBeVisible()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog
    .getByLabelText('Type https://example.com/hook to confirm')
    .fill('https://example.com/hook')
  expect(deleted).toEqual([])
  await dialog.getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toEqual([id])
  await expect.poll(() => router.state.location.pathname).toBe('/workspaces/101/settings/webhooks')
})

test('shows how many deliveries wait', async () => {
  const id = testId(1)
  worker.use(...endpointHandlers(id, { waitingDeliveries: 1234 }), attempts([]))

  const { screen } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )

  await expect.element(screen.getByText('Waiting deliveries')).toBeVisible()
  await expect.element(screen.getByText('1,234')).toBeVisible()
})

test('says nothing of waiting deliveries when none wait', async () => {
  const id = testId(1)
  worker.use(...endpointHandlers(id, { waitingDeliveries: 0 }), attempts([]))

  const { screen } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )

  await expect.element(screen.getByText('https://example.com/hook')).toBeVisible()
  expect(screen.getByText('Waiting deliveries').query()).toBeNull()
})
