import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'

import type { SiteWebhookAttempt } from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import {
  getSiteWebhookAttemptsListMockHandler,
  getSiteWebhooksGetMockHandler,
} from '../../../generated/site-orval/site-webhooks/site-webhooks.msw.ts'
import {
  getSiteWebhookRedeliveriesCreateUrl,
  getSiteWebhooksDeleteUrl,
} from '../../../generated/site-orval/site-webhooks/site-webhooks.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS } from '../../../test/payloads.ts'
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

function attempts(items: SiteWebhookAttempt[]) {
  return getSiteWebhookAttemptsListMockHandler(page(items))
}

function endpointHandlers(id: string) {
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
    }),
  ]
}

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
  await expectAccessible()

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Redeliver' }).click()
  await expect.poll(() => bodies).toEqual([{ deliveryId: 'evt_example' }])
  await expect.element(screen.getByText(/Redelivery queued: its attempt/)).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Redeliver' }).click()
  await expect.element(screen.getByText('The webhook endpoint is disabled')).toBeInTheDocument()
})

async function openEndpoint(id: string) {
  worker.use(...endpointHandlers(id), attempts([]))
  return renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: WORKSPACE, webhookId: id }),
  )
}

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
